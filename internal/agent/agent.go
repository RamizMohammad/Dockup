// Package agent is the remote worker: it keeps one outbound SSE connection to
// the hub (no inbound ports needed), runs jobs locally and streams logs back.
package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/selfupdate"
)

type Agent struct {
	Hub, Token, DataDir, Version string

	mu     sync.Mutex
	cancel map[string]context.CancelFunc
	run    *runner.Runner
	post   *http.Client

	updating bool               // a self-update is under way
	drop     context.CancelFunc // ends the current connection to the hub
	moving   bool               // following the hub to its new address
	replaced bool               // another machine took this server over
}

var errReplaced = errors.New("replaced by another machine")

func (a *Agent) isReplaced() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.replaced
}

// hub is the hub's address, which changes when the hub moves.
func (a *Agent) hub() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Hub
}

func (a *Agent) Run(ctx context.Context) error {
	a.cancel = map[string]context.CancelFunc{}
	a.run = &runner.Runner{WorkDir: a.DataDir}
	a.run.ResumeScalers()
	a.post = &http.Client{Timeout: 20 * time.Second}
	a.Hub = strings.TrimRight(a.Hub, "/")
	backoff := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := a.connect(ctx)
		if ctx.Err() != nil {
			break
		}
		if errors.Is(err, errReplaced) || a.isReplaced() {
			log.Printf("agent: this server's token now runs on another machine, so this agent stopped connecting. " +
				"Remove this agent (docker compose -f docker-compose.agent.yml down), or give it a new token from the Servers page")
			<-ctx.Done()
			break
		}
		if time.Since(start) > 30*time.Second {
			backoff = time.Second
		}
		log.Printf("agent: disconnected (%v), retrying in %s", err, backoff)
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
	a.mu.Lock()
	for _, c := range a.cancel {
		c()
	}
	a.mu.Unlock()
	return nil
}

func (a *Agent) ping() {
	h, o, d := runner.Info()
	a.mu.Lock()
	running := []string{}
	for id := range a.cancel {
		running = append(running, id)
	}
	a.mu.Unlock()
	// selfUpdate: "" when this agent can update itself on the hub's request,
	// otherwise why not (older agents send nothing)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	why := ""
	if err := selfupdate.Check(ctx); err != nil {
		why = err.Error()
	}
	cancel()
	// services: every container of the Compose stacks here, for the hub's
	// service offline alerts; servicesErr when Docker could not be asked
	sctx, scancel := context.WithTimeout(context.Background(), 15*time.Second)
	svcs, serr := a.run.ServiceStates(sctx)
	scancel()
	msg := map[string]any{"hostname": h, "os": o, "docker": d, "version": a.Version, "running": running, "selfUpdate": why, "scale": runner.ScaleStatuses(), "services": svcs}
	if serr != nil {
		msg["services"], msg["servicesErr"] = []runner.ContainerState{}, serr.Error()
	}
	b, _ := json.Marshal(msg)
	a.do("POST", "/api/agent/ping", bytes.NewReader(b), "application/json")
}

func (a *Agent) do(method, path string, body io.Reader, ct string) error {
	req, err := http.NewRequest(method, a.hub()+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.Token)
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	resp, err := a.post.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("hub answered %d", resp.StatusCode)
	}
	return nil
}

func (a *Agent) connect(parent context.Context) error {
	ctx, drop := context.WithCancel(parent)
	defer drop()
	a.mu.Lock()
	a.drop = drop
	a.mu.Unlock()
	hub := a.hub()
	req, _ := http.NewRequestWithContext(ctx, "GET", hub+"/api/agent/stream", nil)
	req.Header.Set("Authorization", "Bearer "+a.Token)
	req.Header.Set("X-Dockup-Machine", a.machineID())
	if h := runner.HostName(); h != "" {
		req.Header.Set("X-Dockup-Host", h)
	}
	req.Header.Set("Accept", "text/event-stream")
	cl := &http.Client{} // no timeout: long-lived stream
	resp, err := cl.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 409 {
		return errReplaced
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("hub answered %d (check token)", resp.StatusCode)
	}
	log.Printf("agent: connected to %s", hub)
	go a.ping()

	// heartbeat info refresh while connected
	hbCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-t.C:
				a.ping()
			}
		}
	}()

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	var event, data string
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = strings.TrimPrefix(line, "data: ")
		case line == "":
			if event != "" {
				a.handle(ctx, event, data)
			}
			event, data = "", ""
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return io.EOF
}

func (a *Agent) handle(ctx context.Context, event, data string) {
	switch event {
	case "job":
		var j runner.Job
		if json.Unmarshal([]byte(data), &j) != nil {
			return
		}
		go a.execute(ctx, j)
	case "update":
		var in struct{ Version string }
		if json.Unmarshal([]byte(data), &in) != nil {
			return
		}
		go a.selfUpdate(ctx, in.Version)
	case "pack":
		var in struct {
			ID    string            `json:"id"`
			Paths []runner.PackPath `json:"paths"`
		}
		if json.Unmarshal([]byte(data), &in) != nil {
			return
		}
		go a.pack(in.ID, in.Paths)
	case "stacks":
		var in struct {
			ID string `json:"id"`
		}
		if json.Unmarshal([]byte(data), &in) != nil || in.ID == "" {
			return
		}
		go a.reportStacks(ctx, in.ID)
	case "hub-moved":
		var m moveMsg
		if json.Unmarshal([]byte(data), &m) != nil {
			return
		}
		go a.follow(ctx, m)
	case "replaced":
		a.mu.Lock()
		a.replaced = true
		a.mu.Unlock()
	case "unpack":
		go a.unpack(ctx)
	case "cancel":
		var id string
		json.Unmarshal([]byte(data), &id)
		a.mu.Lock()
		if c := a.cancel[id]; c != nil {
			c()
		}
		a.mu.Unlock()
	}
}

// selfUpdate moves this agent to the hub's version: pull the image, then hand
// over to a helper container that recreates this one. The current agent keeps
// running if anything fails before the helper takes over.
func (a *Agent) selfUpdate(ctx context.Context, version string) {
	a.mu.Lock()
	n, busy := len(a.cancel), a.updating
	if !busy && n == 0 {
		a.updating = true
	}
	a.mu.Unlock()
	switch {
	case busy:
		return
	case n > 0:
		a.reportUpdate("failed", fmt.Sprintf("%d build(s) are running on this server; update when they finish", n))
		return
	}
	log.Printf("agent: updating to %s", version)
	err := selfupdate.Start(ctx, version, a.reportUpdate)
	if err != nil {
		a.mu.Lock()
		a.updating = false
		a.mu.Unlock()
		a.reportUpdate("failed", err.Error())
	}
}

func (a *Agent) reportUpdate(state, msg string) {
	log.Printf("agent: update %s: %s", state, msg)
	b, _ := json.Marshal(map[string]string{"state": state, "message": msg})
	for i := 0; i < 3; i++ {
		if a.do("POST", "/api/agent/update", bytes.NewReader(b), "application/json") == nil {
			return
		}
		time.Sleep(time.Second)
	}
}

func (a *Agent) execute(parent context.Context, j runner.Job) {
	ctx, cancel := context.WithCancel(parent)
	a.mu.Lock()
	if a.cancel[j.BuildID] != nil { // duplicate delivery
		a.mu.Unlock()
		cancel()
		return
	}
	if a.updating {
		a.mu.Unlock()
		cancel()
		body, _ := json.Marshal(map[string]any{"buildId": j.BuildID, "err": "the agent is restarting for an update; run the build again in a minute"})
		a.do("POST", "/api/agent/done", bytes.NewReader(body), "application/json")
		return
	}
	a.cancel[j.BuildID] = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		delete(a.cancel, j.BuildID)
		a.mu.Unlock()
	}()

	ls := &logSender{a: a, id: j.BuildID, flushed: make(chan struct{})}
	go ls.loop()
	res := a.run.Run(ctx, j, ls.add)
	ls.stop()

	body, _ := json.Marshal(map[string]any{"buildId": j.BuildID, "commit": res.Commit, "err": res.Err, "changes": res.Changes, "config": res.Config, "repoFile": res.Repo})
	for i := 0; i < 6; i++ {
		if err := a.do("POST", "/api/agent/done", bytes.NewReader(body), "application/json"); err == nil {
			return
		}
		time.Sleep(time.Duration(i+1) * 2 * time.Second)
	}
	log.Printf("agent: could not report result for build %s", j.BuildID)
}

// logSender batches console lines (200ms) so UI streaming feels live without
// one HTTP request per line.
type logSender struct {
	a       *Agent
	id      string
	mu      sync.Mutex
	buf     []string
	done    bool
	flushed chan struct{}
}

func (l *logSender) add(s string) {
	l.mu.Lock()
	l.buf = append(l.buf, s)
	l.mu.Unlock()
}

func (l *logSender) take() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buf
	l.buf = nil
	return b
}

func (l *logSender) send(lines []string) {
	if len(lines) == 0 {
		return
	}
	body := []byte(strings.Join(lines, "\n") + "\n")
	for i := 0; i < 4; i++ {
		if l.a.do("POST", "/api/agent/log?build="+l.id, bytes.NewReader(body), "text/plain") == nil {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (l *logSender) loop() {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		l.send(l.take())
		l.mu.Lock()
		d := l.done
		l.mu.Unlock()
		if d {
			l.send(l.take())
			close(l.flushed)
			return
		}
	}
}

func (l *logSender) stop() {
	l.mu.Lock()
	l.done = true
	l.mu.Unlock()
	<-l.flushed
}

// reportStacks sends the hub the Compose stacks on this server, so an admin
// can adopt one that Dockup does not run yet.
func (a *Agent) reportStacks(ctx context.Context, id string) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out := map[string]any{}
	if list, err := a.run.ListStacks(ctx); err != nil {
		out["err"] = err.Error()
	} else {
		out["stacks"] = list
	}
	b, _ := json.Marshal(out)
	if err := a.do("POST", "/api/agent/stacks/"+id, bytes.NewReader(b), "application/json"); err != nil {
		log.Printf("agent: sending the running stacks failed: %v", err)
	}
}
