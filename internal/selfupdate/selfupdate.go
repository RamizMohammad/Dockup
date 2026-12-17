// Package selfupdate lets an agent that runs in a container move itself to a
// new image when the hub asks.
//
// A container cannot replace itself, so the agent pulls the new image and
// starts a short-lived helper container from it, with the Docker socket
// mounted. The helper stops the old agent, starts a new container with the
// same settings on the new image, and removes the old one once the new one is
// running. If any step fails it puts the old agent back. The old agent keeps
// running until the new image is pulled, so a failed pull changes nothing.
package selfupdate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// Report receives progress: state is pulling, restarting or failed.
type Report func(state, msg string)

// ---------------- Docker engine API over the unix socket ----------------

type client struct {
	hc   *http.Client
	sock string
}

func newClient() *client {
	sock := "/var/run/docker.sock"
	if v := os.Getenv("DOCKER_HOST"); strings.HasPrefix(v, "unix://") {
		sock = strings.TrimPrefix(v, "unix://")
	}
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	return &client{hc: &http.Client{Transport: tr}, sock: sock}
}

type apiError struct {
	code int
	msg  string
}

func (e *apiError) Error() string { return e.msg }

func notFound(err error) bool {
	var ae *apiError
	return errors.As(err, &ae) && ae.code == 404
}

func (c *client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://docker"+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach Docker at %s: %w", c.sock, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != 304 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		var e struct{ Message string }
		json.Unmarshal(b, &e)
		if e.Message == "" {
			e.Message = strings.TrimSpace(string(b))
		}
		return &apiError{resp.StatusCode, e.Message}
	}
	if out == nil {
		io.Copy(io.Discard, resp.Body)
		return nil
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber() // keep large integers (memory limits, ...) exact
	return dec.Decode(out)
}

type container struct {
	ID              string `json:"Id"`
	Name            string
	Image           string // image ID
	Config          map[string]any
	HostConfig      map[string]any
	NetworkSettings struct {
		Networks map[string]map[string]any
	}
	Mounts []struct {
		Type, Name, Source, Destination string
		RW                              bool
	}
	State struct {
		Running, Restarting bool
		ExitCode            int
		Error               string
	}
	RestartCount int
}

type image struct {
	ID          string `json:"Id"`
	RepoTags    []string
	RepoDigests []string
	Config      map[string]any
}

func (c *client) container(ctx context.Context, id string) (*container, error) {
	var out container
	if err := c.call(ctx, "GET", "/containers/"+url.PathEscape(id)+"/json", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *client) image(ctx context.Context, ref string) (*image, error) {
	var out image
	if err := c.call(ctx, "GET", "/images/"+url.PathEscape(ref)+"/json", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// pull fetches repo:tag. Errors arrive inside the 200 response stream.
func (c *client) pull(ctx context.Context, repo, tag string) error {
	q := url.Values{"fromImage": {repo}, "tag": {tag}}
	req, err := http.NewRequestWithContext(ctx, "POST", "http://docker/images/create?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach Docker at %s: %w", c.sock, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		var e struct{ Message string }
		json.Unmarshal(b, &e)
		if e.Message == "" {
			e.Message = strings.TrimSpace(string(b))
		}
		return errors.New(e.Message)
	}
	dec := json.NewDecoder(resp.Body)
	for {
		var m struct{ Error string }
		if err := dec.Decode(&m); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		if m.Error != "" {
			return errors.New(m.Error)
		}
	}
}

// ---------------- finding ourselves ----------------

var idInMount = regexp.MustCompile(`/containers/([0-9a-f]{64})/`)
var idInCgroup = regexp.MustCompile(`(?:docker[-/])([0-9a-f]{64})`)

// selfID guesses this process's container ID; the caller confirms it with an inspect.
func selfID() []string {
	var ids []string
	if b, err := os.ReadFile("/proc/self/mountinfo"); err == nil {
		if m := idInMount.FindSubmatch(b); m != nil {
			ids = append(ids, string(m[1]))
		}
	}
	if b, err := os.ReadFile("/proc/self/cgroup"); err == nil {
		if m := idInCgroup.FindSubmatch(b); m != nil {
			ids = append(ids, string(m[1]))
		}
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		ids = append(ids, h)
	}
	return ids
}

func inContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	b, _ := os.ReadFile("/proc/self/mountinfo")
	return idInMount.Match(b)
}

func (c *client) self(ctx context.Context) (*container, error) {
	if !inContainer() {
		return nil, errors.New("this agent runs outside Docker (installed as a package), so update it with your package manager")
	}
	if _, err := os.Stat(c.sock); err != nil {
		return nil, errors.New("the Docker socket is not mounted into the agent container")
	}
	for _, id := range selfID() {
		ct, err := c.container(ctx, id)
		if err == nil {
			return ct, nil
		}
		if !notFound(err) {
			return nil, err
		}
	}
	return nil, errors.New("the agent could not find its own container through Docker")
}

// Check reports why this agent cannot update itself, or nil when it can.
func Check(ctx context.Context) error {
	_, err := newClient().self(ctx)
	return err
}

// ---------------- image references ----------------

var bareID = regexp.MustCompile(`^[0-9a-f]{12,64}$`)

var validTag = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)

// repoOf strips the tag or digest from an image reference.
func repoOf(ref string) string {
	if i := strings.Index(ref, "@"); i >= 0 {
		ref = ref[:i]
	}
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		ref = ref[:i]
	}
	return ref
}

// repository works out which repository the running agent came from.
func (c *client) repository(ctx context.Context, me *container) (string, error) {
	if ref, _ := me.Config["Image"].(string); ref != "" && !strings.HasPrefix(ref, "sha256:") && !bareID.MatchString(ref) {
		return repoOf(ref), nil
	}
	im, err := c.image(ctx, me.Image)
	if err != nil {
		return "", err
	}
	for _, r := range append(im.RepoTags, im.RepoDigests...) {
		if r != "" && !strings.HasPrefix(r, "<none>") {
			return repoOf(r), nil
		}
	}
	return "", errors.New("the agent's image has no repository name, so there is nothing to pull a new version from")
}

// ---------------- step 1: in the running agent ----------------

// Start pulls repo:version and launches the helper that swaps the container.
// It returns once the helper is running; the helper then stops this process.
func Start(ctx context.Context, version string, report Report) error {
	if !validTag.MatchString(version) {
		return fmt.Errorf("the hub's version %q is not an image tag", version)
	}
	c := newClient()
	me, err := c.self(ctx)
	if err != nil {
		return err
	}
	repo, err := c.repository(ctx, me)
	if err != nil {
		return err
	}
	target := repo + ":" + version
	report("pulling", "Pulling "+target)
	pctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	err = c.pull(pctx, repo, version)
	cancel()
	if err != nil {
		return fmt.Errorf("could not pull %s: %v (the current agent keeps running)", target, err)
	}
	ni, err := c.image(ctx, target)
	if err != nil {
		return err
	}
	if ni.ID == me.Image {
		return fmt.Errorf("this agent already runs the image tagged %s", target)
	}

	sockSrc := ""
	for _, m := range me.Mounts {
		if m.Destination == c.sock {
			sockSrc = m.Source
		}
	}
	if sockSrc == "" {
		return errors.New("the Docker socket is not bind-mounted from the host, so a helper container cannot use it")
	}
	nm, _ := me.HostConfig["NetworkMode"].(string)
	if nm == "" || strings.HasPrefix(nm, "container:") {
		nm = "bridge"
	}
	name := strings.TrimPrefix(me.Name, "/") + "-updater"
	if err := c.call(ctx, "DELETE", "/containers/"+url.PathEscape(name)+"?force=1", nil, nil); err != nil && !notFound(err) {
		return fmt.Errorf("could not remove an old %s container: %v", name, err)
	}
	host := map[string]any{
		"Binds":       []string{sockSrc + ":" + c.sock},
		"AutoRemove":  true,
		"NetworkMode": nm,
	}
	for _, k := range []string{"ExtraHosts", "Dns", "DnsSearch", "DnsOptions"} {
		if v, ok := me.HostConfig[k]; ok && v != nil {
			host[k] = v
		}
	}
	body := map[string]any{
		"Image":      target,
		"Entrypoint": []string{"dockup"},
		"Cmd":        []string{"upgrade-container", me.ID, target},
		"Labels":     map[string]string{"dockup.role": "updater"},
		"HostConfig": host,
	}
	if v, ok := me.Config["Env"].([]any); ok { // proxies and DOCKER_HOST, for reaching the hub and Docker
		var env []string
		for _, e := range v {
			s, _ := e.(string)
			k := strings.ToUpper(strings.SplitN(s, "=", 2)[0])
			if strings.HasSuffix(k, "_PROXY") || k == "DOCKER_HOST" {
				env = append(env, s)
			}
		}
		body["Env"] = env
	}
	var created struct {
		ID string `json:"Id"`
	}
	if err := c.call(ctx, "POST", "/containers/create?name="+url.QueryEscape(name), body, &created); err != nil {
		return fmt.Errorf("could not create the update helper: %v", err)
	}
	report("restarting", "Restarting the agent on "+target)
	if err := c.call(ctx, "POST", "/containers/"+created.ID+"/start", nil, nil); err != nil {
		c.call(context.Background(), "DELETE", "/containers/"+created.ID+"?force=1", nil, nil)
		return fmt.Errorf("could not start the update helper: %v", err)
	}
	return nil
}

// ---------------- step 2: in the helper container ----------------

// Recreate replaces container oldID with an identical one on image target.
// It runs in the helper and puts the old container back if anything fails.
func Recreate(ctx context.Context, oldID, target string) error {
	c := newClient()
	old, err := c.container(ctx, oldID)
	if err != nil {
		return fmt.Errorf("cannot inspect the agent container: %v", err)
	}
	report := hubReporter(old)
	err = c.recreate(ctx, old, target)
	if err != nil {
		report("failed", err.Error())
	}
	return err
}

func (c *client) recreate(ctx context.Context, old *container, target string) error {
	oldImg, err := c.image(ctx, old.Image)
	if err != nil {
		oldImg = &image{} // removed meanwhile: carry the config over as is
	}
	name := strings.TrimPrefix(old.Name, "/")
	cfg := carryConfig(old, oldImg.Config, target)
	host := carryHost(old)
	primary, others, ep := networks(old, host)
	if primary != "" {
		cfg["NetworkingConfig"] = map[string]any{"EndpointsConfig": map[string]any{primary: ep[primary]}}
	}
	cfg["HostConfig"] = host

	if err := c.call(ctx, "POST", "/containers/"+old.ID+"/stop?t=20", nil, nil); err != nil {
		return fmt.Errorf("could not stop the old agent: %v", err)
	}
	prev := name + "-previous"
	c.call(ctx, "DELETE", "/containers/"+url.PathEscape(prev)+"?force=1", nil, nil)
	if err := c.call(ctx, "POST", "/containers/"+old.ID+"/rename?name="+url.QueryEscape(prev), nil, nil); err != nil {
		return c.rollback(old, name, "", fmt.Errorf("could not rename the old agent: %v", err))
	}
	var created struct {
		ID string `json:"Id"`
	}
	if err := c.call(ctx, "POST", "/containers/create?name="+url.QueryEscape(name), cfg, &created); err != nil {
		return c.rollback(old, name, "", fmt.Errorf("could not create the new agent container: %v", err))
	}
	for _, n := range others {
		err := c.call(ctx, "POST", "/networks/"+url.PathEscape(n)+"/connect", map[string]any{"Container": created.ID, "EndpointConfig": ep[n]}, nil)
		if err != nil && !strings.Contains(err.Error(), "already") {
			return c.rollback(old, name, created.ID, fmt.Errorf("could not join network %s: %v", n, err))
		}
	}
	if err := c.call(ctx, "POST", "/containers/"+created.ID+"/start", nil, nil); err != nil {
		return c.rollback(old, name, created.ID, fmt.Errorf("could not start the new agent: %v", err))
	}
	// give it a moment: an agent that crashes on start shows up here
	time.Sleep(8 * time.Second)
	nc, err := c.container(ctx, created.ID)
	if err != nil {
		return c.rollback(old, name, created.ID, fmt.Errorf("the new agent container vanished: %v", err))
	}
	if !nc.State.Running || nc.State.Restarting || nc.RestartCount > 0 {
		why := fmt.Sprintf("exit code %d", nc.State.ExitCode)
		if nc.State.Error != "" {
			why = nc.State.Error
		}
		return c.rollback(old, name, created.ID, fmt.Errorf("the new agent stopped right after starting (%s)", why))
	}
	c.call(ctx, "DELETE", "/containers/"+old.ID+"?force=1", nil, nil)
	return nil
}

// rollback removes the new container and starts the old one under its own name.
func (c *client) rollback(old *container, name, newID string, cause error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if newID != "" {
		c.call(ctx, "DELETE", "/containers/"+newID+"?force=1", nil, nil)
	}
	c.call(ctx, "POST", "/containers/"+old.ID+"/rename?name="+url.QueryEscape(name), nil, nil)
	if err := c.call(ctx, "POST", "/containers/"+old.ID+"/start", nil, nil); err != nil {
		return fmt.Errorf("%v; the previous agent could not be restarted either (%v): start it by hand on that server", cause, err)
	}
	return fmt.Errorf("%v; the previous agent was restarted", cause)
}

// carryConfig copies the container's config onto the new image, leaving out
// what came from the old image so the new image's defaults apply.
func carryConfig(old *container, img map[string]any, target string) map[string]any {
	cfg := map[string]any{}
	for k, v := range old.Config {
		cfg[k] = v
	}
	cfg["Image"] = target
	if h, _ := cfg["Hostname"].(string); h != "" && strings.HasPrefix(old.ID, h) {
		delete(cfg, "Hostname") // docker's default (the old short ID)
	}
	delete(cfg, "MacAddress")
	for _, k := range []string{"Entrypoint", "Cmd", "Healthcheck", "WorkingDir", "User", "StopSignal", "Volumes", "ExposedPorts", "OnBuild", "Shell"} {
		if v, ok := img[k]; ok && jsonEqual(cfg[k], v) {
			delete(cfg, k)
		}
	}
	imgEnv := map[string]bool{}
	if v, ok := img["Env"].([]any); ok {
		for _, e := range v {
			s, _ := e.(string)
			imgEnv[s] = true
		}
	}
	if v, ok := cfg["Env"].([]any); ok {
		env := []any{}
		for _, e := range v {
			if s, _ := e.(string); !imgEnv[s] {
				env = append(env, e)
			}
		}
		cfg["Env"] = env
	}
	imgLabels, _ := img["Labels"].(map[string]any)
	if v, ok := cfg["Labels"].(map[string]any); ok {
		labels := map[string]any{}
		for k, val := range v {
			if iv, ok := imgLabels[k]; !ok || iv != val {
				labels[k] = val
			}
		}
		cfg["Labels"] = labels
	}
	return cfg
}

// carryHost copies the host config and re-attaches anonymous volumes by name.
func carryHost(old *container) map[string]any {
	host := map[string]any{}
	for k, v := range old.HostConfig {
		host[k] = v
	}
	covered := map[string]bool{}
	binds := []any{}
	if v, ok := host["Binds"].([]any); ok {
		binds = v
		for _, b := range v {
			s, _ := b.(string)
			if p := strings.Split(s, ":"); len(p) >= 2 {
				covered[p[1]] = true
			}
		}
	}
	if v, ok := host["Mounts"].([]any); ok {
		for _, m := range v {
			if mm, ok := m.(map[string]any); ok {
				t, _ := mm["Target"].(string)
				covered[t] = true
			}
		}
	}
	for _, m := range old.Mounts {
		if m.Type == "volume" && m.Name != "" && !covered[m.Destination] {
			b := m.Name + ":" + m.Destination
			if !m.RW {
				b += ":ro"
			}
			binds = append(binds, b)
		}
	}
	if len(binds) > 0 {
		host["Binds"] = binds
	}
	// inspect shows legacy links as /other:/self/alias; create wants other:alias
	if v, ok := host["Links"].([]any); ok {
		links := []any{}
		for _, l := range v {
			s, _ := l.(string)
			if p := strings.SplitN(s, ":", 2); len(p) == 2 {
				alias := p[1][strings.LastIndex(p[1], "/")+1:]
				links = append(links, strings.TrimPrefix(p[0], "/")+":"+alias)
			}
		}
		host["Links"] = links
	}
	return host
}

// networks returns the network the container is created on, the ones joined
// after, and the endpoint settings to keep for each.
func networks(old *container, host map[string]any) (string, []string, map[string]map[string]any) {
	nm, _ := host["NetworkMode"].(string)
	ep := map[string]map[string]any{}
	if nm == "host" || nm == "none" || strings.HasPrefix(nm, "container:") {
		return "", nil, ep
	}
	if nm == "" || nm == "default" {
		nm = "bridge"
	}
	short := old.ID
	if len(short) > 12 {
		short = short[:12]
	}
	for n, e := range old.NetworkSettings.Networks {
		keep := map[string]any{}
		if v, ok := e["Aliases"].([]any); ok {
			al := []any{}
			for _, a := range v {
				if s, _ := a.(string); s != short && s != old.ID {
					al = append(al, a)
				}
			}
			keep["Aliases"] = al
		}
		for _, k := range []string{"IPAMConfig", "Links", "DriverOpts"} {
			if v, ok := e[k]; ok && v != nil {
				keep[k] = v
			}
		}
		ep[n] = keep
	}
	primary := ""
	if _, ok := ep[nm]; ok {
		primary = nm
	}
	var others []string
	for n := range ep {
		if n != primary {
			others = append(others, n)
		}
	}
	return primary, others, ep
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

// hubReporter tells the hub about a failure, with the agent's own token.
func hubReporter(old *container) Report {
	var hub, tok string
	if v, ok := old.Config["Env"].([]any); ok {
		for _, e := range v {
			s, _ := e.(string)
			k, val, _ := strings.Cut(s, "=")
			switch k {
			case "DOCKUP_HUB", "DEPLOYHUB_HUB":
				if hub == "" {
					hub = val
				}
			case "DOCKUP_TOKEN", "DEPLOYHUB_TOKEN":
				if tok == "" {
					tok = val
				}
			}
		}
	}
	return func(state, msg string) {
		fmt.Fprintf(os.Stderr, "dockup update: %s: %s\n", state, msg)
		if hub == "" || tok == "" {
			return
		}
		b, _ := json.Marshal(map[string]string{"state": state, "message": msg})
		cl := &http.Client{Timeout: 15 * time.Second}
		for i := 0; i < 3; i++ {
			req, err := http.NewRequest("POST", strings.TrimRight(hub, "/")+"/api/agent/update", bytes.NewReader(b))
			if err != nil {
				return
			}
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Content-Type", "application/json")
			if resp, err := cl.Do(req); err == nil {
				resp.Body.Close()
				return
			}
			time.Sleep(2 * time.Second)
		}
	}
}
