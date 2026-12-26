package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Preview makes a job deploy a pull request as a stack of its own, beside
// the project's main stack on the same server. The hub sets it; a job
// without it is an ordinary deploy.
//
// A preview stack:
//   - is checked out from the pull request's ref into its own folder,
//   - runs under its own compose project name (ComposeProject),
//   - publishes no host ports except Service:Port on HostPort,
//   - drops container_name, and the explicit names of volumes and networks
//     that are not external, so nothing is shared with the main stack,
//   - never touches the project's load balancer, hooks or health check.
type Preview struct {
	PR       int    `json:"pr"`
	Ref      string `json:"ref"`      // refs/pull/<n>/head
	Service  string `json:"service"`  // the service that gets HostPort
	Port     int    `json:"port"`     // its port inside the container
	HostPort int    `json:"hostPort"` // published on the server
}

var rePullRef = regexp.MustCompile(`^refs/pull/[0-9]{1,9}/head$`)

// key names what a job keeps on the server (checkout, env file, placed
// files list): the project, or the project and pull request for a preview.
func (j Job) key() string {
	if j.Preview != nil {
		return ComposeName(j.ProjectID) + "-pr-" + strconv.Itoa(j.Preview.PR)
	}
	return ComposeName(j.ProjectID)
}

// PreviewDir is where a preview's checkout lives on its server.
func (r *Runner) PreviewDir(j Job) string {
	return filepath.Join(r.WorkDir, "previews", j.key())
}

// check validates what a deploy needs; removing only needs the number.
func (p *Preview) check(deploy bool) error {
	switch {
	case p.PR <= 0:
		return errors.New("preview: no pull request number")
	case !deploy:
		return nil
	case !rePullRef.MatchString(p.Ref):
		return errors.New("preview: invalid pull request ref")
	case !reService.MatchString(p.Service):
		return errors.New("preview: invalid service name")
	case p.Port < 1 || p.Port > 65535 || p.HostPort < 1 || p.HostPort > 65535:
		return errors.New("preview: ports must be 1-65535")
	}
	return nil
}

var reService = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// previewFetch fetches the pull request's head into a ref of its own and
// returns what to reset the checkout to.
func (r *Runner) previewFetch(ctx context.Context, dir string, env []string, j Job, m *masker) (string, error) {
	const local = "refs/remotes/origin/dockup-preview"
	m.log("==> fetching pull request #" + strconv.Itoa(j.Preview.PR))
	if err := r.stream(ctx, dir, env, m, "git", "fetch", "--no-tags", "origin", "+"+j.Preview.Ref+":"+local); err != nil {
		return "", fmt.Errorf("git fetch pull request #%d: %w", j.Preview.PR, err)
	}
	return local, nil
}

// composeAtLeast reports whether the docker compose in use is version
// maj.min.patch or newer (unknown versions count as new enough).
func (r *Runner) composeAtLeast(ctx context.Context, env []string, maj, min, patch int) (string, bool) {
	bin, pre := dockerCmd()
	out, err := r.capture(ctx, "", env, bin, append(append([]string{}, pre...), "version", "--short")...)
	v := strings.TrimPrefix(strings.TrimSpace(out), "v")
	if err != nil || v == "" {
		return v, true
	}
	f := strings.FieldsFunc(v, func(c rune) bool { return c == '.' || c == '-' || c == '+' })
	want := []int{maj, min, patch}
	for i := 0; i < 3; i++ {
		if i >= len(f) {
			return v, true
		}
		n, err := strconv.Atoi(f[i])
		if err != nil {
			return v, true
		}
		if n != want[i] {
			return v, n > want[i]
		}
	}
	return v, true
}

// previewOverride writes the compose override that keeps a preview apart
// from the main stack, and returns its path. args are the compose arguments
// so far (-p, -f, env files, profiles).
func (r *Runner) previewOverride(ctx context.Context, cdir string, env, args []string, j Job, m *masker) (string, error) {
	pv := j.Preview
	if v, ok := r.composeAtLeast(ctx, env, 2, 24, 4); !ok {
		return "", fmt.Errorf("pull request previews need Docker Compose 2.24.4 or newer on this server (it has %s)", v)
	}
	bin, pre := dockerCmd()
	a := append(append(append([]string{}, pre...), args...), "config", "--format", "json")
	out, err := r.capture(ctx, cdir, env, bin, a...)
	if err != nil {
		return "", fmt.Errorf("preview: docker compose config failed: %w (run the project's check)", err)
	}
	var cfg struct {
		Services map[string]map[string]json.RawMessage `json:"services"`
		Volumes  map[string]struct {
			Name     string `json:"name"`
			External any    `json:"external"`
		} `json:"volumes"`
		Networks map[string]struct {
			Name     string `json:"name"`
			External any    `json:"external"`
		} `json:"networks"`
	}
	if err := json.Unmarshal([]byte(out), &cfg); err != nil {
		return "", errors.New("preview: could not read the compose configuration")
	}
	if _, ok := cfg.Services[pv.Service]; !ok {
		var names []string
		for n := range cfg.Services {
			names = append(names, n)
		}
		sort.Strings(names)
		return "", fmt.Errorf("preview: the compose file has no service %q (it has %s)", pv.Service, strings.Join(names, ", "))
	}
	q := strconv.Quote
	var b strings.Builder
	b.WriteString("# written by Dockup for pull request #" + strconv.Itoa(pv.PR) + ", removed after the run\nservices:\n")
	var svcs []string
	for n := range cfg.Services {
		svcs = append(svcs, n)
	}
	sort.Strings(svcs)
	for _, n := range svcs {
		s := cfg.Services[n]
		b.WriteString("  " + q(n) + ":\n")
		if n == pv.Service {
			fmt.Fprintf(&b, "    ports: !override\n      - target: %d\n        published: %q\n        protocol: tcp\n", pv.Port, strconv.Itoa(pv.HostPort))
		} else {
			b.WriteString("    ports: !reset []\n")
		}
		if _, ok := s["container_name"]; ok {
			b.WriteString("    container_name: !reset \"\"\n")
			m.log("==> preview: " + n + " runs without its container_name")
		}
		if raw, ok := s["network_mode"]; ok && strings.Contains(string(raw), "host") {
			return "", fmt.Errorf("preview: service %s uses host networking, which a second copy of the stack cannot share", n)
		}
	}
	own := func(key, name string, external any) bool {
		ext, _ := external.(bool)
		return !ext && name != "" && name != j.ComposeProject+"_"+key
	}
	var vols, nets []string
	for k, v := range cfg.Volumes {
		if own(k, v.Name, v.External) {
			vols = append(vols, k)
		}
	}
	for k, v := range cfg.Networks {
		if own(k, v.Name, v.External) {
			nets = append(nets, k)
		}
	}
	sort.Strings(vols)
	sort.Strings(nets)
	if len(vols) > 0 {
		b.WriteString("volumes:\n")
		for _, k := range vols {
			b.WriteString("  " + q(k) + ":\n    name: !reset \"\"\n")
		}
		m.log("==> preview: volumes " + strings.Join(vols, ", ") + " get names of their own")
	}
	if len(nets) > 0 {
		b.WriteString("networks:\n")
		for _, k := range nets {
			b.WriteString("  " + q(k) + ":\n    name: !reset \"\"\n")
		}
		m.log("==> preview: networks " + strings.Join(nets, ", ") + " get names of their own")
	}
	p := filepath.Join(cdir, ".dockup-preview.yml")
	os.Remove(p) // never write through a leftover symlink
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", fmt.Errorf("preview: write override: %w", err)
	}
	_, werr := f.WriteString(b.String())
	if cerr := f.Close(); werr != nil || cerr != nil {
		os.Remove(p)
		return "", fmt.Errorf("preview: write override: %v %v", werr, cerr)
	}
	m.log(fmt.Sprintf("==> preview: %s:%d published on port %d, every other host port left out", pv.Service, pv.Port, pv.HostPort))
	return p, nil
}

// previewDown removes a preview stack: its containers, networks, the
// volumes and images it created, and its checkout.
func (r *Runner) previewDown(ctx context.Context, j Job, env []string, m *masker) error {
	m.begin("down")
	bin, pre := dockerCmd()
	a := append(append([]string{}, pre...), "-p", j.ComposeProject, "down", "--remove-orphans", "--timeout", "20")
	m.log("$ " + filepath.Base(bin) + " " + strings.Join(a, " "))
	if err := r.stream(ctx, "", env, m, bin, a...); err != nil {
		if ctx.Err() != nil {
			return err
		}
		return fmt.Errorf("compose down: %w", err)
	}
	label := "label=com.docker.compose.project=" + j.ComposeProject
	// volumes and images that carry the preview's own project label: those
	// of the main stack carry its name, so they are never matched
	if out, _ := r.capture(ctx, "", env, "docker", "volume", "ls", "-q", "--filter", label); strings.TrimSpace(out) != "" {
		vs := strings.Fields(out)
		if _, err := r.capture(ctx, "", env, "docker", append([]string{"volume", "rm"}, vs...)...); err == nil {
			m.log("==> removed volumes " + strings.Join(vs, ", "))
		} else {
			m.log("(some preview volumes could not be removed)")
		}
	}
	if out, _ := r.capture(ctx, "", env, "docker", "image", "ls", "-q", "--filter", label); strings.TrimSpace(out) != "" {
		if _, err := r.capture(ctx, "", env, "docker", append([]string{"image", "rm", "-f"}, strings.Fields(out)...)...); err == nil {
			m.log("==> removed the images built for the preview")
		}
	}
	dir := r.PreviewDir(j)
	if _, err := os.Stat(dir); err == nil {
		if err := os.RemoveAll(dir); err != nil {
			m.log("(could not remove the checkout " + dir + ": " + err.Error() + ")")
		} else {
			m.log("==> removed the checkout " + dir)
		}
	}
	os.Remove(filepath.Join(r.WorkDir, "files", j.key()+".list"))
	return nil
}
