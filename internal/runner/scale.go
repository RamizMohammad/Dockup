package runner

// Load balancing and autoscaling (preview, off by default).
//
// A project that opts in gets, on the server that runs it:
//   - its chosen service deployed with Max replicas (compose up --scale),
//   - a small Caddy container in front of them, on the stack's network,
//     publishing the host port, that spreads requests over every running
//     replica (Docker's DNS name for the service returns them all),
//   - a watcher that keeps between 1 and Max replicas running by starting
//     and stopping those containers from their average CPU.
//
// Stopped replicas are already created, so scaling up is a docker start
// (no compose files, env or secrets needed after the deploy). The watcher
// runs in the process that deployed the stack: the hub for its own server,
// the agent for the others. See docs/research/load-balancing-autoscale.md.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// Scale is a project's load balancer and autoscaling setting.
type Scale struct {
	Service string `json:"service"`           // compose service to replicate
	Port    int    `json:"port"`              // port it listens on inside its container
	Publish int    `json:"publish"`           // host port the load balancer listens on
	Max     int    `json:"max"`               // most replicas (2 or 3)
	CPUUp   int    `json:"cpuUp,omitempty"`   // average CPU % per replica that adds one (default 70)
	CPUDown int    `json:"cpuDown,omitempty"` // average CPU % that removes one (default 20)
}

// ScaleStatus is what the watcher last saw, for the UI.
type ScaleStatus struct {
	ProjectID string    `json:"projectId"`
	Service   string    `json:"service"`
	Publish   int       `json:"publish"`
	Running   int       `json:"running"`
	Max       int       `json:"max"`
	CPU       float64   `json:"cpu"`             // average CPU % of the running replicas
	Event     string    `json:"event,omitempty"` // last scaling decision
	EventAt   time.Time `json:"eventAt,omitempty"`
	Seen      time.Time `json:"seen"`
}

const (
	scaleTick     = 15 * time.Second
	scaleUpAfter  = 2               // hot ticks in a row (30s) before adding a replica
	scaleDownAt   = 20              // cool ticks in a row (5 min) before removing one
	scaleCooldown = 1 * time.Minute // after any change
)

func (s Scale) withDefaults() Scale {
	if s.Max < 1 {
		s.Max = 3
	}
	if s.Max > 3 { // the preview caps it at 3
		s.Max = 3
	}
	if s.CPUUp <= 0 {
		s.CPUUp = 70
	}
	if s.CPUDown <= 0 || s.CPUDown >= s.CPUUp {
		s.CPUDown = s.CPUUp / 3
	}
	return s
}

// scaleArgs are added to `compose up` for a project with autoscaling.
func scaleArgs(j Job) []string {
	if j.Scale == nil {
		return nil
	}
	s := j.Scale.withDefaults()
	return []string{"--scale", s.Service + "=" + strconv.Itoa(s.Max)}
}

// scaleCheck refuses a service that cannot run more than once: a fixed host
// port, a fixed container name or host networking. It runs before `up`.
func (r *Runner) scaleCheck(ctx context.Context, dir string, env, args []string, s *Scale, m *masker) error {
	if s.Service == "" || s.Port <= 0 || s.Publish <= 0 {
		return errors.New("autoscale needs a service, its container port and a host port for the load balancer")
	}
	bin, pre := dockerCmd()
	a := append(append(append([]string{}, pre...), args...), "config", "--format", "json")
	out, err := r.capture(ctx, dir, env, bin, a...)
	if err != nil {
		return fmt.Errorf("autoscale: could not read the compose file: %w", err)
	}
	var cfg struct {
		Services map[string]struct {
			ContainerName string `json:"container_name"`
			NetworkMode   string `json:"network_mode"`
			Ports         []struct {
				Target    int    `json:"target"`
				Published string `json:"published"`
			} `json:"ports"`
		} `json:"services"`
	}
	if err := json.Unmarshal([]byte(out), &cfg); err != nil {
		return fmt.Errorf("autoscale: could not read the compose file: %w", err)
	}
	svc, ok := cfg.Services[s.Service]
	if !ok {
		var names []string
		for n := range cfg.Services {
			names = append(names, n)
		}
		sort.Strings(names)
		return fmt.Errorf("autoscale: no service %q in the compose file (services: %s)", s.Service, strings.Join(names, ", "))
	}
	if svc.ContainerName != "" {
		return fmt.Errorf("autoscale: service %q sets container_name, so only one copy can exist: remove container_name", s.Service)
	}
	if svc.NetworkMode == "host" {
		return fmt.Errorf("autoscale: service %q uses network_mode: host, so its copies would fight over the same port", s.Service)
	}
	for _, p := range svc.Ports {
		if p.Published != "" && p.Published != "0" {
			return fmt.Errorf("autoscale: service %q publishes host port %s, which only one copy can hold: remove that ports: line (or use expose:), the load balancer publishes port %d instead", s.Service, p.Published, s.Publish)
		}
	}
	m.log(fmt.Sprintf("==> autoscale: %s will run up to %d copies behind a load balancer on port %d", s.Service, s.withDefaults().Max, s.Publish))
	return nil
}

// ---- watcher registry ----

type scaleState struct {
	ProjectID string `json:"projectId"`
	Stack     string `json:"stack"`
	Scale     Scale  `json:"scale"`
}

type scaler struct {
	st     scaleState
	cancel context.CancelFunc
	mu     sync.Mutex
	status ScaleStatus
}

var scalers = struct {
	sync.Mutex
	m map[string]*scaler
}{m: map[string]*scaler{}}

func (r *Runner) scaleFile(projectID string) string {
	return filepath.Join(r.WorkDir, "scale", ComposeName(projectID)+".json")
}

func (r *Runner) readScale(projectID string) (scaleState, bool) {
	b, err := os.ReadFile(r.scaleFile(projectID))
	if err != nil {
		return scaleState{}, false
	}
	var st scaleState
	return st, json.Unmarshal(b, &st) == nil && st.Scale.Service != ""
}

func unwatch(projectID string) {
	scalers.Lock()
	if s := scalers.m[projectID]; s != nil {
		s.cancel()
		delete(scalers.m, projectID)
	}
	scalers.Unlock()
}

func (r *Runner) watch(st scaleState) {
	unwatch(st.ProjectID)
	ctx, cancel := context.WithCancel(context.Background())
	s := &scaler{st: st, cancel: cancel}
	s.status = ScaleStatus{ProjectID: st.ProjectID, Service: st.Scale.Service, Publish: st.Scale.Publish, Max: st.Scale.withDefaults().Max}
	scalers.Lock()
	scalers.m[st.ProjectID] = s
	scalers.Unlock()
	go s.loop(ctx)
}

// ResumeScalers starts the watchers of stacks deployed with autoscaling
// before this process started.
func (r *Runner) ResumeScalers() {
	fs, _ := filepath.Glob(filepath.Join(r.WorkDir, "scale", "*.json"))
	for _, f := range fs {
		var st scaleState
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &st) == nil && st.Scale.Service != "" {
			r.watch(st)
		}
	}
}

// ScaleStatuses is what every watcher in this process last saw.
func ScaleStatuses() []ScaleStatus {
	scalers.Lock()
	defer scalers.Unlock()
	out := []ScaleStatus{}
	for _, s := range scalers.m {
		s.mu.Lock()
		out = append(out, s.status)
		s.mu.Unlock()
	}
	return out
}

// holdScaler pauses a project's watcher while one of its jobs runs, so it
// never starts or stops containers under compose. The returned func resumes
// it, unless the job turned autoscaling off.
//
// A job helper skips this: the Dockup process that started it holds and
// resumes the watcher, from the same state file in the shared data folder.
func (r *Runner) holdScaler(j Job) func() {
	if j.CheckOnly || j.ProjectID == "" || os.Getenv(helperEnv) != "" {
		return func() {}
	}
	if _, ok := r.readScale(j.ProjectID); !ok {
		return func() {}
	}
	unwatch(j.ProjectID)
	return func() {
		if st, ok := r.readScale(j.ProjectID); ok {
			r.watch(st)
		}
	}
}

// scaleBalancer starts the load balancer (or keeps the one already up) in
// front of the copies `compose up` just started. It runs before the health
// check, which may go through it.
func (r *Runner) scaleBalancer(ctx context.Context, j Job, m *masker) error {
	m.begin("scale")
	s := j.Scale.withDefaults()
	env := os.Environ()
	var net string
	for _, c := range r.replicas(ctx, env, j.ComposeProject, s.Service) {
		if c.running {
			if cs := r.inspect(ctx, env, c.id); len(cs) == 1 && len(cs[0].nets()) > 0 {
				net = cs[0].nets()[0]
				break
			}
		}
	}
	if net == "" {
		return fmt.Errorf("autoscale: no running %s container to put the load balancer next to", s.Service)
	}
	return r.ensureLB(ctx, env, j.ProjectID, j.ComposeProject, net, s, m)
}

// dropLB removes a load balancer that a first deploy started before its
// health check failed.
func (r *Runner) dropLB(ctx context.Context, j Job, m *masker) {
	env := os.Environ()
	if out, _ := r.capture(ctx, "", env, "docker", "ps", "-aq", "--filter", "label=dockup.lb="+j.ProjectID); strings.TrimSpace(out) != "" {
		r.capture(ctx, "", env, "docker", append([]string{"rm", "-f"}, strings.Fields(out)...)...)
		m.log("==> autoscale: load balancer removed, the first deploy failed")
	}
}

// scaleAfter runs after a good deploy, once scaleBalancer has put the load
// balancer up: it brings the service down to one running copy and saves the
// state the watcher starts from. Without autoscaling it removes what an
// earlier deploy set up.
func (r *Runner) scaleAfter(ctx context.Context, j Job, m *masker) error {
	if j.Scale == nil {
		r.scaleOff(ctx, j, m)
		return nil
	}
	s := j.Scale.withDefaults()
	env := os.Environ()
	reps := r.replicas(ctx, env, j.ComposeProject, s.Service)
	// start small: one copy running, the rest stopped and ready
	running := 0
	for _, c := range reps {
		if !c.running {
			continue
		}
		running++
		if running > 1 {
			r.capture(ctx, "", env, "docker", "stop", "-t", "10", c.id)
		}
	}
	st := scaleState{ProjectID: j.ProjectID, Stack: j.ComposeProject, Scale: s}
	b, _ := json.Marshal(st)
	os.MkdirAll(filepath.Dir(r.scaleFile(j.ProjectID)), 0o750)
	if err := os.WriteFile(r.scaleFile(j.ProjectID), b, 0o640); err != nil {
		return err
	}
	m.log(fmt.Sprintf("==> autoscale: 1 of %d copies running, adds one above %d%% CPU, removes one below %d%% for 5 min", s.Max, s.CPUUp, s.CPUDown))
	return nil
}

// scaleOff removes the load balancer and stops watching. It only does
// anything for a project that was deployed with autoscaling.
func (r *Runner) scaleOff(ctx context.Context, j Job, m *masker) {
	if _, ok := r.readScale(j.ProjectID); !ok {
		return
	}
	unwatch(j.ProjectID)
	env := os.Environ()
	if out, _ := r.capture(ctx, "", env, "docker", "ps", "-aq", "--filter", "label=dockup.lb="+j.ProjectID); strings.TrimSpace(out) != "" {
		r.capture(ctx, "", env, "docker", append([]string{"rm", "-f"}, strings.Fields(out)...)...)
	}
	os.Remove(r.scaleFile(j.ProjectID))
	m.log("==> autoscale: load balancer removed")
}

// ---- load balancer ----

func lbImage() string { return envx.Or("LB_IMAGE", "caddy:2-alpine") }

// caddyfile spreads requests over every address the service name resolves
// to on the stack network, re-read every 2s. Caddy's active health checks do
// not run on such dynamic upstreams, so a copy that refuses or fails is
// skipped for 10s and the request retried on another (lb_try_duration).
func caddyfile(s Scale) string {
	return fmt.Sprintf(`{
	admin off
	auto_https off
}
:80 {
	reverse_proxy {
		dynamic a {
			name %s
			port %d
			refresh 2s
			versions ipv4
		}
		lb_policy least_conn
		lb_try_duration 5s
		fail_duration 10s
	}
}
`, s.Service, s.Port)
}

func (r *Runner) ensureLB(ctx context.Context, env []string, projectID, stack, net string, s Scale, m *masker) error {
	conf := caddyfile(s)
	sum := sha256.Sum256([]byte(conf + net + strconv.Itoa(s.Publish) + lbImage()))
	hash := hex.EncodeToString(sum[:8])
	name := "dockup-lb-" + stack
	if out, _ := r.capture(ctx, "", env, "docker", "ps", "-q", "--filter", "name=^"+name+"$", "--filter", "label=dockup.lb.conf="+hash); strings.TrimSpace(out) != "" {
		m.log("==> load balancer " + name + " already up on port " + strconv.Itoa(s.Publish))
		return nil
	}
	r.capture(ctx, "", env, "docker", "rm", "-f", name)
	m.log(fmt.Sprintf("==> starting load balancer %s on port %d -> %s:%d", name, s.Publish, s.Service, s.Port))
	args := []string{"run", "-d", "--name", name, "--network", net, "--restart", "unless-stopped",
		"-p", strconv.Itoa(s.Publish) + ":80", "--label", "dockup.lb=" + projectID, "--label", "dockup.lb.conf=" + hash,
		"-e", "CADDYFILE=" + conf, lbImage(),
		"sh", "-c", `printf '%s' "$CADDYFILE" > /etc/caddy/Caddyfile && exec caddy run --config /etc/caddy/Caddyfile --adapter caddyfile`}
	if err := r.stream(ctx, "", env, m, "docker", args...); err != nil {
		return fmt.Errorf("load balancer: %w", err)
	}
	return nil
}

// ---- the watcher ----

type replica struct {
	id      string
	num     int
	running bool
}

// replicas lists the service's containers, running or not, by number.
func (r *Runner) replicas(ctx context.Context, env []string, stack, service string) []replica {
	out, err := r.capture(ctx, "", env, "docker", "ps", "-a", "--no-trunc",
		"--filter", "label=com.docker.compose.project="+stack, "--filter", "label=com.docker.compose.service="+service,
		"--format", `{{.ID}} {{.State}} {{.Label "com.docker.compose.container-number"}}`)
	if err != nil {
		return nil
	}
	var rs []replica
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		n := 0
		if len(f) > 2 {
			n, _ = strconv.Atoi(f[2])
		}
		rs = append(rs, replica{id: f[0], num: n, running: f[1] == "running"})
	}
	sort.Slice(rs, func(i, k int) bool { return rs[i].num < rs[k].num })
	return rs
}

// avgCPU is the average CPU % of the given containers (100 = one core).
func avgCPU(ctx context.Context, ids []string) (float64, bool) {
	if len(ids) == 0 {
		return 0, false
	}
	c := exec.CommandContext(ctx, "docker", append([]string{"stats", "--no-stream", "--format", "{{.CPUPerc}}"}, ids...)...)
	out, err := c.Output()
	if err != nil {
		return 0, false
	}
	var sum float64
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(l), "%"), 64)
		if err == nil {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return sum / float64(n), true
}

func (s *scaler) note(ev string) {
	s.mu.Lock()
	s.status.Event, s.status.EventAt = ev, time.Now()
	s.mu.Unlock()
	log.Printf("autoscale %s: %s", s.st.Stack, ev)
}

func (s *scaler) loop(ctx context.Context) {
	sc := s.st.Scale.withDefaults()
	var hot, cool int
	var last time.Time
	run := &Runner{}
	t := time.NewTicker(scaleTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		reps := run.replicas(cctx, os.Environ(), s.st.Stack, sc.Service)
		var up, down []replica
		for _, r := range reps {
			if r.running {
				up = append(up, r)
			} else {
				down = append(down, r)
			}
		}
		ids := make([]string, len(up))
		for i, r := range up {
			ids[i] = r.id
		}
		cpu, ok := avgCPU(cctx, ids)
		s.mu.Lock()
		s.status.Running, s.status.CPU, s.status.Seen = len(up), cpu, time.Now()
		s.mu.Unlock()
		// nothing running means someone stopped the stack: leave it alone
		if !ok || len(up) == 0 {
			hot, cool = 0, 0
			cancel()
			continue
		}
		switch {
		case cpu >= float64(sc.CPUUp):
			hot, cool = hot+1, 0
		case cpu <= float64(sc.CPUDown) && len(up) > 1:
			hot, cool = 0, cool+1
		default:
			hot, cool = 0, 0
		}
		calm := time.Since(last) >= scaleCooldown
		switch {
		case hot >= scaleUpAfter && calm && len(up) < sc.Max:
			if len(down) == 0 {
				s.note(fmt.Sprintf("CPU %.0f%%, but no stopped copy left to start (deploy again to recreate it)", cpu))
				hot = 0
				break
			}
			if _, err := run.capture(cctx, "", os.Environ(), "docker", "start", down[0].id); err != nil {
				s.note("could not start a copy: " + err.Error())
			} else {
				s.note(fmt.Sprintf("CPU %.0f%%: scaled %s up to %d", cpu, sc.Service, len(up)+1))
				last = time.Now()
			}
			hot = 0
		case cool >= scaleDownAt && calm:
			// the newest copy goes first; it gets 10s to finish its requests
			if _, err := run.capture(cctx, "", os.Environ(), "docker", "stop", "-t", "10", up[len(up)-1].id); err != nil {
				s.note("could not stop a copy: " + err.Error())
			} else {
				s.note(fmt.Sprintf("CPU %.0f%% for 5 min: scaled %s down to %d", cpu, sc.Service, len(up)-1))
				last = time.Now()
			}
			cool = 0
		}
		cancel()
	}
}
