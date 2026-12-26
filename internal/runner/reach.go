package runner

// What a containerised Dockup can reach: whether a checkout folder lands on
// the server's own disk, and how a health check URL reaches the service.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// ---- checkout folder ----

// CheckoutOnHost reports why dir, a chosen checkout folder, would not land on
// the server's own disk. When Dockup runs in a container, a folder that is not
// bind-mounted into it lives in the container's own layer: the clone works,
// but the code is not on the server, compose bind mounts point at an empty
// host folder, and everything is lost when the container is recreated.
func CheckoutOnHost(dir string) error {
	if !inContainer() {
		return nil
	}
	dir = filepath.Clean(dir)
	mp, ok := mountPointFor(dir)
	if !ok {
		return nil // cannot tell: let the clone go ahead
	}
	if mp == "/" {
		return notMounted(dir, "")
	}
	// It is on a mount. With the host's filesystem visible (read-only at
	// DOCKUP_HOST_ROOT), make sure the mount shows the same folder as the
	// host has at that path: compose needs the same path inside and out.
	root := envx.Get("HOST_ROOT")
	if root == "" || !isDir(root) {
		return nil
	}
	a := dir
	for !isDir(a) && a != mp && a != "/" {
		a = filepath.Dir(a)
	}
	if !isDir(a) {
		return nil
	}
	ha := filepath.Join(root, a)
	if !isDir(ha) {
		if isDir(filepath.Join(root, "etc")) { // all of / is mounted, so the host has no such folder
			return notMounted(dir, mp)
		}
		return nil // only part of the host is mounted (Docker Desktop): cannot tell
	}
	name := fmt.Sprintf(".dockup-probe-%d-%d", os.Getpid(), time.Now().UnixNano())
	p := filepath.Join(a, name)
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		return nil // not writable: the clone reports its own error
	}
	defer os.Remove(p)
	for i := 0; i < 5; i++ { // shared folders on Docker Desktop can show a new file a moment late
		if _, err := os.Stat(filepath.Join(ha, name)); err == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return notMounted(dir, mp)
}

func notMounted(dir, mp string) error {
	src := dir
	if d := filepath.Dir(dir); strings.Count(d, "/") >= 2 { // mount the parent, so sibling projects fit too
		src = d
	}
	why := "it is not mounted into the Dockup container"
	if mp != "" {
		why = "the Dockup container mounts " + mp + " from a different folder of the server"
	}
	return fmt.Errorf("checkout folder %s is not on the server's disk: %s, so the code would be cloned inside the container and lost. "+
		"Add `- %s:%s` (the same path on both sides) to the volumes of %s, then deploy again. Or leave Checkout folder empty to use Dockup's data folder", dir, why, src, src, composeWhere())
}

// composeWhere names the compose file and service that run this Dockup.
func composeWhere() string {
	if envx.Get("HUB") != "" {
		return "the dockup-agent service in docker-compose.agent.yml on this server, run `docker compose -f docker-compose.agent.yml up -d`"
	}
	return "the dockup service in docker-compose.yml, run `docker compose up -d`"
}

// mountPointFor returns the longest mount point in this process's mount table
// that holds p.
func mountPointFor(p string) (string, bool) {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return "", false
	}
	defer f.Close()
	best, found := "", false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 5 {
			continue
		}
		mp := unescapeMount(fs[4])
		if mp == "/" || p == mp || strings.HasPrefix(p, mp+"/") {
			if !found || len(mp) > len(best) {
				best, found = mp, true
			}
		}
	}
	return best, found
}

// unescapeMount decodes the octal escapes (\040 for a space) of mountinfo.
func unescapeMount(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// ---- containers ----

// ctr is the part of `docker inspect` that the health check uses.
type ctr struct {
	ID     string `json:"Id"`
	Name   string `json:"Name"`
	Image  string `json:"Image"` // image ID
	Config struct {
		Hostname string            `json:"Hostname"`
		User     string            `json:"User"`
		Labels   map[string]string `json:"Labels"`
	} `json:"Config"`
	HostConfig struct {
		NetworkMode string `json:"NetworkMode"`
	} `json:"HostConfig"`
	NetworkSettings struct {
		Ports    map[string][]struct{ HostIp, HostPort string } `json:"Ports"`
		Networks map[string]struct {
			IPAddress string   `json:"IPAddress"`
			Aliases   []string `json:"Aliases"`
			DNSNames  []string `json:"DNSNames"`
		} `json:"Networks"`
	} `json:"NetworkSettings"`
}

func (c ctr) name() string { return strings.TrimPrefix(c.Name, "/") }

func (c ctr) hostNet() bool { return c.HostConfig.NetworkMode == "host" }

// nets lists the networks the container has an address on, the compose
// project's default network first.
func (c ctr) nets() []string {
	var out []string
	for n, v := range c.NetworkSettings.Networks {
		if n != "host" && n != "none" && v.IPAddress != "" {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, k int) bool {
		di, dk := strings.HasSuffix(out[i], "_default"), strings.HasSuffix(out[k], "_default")
		if di != dk {
			return di
		}
		return out[i] < out[k]
	})
	return out
}

// answersTo reports whether a URL host names this container: its name, its
// compose service, its hostname or one of its network aliases.
func (c ctr) answersTo(h string) bool {
	h = strings.ToLower(h)
	if h == strings.ToLower(c.name()) || h == strings.ToLower(c.Config.Labels["com.docker.compose.service"]) ||
		h == strings.ToLower(c.Config.Hostname) {
		return true
	}
	for _, n := range c.NetworkSettings.Networks {
		for _, a := range append(append([]string{}, n.Aliases...), n.DNSNames...) {
			if strings.ToLower(a) == h {
				return true
			}
		}
	}
	return false
}

func (r *Runner) inspect(ctx context.Context, env []string, refs ...string) []ctr {
	if len(refs) == 0 {
		return nil
	}
	// docker prints the containers it found even when one of refs is unknown
	out, _ := r.capture(ctx, "", env, "docker", append([]string{"inspect", "--type", "container"}, refs...)...)
	var cs []ctr
	if json.Unmarshal([]byte(out), &cs) != nil {
		return nil
	}
	return cs
}

func (r *Runner) projectContainers(ctx context.Context, env []string, project string) []ctr {
	if project == "" {
		return nil
	}
	out, err := r.capture(ctx, "", env, "docker", "ps", "-q", "--no-trunc", "--filter", "label=com.docker.compose.project="+project)
	if err != nil {
		return nil
	}
	return r.inspect(ctx, env, strings.Fields(out)...)
}

var containerIDRe = regexp.MustCompile(`/containers/([0-9a-f]{64})/`)

// self finds the container Dockup runs in, if any.
func (r *Runner) self(ctx context.Context, env []string) *ctr {
	if !inContainer() {
		return nil
	}
	var refs []string
	if id := os.Getenv(helperEnv); id != "" {
		// a job helper shares the network of the Dockup container that started
		// it: that container is the one to inspect and to join networks with
		refs = append(refs, id)
	}
	if b, err := os.ReadFile("/proc/self/mountinfo"); err == nil {
		if m := containerIDRe.FindSubmatch(b); m != nil {
			refs = append(refs, string(m[1]))
		}
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		refs = append(refs, h)
	}
	for _, ref := range refs {
		if cs := r.inspect(ctx, env, ref); len(cs) == 1 {
			return &cs[0]
		}
	}
	return nil
}

// ---- health check ----

func isLoopback(h string) bool {
	switch strings.ToLower(h) {
	case "localhost", "0.0.0.0", "::", "":
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

// defaultGateway is the address of the server as seen from this container's
// network: the gateway of its default route.
func defaultGateway() string {
	b, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n")[1:] {
		f := strings.Fields(l)
		if len(f) < 3 || f[1] != "00000000" {
			continue
		}
		v, err := strconv.ParseUint(f[2], 16, 32)
		if err != nil || v == 0 {
			continue
		}
		return net.IPv4(byte(v), byte(v>>8), byte(v>>16), byte(v>>24)).String()
	}
	return ""
}

// healthTarget works out, for each try, which address the health check URL
// should actually be dialled at. Dockup may run in a container, where
// 127.0.0.1 is Dockup itself and the stack's container names do not resolve,
// because Dockup is not on the stack's network.
type healthTarget struct {
	r       *Runner
	env     []string
	project string
	u       *url.URL
	host    string // as written in the URL
	port    string
	m       *masker
	said    map[string]bool

	selfDone bool
	me       *ctr
	joined   []string // networks Dockup joined for the check
}

func (t *healthTarget) note(s string) {
	if !t.said[s] {
		t.said[s] = true
		t.m.log("==> health: " + s)
	}
}

func (t *healthTarget) getSelf(ctx context.Context) *ctr {
	if !t.selfDone {
		t.selfDone = true
		t.me = t.r.self(ctx, t.env)
	}
	return t.me
}

// addr returns host:port to dial, or "" to dial the URL as written.
func (t *healthTarget) addr(ctx context.Context) (string, error) {
	inC := inContainer()
	me := t.getSelf(ctx)
	onHost := !inC || (me != nil && me.hostNet()) // Dockup shares the server's network
	if isLoopback(t.host) {
		if onHost {
			if t.host == "0.0.0.0" || t.host == "::" {
				return net.JoinHostPort("127.0.0.1", t.port), nil
			}
			return "", nil
		}
		// "127.0.0.1:PORT" means the port the stack publishes on the server.
		// Reach the container that publishes it directly, which also works for
		// ports published on 127.0.0.1 only; else go through the server.
		// the stack's load balancer is not a compose container, but it
		// publishes the port a scaled project's health check usually names
		cs := t.r.projectContainers(ctx, t.env, t.project)
		if t.project != "" {
			if out, _ := t.r.capture(ctx, "", t.env, "docker", "ps", "-q", "--no-trunc", "--filter", "name=^dockup-lb-"+t.project+"$"); strings.TrimSpace(out) != "" {
				cs = append(cs, t.r.inspect(ctx, t.env, strings.Fields(out)...)...)
			}
		}
		for _, c := range cs {
			for cport, binds := range c.NetworkSettings.Ports {
				for _, b := range binds {
					if b.HostPort == t.port {
						p := strings.SplitN(cport, "/", 2)[0]
						t.note(fmt.Sprintf("%s inside Dockup's container is Dockup itself; checking container %s, which publishes port %s (container port %s)", t.host, c.name(), t.port, p))
						return t.reach(ctx, c, p)
					}
				}
			}
		}
		return t.viaServer(ctx)
	}
	if net.ParseIP(t.host) != nil {
		return "", nil
	}
	// A container or compose service name: find it, first in this stack.
	var found *ctr
	for _, c := range t.r.projectContainers(ctx, t.env, t.project) {
		if c.answersTo(t.host) {
			c := c
			found = &c
			break
		}
	}
	if found == nil {
		if cs := t.r.inspect(ctx, t.env, t.host); len(cs) == 1 {
			found = &cs[0]
		}
	}
	if found == nil {
		return "", nil // not a container: an ordinary DNS name
	}
	return t.reach(ctx, *found, t.port)
}

// viaServer dials the port on the server itself, from inside a container.
func (t *healthTarget) viaServer(ctx context.Context) (string, error) {
	lctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if ips, err := net.DefaultResolver.LookupHost(lctx, "host.docker.internal"); err == nil && len(ips) > 0 {
		t.note(fmt.Sprintf("%s inside Dockup's container is Dockup itself; checking port %s on the server through host.docker.internal", t.host, t.port))
		return net.JoinHostPort(ips[0], t.port), nil
	}
	gw := defaultGateway()
	if gw == "" {
		return "", fmt.Errorf("%s inside Dockup's container is Dockup itself, and the server's address could not be found: use http://<service name>:<container port>/... instead", t.host)
	}
	t.note(fmt.Sprintf("%s inside Dockup's container is Dockup itself; no container of this stack publishes port %s, so checking it on the server at %s", t.host, t.port, gw))
	return net.JoinHostPort(gw, t.port), nil
}

// reach returns the address of container c on port, joining one of its
// networks first when Dockup runs in a container that is not on any of them.
func (t *healthTarget) reach(ctx context.Context, c ctr, port string) (string, error) {
	if c.hostNet() {
		if inContainer() {
			if me := t.getSelf(ctx); me == nil || !me.hostNet() {
				return t.viaServer(ctx)
			}
		}
		return net.JoinHostPort("127.0.0.1", port), nil
	}
	nets := c.nets()
	if len(nets) == 0 {
		if strings.HasPrefix(c.HostConfig.NetworkMode, "container:") {
			return "", fmt.Errorf("container %s shares another container's network (%s): use that container's name in the health check URL", c.name(), c.HostConfig.NetworkMode)
		}
		return "", fmt.Errorf("container %s is not running or has no network address yet", c.name())
	}
	ipOn := func(n string) string { return c.NetworkSettings.Networks[n].IPAddress }
	if !inContainer() {
		return net.JoinHostPort(ipOn(nets[0]), port), nil // the server reaches its bridge networks directly
	}
	me := t.getSelf(ctx)
	if me == nil {
		return "", fmt.Errorf("Dockup could not find its own container to join network %s: publish the port and use http://127.0.0.1:<published port>/...", nets[0])
	}
	if me.hostNet() {
		return net.JoinHostPort(ipOn(nets[0]), port), nil
	}
	for _, n := range nets {
		if _, ok := me.NetworkSettings.Networks[n]; ok {
			return net.JoinHostPort(ipOn(n), port), nil
		}
	}
	n := nets[0]
	out, err := t.r.capture(ctx, "", t.env, "docker", "network", "connect", n, me.ID)
	if err != nil && !strings.Contains(strings.ToLower(out), "already exists") {
		return "", fmt.Errorf("could not join network %s to reach %s: %v", n, c.name(), err)
	}
	t.joined = append(t.joined, n)
	t.note(fmt.Sprintf("joined network %s to reach %s (Dockup leaves it again after the check)", n, c.name()))
	if cs := t.r.inspect(ctx, t.env, me.ID); len(cs) == 1 {
		t.me = &cs[0]
	}
	return net.JoinHostPort(ipOn(n), port), nil
}

// leave disconnects Dockup from the networks it joined for the check.
func (t *healthTarget) leave() {
	if len(t.joined) == 0 || t.me == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, n := range t.joined {
		if _, err := t.r.capture(ctx, "", t.env, "docker", "network", "disconnect", n, t.me.ID); err != nil {
			t.m.log(fmt.Sprintf("==> health: could not leave network %s: %v", n, err))
		}
	}
}

// health polls the job's health check URL until it answers below 400.
func (r *Runner) health(ctx context.Context, j Job, env []string, m *masker) error {
	secs := j.HealthSecs
	if secs <= 0 {
		secs = 60
	}
	u, err := url.Parse(j.HealthURL)
	if err != nil || u.Host == "" {
		return fmt.Errorf("health check URL %q is not a valid URL", j.HealthURL)
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	t := &healthTarget{r: r, env: env, project: j.ComposeProject, u: u, host: u.Hostname(), port: port, m: m, said: map[string]bool{}}
	defer t.leave()
	m.log(fmt.Sprintf("==> health check %s (up to %ds)", j.HealthURL, secs))
	deadline := time.Now().Add(time.Duration(secs) * time.Second)
	orig := net.JoinHostPort(t.host, port)
	var last error
	for {
		dial, rerr := t.addr(ctx)
		if rerr != nil {
			last = rerr
		} else {
			d := &net.Dialer{Timeout: 5 * time.Second}
			proxy := http.ProxyFromEnvironment
			if dial != "" {
				proxy = nil // a container address is only reachable directly
			}
			tr := &http.Transport{
				DisableKeepAlives: true,
				Proxy:             proxy,
				DialContext: func(ctx context.Context, network, a string) (net.Conn, error) {
					if dial != "" && a == orig { // only the URL's own host goes to the resolved address
						a = dial
					}
					return d.DialContext(ctx, network, a)
				},
			}
			cl := &http.Client{Timeout: 5 * time.Second, Transport: tr}
			resp, err := cl.Get(j.HealthURL)
			if err == nil {
				io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
				resp.Body.Close()
				if resp.StatusCode < 400 {
					m.log(fmt.Sprintf("health OK (%d)", resp.StatusCode))
					return nil
				}
				last = fmt.Errorf("answered %d", resp.StatusCode)
			} else {
				last = err
			}
		}
		if time.Now().After(deadline) {
			msg := "health check timed out"
			if last != nil {
				msg += ": " + last.Error()
			}
			return errors.New(msg)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
