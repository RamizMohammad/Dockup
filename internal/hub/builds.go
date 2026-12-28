package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/cron"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// ---------------- log hub (file backed, live fan-out) ----------------

type logHub struct {
	db      *store.Store
	mu      sync.Mutex
	files   map[string]*os.File
	subs    map[string]map[chan struct{}]struct{}
	onStage func(buildID, name, status string, at time.Time)
}

// TimeFormat prefixes every console line on disk ("<ts>\t<text>").
const TimeFormat = "2006-01-02T15:04:05.000Z07:00"

func newLogHub(db *store.Store) *logHub {
	return &logHub{db: db, files: map[string]*os.File{}, subs: map[string]map[chan struct{}]struct{}{}}
}

func (l *logHub) Append(id string, lines ...string) {
	if len(lines) == 0 {
		return
	}
	l.mu.Lock()
	f := l.files[id]
	if f == nil {
		var err error
		f, err = os.OpenFile(l.db.LogPath(id), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			l.mu.Unlock()
			return
		}
		l.files[id] = f
	}
	var b bytes.Buffer
	now := time.Now()
	ts := now.UTC().Format(TimeFormat)
	var stages [][2]string
	for _, s := range lines {
		if strings.HasPrefix(s, runner.StagePrefix) {
			if f := strings.Fields(strings.TrimPrefix(s, runner.StagePrefix)); len(f) == 2 {
				stages = append(stages, [2]string{f[0], f[1]})
			}
		}
		b.WriteString(ts)
		b.WriteByte('\t')
		b.WriteString(strings.ReplaceAll(s, "\r", ""))
		b.WriteByte('\n')
	}
	f.Write(b.Bytes())
	for ch := range l.subs[id] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	l.mu.Unlock()
	if l.onStage != nil {
		for _, st := range stages {
			l.onStage(id, st[0], st[1], now)
		}
	}
}

func (l *logHub) Close(id string) {
	l.mu.Lock()
	if f := l.files[id]; f != nil {
		f.Close()
		delete(l.files, id)
	}
	for ch := range l.subs[id] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	l.mu.Unlock()
}

func (l *logHub) Sub(id string) (chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	l.mu.Lock()
	if l.subs[id] == nil {
		l.subs[id] = map[chan struct{}]struct{}{}
	}
	l.subs[id][ch] = struct{}{}
	l.mu.Unlock()
	return ch, func() {
		l.mu.Lock()
		delete(l.subs[id], ch)
		l.mu.Unlock()
	}
}

// stageEvent records a pipeline stage transition reported in the log stream.
func (h *Hub) stageEvent(id, name, status string, at time.Time) {
	h.db.Update(func(s *store.State) {
		for _, b := range s.Builds {
			if b.ID != id {
				continue
			}
			for i := range b.Stages {
				if b.Stages[i].Name == name && b.Stages[i].End.IsZero() {
					b.Stages[i].Status = status
					if status != "running" {
						b.Stages[i].End = at
					}
					return
				}
			}
			if status == "running" {
				b.Stages = append(b.Stages, store.Stage{Name: name, Status: status, Start: at})
			}
		}
	})
}

// ---------------- queue ----------------

func (h *Hub) serverByID(s *store.State, id string) *store.Server {
	for _, sv := range s.Servers {
		if sv.ID == id {
			return sv
		}
	}
	return nil
}

func (h *Hub) projectByID(s *store.State, id string) *store.Project {
	for _, p := range s.Projects {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (h *Hub) enqueue(pid, action, trigger, by string, params map[string]string, commit string) (*store.Build, error) {
	return h.enqueueWith(pid, action, trigger, by, params, commit, "")
}

// enqueueWith is enqueue with a one-off build cache choice for a deploy:
// "on" builds with the cache, "off" without it, "" follows the project.
func (h *Hub) enqueueWith(pid, action, trigger, by string, params map[string]string, commit, cache string) (*store.Build, error) {
	return h.enqueueFor(pid, 0, action, trigger, by, params, commit, cache)
}

// enqueueFor queues a build of the project's own stack (preview 0) or of
// the preview stack of pull request preview.
func (h *Hub) enqueueFor(pid string, preview int, action, trigger, by string, params map[string]string, commit, cache string) (*store.Build, error) {
	return h.enqueueBranch(pid, preview, action, trigger, by, params, commit, cache, "")
}

// enqueueBranch is enqueueFor with a one-off branch for a deploy or rollback
// of a git project's own stack. The project's saved branch is not changed:
// "" (or the saved branch itself) deploys the saved branch.
func (h *Hub) enqueueBranch(pid string, preview int, action, trigger, by string, params map[string]string, commit, cache, branch string) (*store.Build, error) {
	return h.enqueueChain(pid, preview, action, trigger, by, params, commit, cache, branch, nil)
}

// enqueueChain is enqueueBranch for a deploy that a deploy chain started:
// chain names the successful deploy of the project before it.
func (h *Hub) enqueueChain(pid string, preview int, action, trigger, by string, params map[string]string, commit, cache, branch string, chain *store.ChainRef) (*store.Build, error) {
	if to := h.movedTo(); to != "" {
		return nil, fmt.Errorf("this hub has moved to %s: deploy from there", to)
	}
	var out *store.Build
	var err error
	var ask bool // the deploy waits for an admin's approval
	var askP store.Project
	h.db.Update(func(s *store.State) {
		p := h.projectByID(s, pid)
		if p == nil {
			err = errors.New("project not found")
			return
		}
		if p.Disabled && trigger != "manual" {
			err = errors.New("project disabled")
			return
		}
		switch action {
		case "deploy", "restart", "stop", "down", "pull", "rollback", "poll":
		default:
			err = errors.New("unknown action")
			return
		}
		// a tag push the trigger rules deploy comes as branch refs/tags/<tag>,
		// with the commit the tag pointed to (old agents deploy that commit)
		tag, tagCommit := "", ""
		if t, ok := strings.CutPrefix(branch, "refs/tags/"); ok {
			tag, tagCommit, branch, commit = t, commit, "", ""
			if p.Source.Kind != "git" || preview != 0 || action != "deploy" || !runner.ValidTag(tag) {
				err = errors.New("only a deploy of a git project can use a tag")
				return
			}
		}
		if branch != "" {
			if p.Source.Kind != "git" || preview != 0 || (action != "deploy" && action != "rollback") {
				err = errors.New("only a deploy of a git project can use another branch")
				return
			}
			if branch == savedBranch(p) {
				branch = "" // the saved branch: an ordinary deploy
			}
		}
		// validate params against declaration
		clean, secrets := map[string]string{}, map[string]string{}
		for _, d := range p.Params {
			v, ok := params[d.Name]
			if !ok {
				v = d.Default
			}
			if d.Choices != "" {
				okc := false
				for _, c := range strings.Split(d.Choices, ",") {
					if strings.TrimSpace(c) == v {
						okc = true
					}
				}
				if !okc {
					err = fmt.Errorf("parameter %s must be one of %s", d.Name, d.Choices)
					return
				}
			}
			clean[d.Name] = v
			if d.Secret {
				secrets[d.Name] = v
			}
		}
		// secret values are sealed at rest; the plain map only says "****"
		sealed := ""
		if len(secrets) > 0 {
			raw, _ := json.Marshal(secrets)
			sealed = h.db.Seal(string(raw))
			for k := range secrets {
				clean[k] = "****"
			}
		}
		// automatic triggers coalesce: one pending deploy is enough
		if trigger != "manual" && action == "deploy" && tag == "" {
			for _, x := range s.Builds {
				if x.ProjectID == pid && x.Preview == preview && (x.Status == "queued" || x.Status == "awaiting") && x.Action == "deploy" && x.Trigger != "manual" && x.Commit == "" && x.Tag == "" {
					c := publicBuild(x)
					out = &c
					return
				}
			}
		}
		s.NextNum[pid]++
		b := &store.Build{ID: store.NewID(), ProjectID: pid, Number: s.NextNum[pid], Action: action, Status: "queued",
			Trigger: trigger, By: by, Params: clean, SecretEnc: sealed, ServerID: p.ServerID, Queued: time.Now(), Commit: commit, Preview: preview, Branch: branch, Chain: chain}
		b.Tag, b.TagCommit = tag, tagCommit
		if action == "deploy" || action == "rollback" {
			b.Cache = cache
			// a preview is not production, and an automatic rollback only
			// brings back code that already ran
			if p.RequireApproval && preview == 0 && trigger != triggerRollback {
				b.Status = "awaiting"
				b.Approval = &store.Approval{State: "pending", Expires: b.Queued.Add(approvalWait(p))}
				ask, askP = true, *p
			}
		}
		s.Builds = append(s.Builds, b)
		c := publicBuild(b)
		out = &c
	})
	if err == nil && ask {
		h.approvalRequested(askP, *out)
	}
	if err == nil {
		h.pump()
	}
	return out, err
}

func (h *Hub) pumpLoop(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.checkTimeouts()
			h.pump()
		}
	}
}

// usesSlot reports whether a build takes one of its server's build slots.
// SCM polls only ask git whether the branch moved, so they never wait.
func usesSlot(b *store.Build) bool { return b.Action != "poll" }

type startItem struct {
	b  store.Build
	p  store.Project
	sv store.Server
}

func (h *Hub) pump() {
	h.mu.Lock()
	online := map[string]bool{}
	for id := range h.agents {
		online[id] = true
	}
	h.mu.Unlock()
	hold := h.updatingServers()

	var start []startItem
	var timedOut []string
	h.db.Mutate(func(s *store.State) bool {
		// one build at a time per stack: the project's own, or one preview
		busy := map[string]bool{}
		used := map[string]int{} // build slots in use per server
		for _, b := range s.Builds {
			if b.Status == "running" {
				busy[stackKey(b)] = true
				if usesSlot(b) {
					used[b.ServerID]++
				}
			}
		}
		changed := false
		wait := func(b *store.Build, why string) {
			if b.Wait != why {
				b.Wait, changed = why, true
			}
		}
		for _, b := range s.Builds {
			if b.Status != "queued" {
				continue
			}
			if busy[stackKey(b)] {
				wait(b, "")
				continue
			}
			p, sv := h.projectByID(s, b.ProjectID), h.serverByID(s, b.ServerID)
			if p == nil || sv == nil {
				b.Status, b.Finished, b.Reason = "failed", time.Now(), "project or server removed"
				timedOut = append(timedOut, b.ID)
				continue
			}
			if hold[sv.ID] {
				wait(b, "")
				continue // the agent is restarting on a new version
			}
			if !sv.Local && !online[sv.ID] {
				wait(b, "")
				if time.Since(b.Queued) > 5*time.Minute {
					b.Status, b.Finished, b.Reason = "failed", time.Now(), "server "+sv.Name+" offline for 5 minutes"
					timedOut = append(timedOut, b.ID)
				}
				continue
			}
			if sv.Slots > 0 && usesSlot(b) && used[sv.ID] >= sv.Slots {
				wait(b, fmt.Sprintf("waiting for a build slot on %s (%d of %d in use)", sv.Name, used[sv.ID], sv.Slots))
				continue
			}
			b.Status, b.Started, b.Wait = "running", time.Now(), ""
			busy[stackKey(b)] = true
			if usesSlot(b) {
				used[sv.ID]++
			}
			start = append(start, startItem{*b, *p, *sv})
		}
		return len(start) > 0 || len(timedOut) > 0 || changed
	})
	for _, id := range timedOut {
		h.logs.Append(id, "==> failed: server offline, or project/server removed")
		h.logs.Close(id)
	}
	for _, it := range start {
		// starting may call GitHub for a token: never hold up the caller
		go h.startBuild(it)
	}
}

// buildNoCache reports whether a build skips the Docker build cache: the
// deploy's own choice when it made one, otherwise the project's setting.
func buildNoCache(b store.Build, p store.Project) bool {
	switch b.Cache {
	case "off":
		return true
	case "on":
		return false
	}
	return p.NoCache
}

func (h *Hub) jobFor(b store.Build, p store.Project) (runner.Job, error) {
	// a fresh map: b.Params is shared with the stored build, which must never
	// receive the unsealed secret values
	params := map[string]string{}
	for k, v := range b.Params {
		params[k] = v
	}
	if b.SecretEnc != "" {
		raw, err := h.db.Open(b.SecretEnc)
		if err != nil {
			return runner.Job{}, errors.New("cannot decrypt the build's secret parameters (secret key changed?)")
		}
		var sec map[string]string
		if err := json.Unmarshal([]byte(raw), &sec); err != nil {
			return runner.Job{}, errors.New("corrupt secret parameters")
		}
		for k, v := range sec {
			params[k] = v
		}
	}
	j := runner.Job{BuildID: b.ID, Action: b.Action, ProjectID: p.ID, ComposeProject: p.StackName(runner.ComposeName),
		SourceKind: p.Source.Kind, Path: p.Source.Path, CheckoutDir: p.Source.CheckoutDir, Repo: p.Source.Repo, Branch: p.Source.Branch, ComposeFile: p.Source.ComposeFile,
		MoreCompose: p.Source.MoreCompose, ProjectDir: p.Source.ProjectDir, Dockerfile: dockerfileJob(&p),
		EnvFile: p.EnvFile, Files: jobFiles(p.Files), Params: params, Profiles: strings.Split(p.Profiles, ","), PreCmd: p.PreCmd, PostCmd: p.PostCmd,
		HealthURL: p.HealthURL, HealthSecs: p.HealthSecs, NoCache: buildNoCache(b, p), Pull: p.Pull}
	if j.Branch == "" {
		j.Branch = "main"
	}
	switch {
	case b.Branch != "":
		j.Branch = b.Branch // a one-off deploy of another branch
	case b.Preview == 0 && b.Action != "deploy" && b.Action != "rollback" && b.Action != "poll" && p.LiveBranch != "":
		// restart, pull, stop and down keep the code of the branch that is
		// running, not the saved branch a deploy would bring back
		j.Branch = p.LiveBranch
	}
	if b.Action == "poll" {
		j.CheckOnly = true
	}
	for _, d := range p.Params {
		if d.Secret {
			j.SecretParams = append(j.SecretParams, d.Name)
		}
	}
	if p.Source.Kind == "git" && (b.Action == "deploy" || b.Action == "rollback") {
		j.PrevCommit = p.LastCommit
	}
	if b.Action == "deploy" || b.Action == "rollback" {
		j.ConfigKey = h.db.ConfigKey(p.ID)
	}
	if b.Action == "rollback" || (b.Action == "deploy" && b.Commit != "") {
		j.Commit = b.Commit
		j.Action = "deploy"
	}
	if t, _ := effTriggers(&p); !t.OnBranch() && b.Preview == 0 && p.LastCommit != "" && p.Source.Kind == "git" &&
		(b.Action == "restart" || b.Action == "pull" || b.Action == "stop" || b.Action == "down") {
		// a project that deploys only tags keeps the code of the tag that runs,
		// not the head of the branch
		j.Commit = p.LastCommit
	}
	if b.Tag != "" {
		j.Tag = b.Tag
		if b.TagCommit != "" {
			j.Commit = b.TagCommit // what was pushed; also lets an older agent deploy it
		}
	}
	if rc := p.RepoConfig; rc != nil && rc.Enabled && b.Preview == 0 && (j.Action == "deploy" || j.Action == "restart") {
		j.RepoConfig = &runner.RepoConfig{Hooks: rc.Hooks, KeepCache: b.Cache != ""}
	}
	if sc := p.Scale; sc != nil && sc.Enabled && j.Action == "deploy" {
		j.Scale = &runner.Scale{Service: sc.Service, Port: sc.Port, Publish: sc.Publish, Max: sc.Max, CPUUp: sc.CPUUp, CPUDown: sc.CPUDown}
	}
	if p.EnvEnc != "" {
		v, err := h.db.Open(p.EnvEnc)
		if err != nil {
			return j, errors.New("cannot decrypt project env (secret key changed?)")
		}
		j.EnvInline = v
	}
	if p.Source.Kind == "git" && p.Source.Installation != 0 {
		tok, err := h.installationToken(p.Source.Installation, p.Source.Repo)
		if err != nil {
			return j, fmt.Errorf("GitHub App: %w", err)
		}
		j.GitToken = tok
	} else if p.Source.CredentialID != "" {
		var enc, kind string
		h.db.Update(func(s *store.State) {
			for _, c := range s.Credentials {
				if c.ID == p.Source.CredentialID {
					enc, kind = c.Enc, c.Kind
					c.Used, c.UsedBy = time.Now(), fmt.Sprintf("%s #%d", p.Name, b.Number)
				}
			}
		})
		if enc == "" {
			return j, errors.New("the project's git credential no longer exists")
		}
		v, err := h.db.Open(enc)
		if err != nil {
			return j, errors.New("cannot decrypt credential")
		}
		if kind == "ssh-key" {
			j.SSHKey = v
		} else {
			j.GitToken = v
		}
	}
	return j, nil
}

func (h *Hub) startBuild(it startItem) {
	h.logs.Append(it.b.ID, fmt.Sprintf("Started by %s (%s) on %s", orDash(it.b.By), it.b.Trigger, it.sv.Name))
	if c := it.b.Chain; c != nil {
		h.logs.Append(it.b.ID, fmt.Sprintf("==> deploy chain: started because %s #%d deployed successfully", c.Name, c.Build))
	}
	if it.b.Branch != "" {
		h.logs.Append(it.b.ID, fmt.Sprintf("==> one-off deploy of branch %s: the project's saved branch stays %s", it.b.Branch, savedBranch(&it.p)))
	}
	if it.b.Tag != "" {
		h.logs.Append(it.b.ID, "==> deploy of tag "+it.b.Tag)
	}
	job, err := h.jobFor(it.b, it.p)
	if err == nil {
		err = h.jobLogins(&job, it)
	}
	if err == nil && it.b.Preview > 0 {
		err = h.previewJob(&job, it.b, it.p, it.sv)
	}
	if err != nil {
		h.logs.Append(it.b.ID, "==> "+err.Error())
		h.finish(it.b.ID, "", err.Error(), nil)
		return
	}
	if it.sv.Local {
		ctx, cancel := context.WithCancel(context.Background())
		h.mu.Lock()
		h.running[it.b.ID] = cancel
		h.mu.Unlock()
		go func() {
			res := h.local.Run(ctx, job, func(l string) { h.logs.Append(it.b.ID, l) })
			h.mu.Lock()
			delete(h.running, it.b.ID)
			h.mu.Unlock()
			cancel()
			h.saveConfig(it.b.ID, res.Config)
			h.saveRepoFile(it.b.ID, res.Commit, res.Repo)
			h.finish(it.b.ID, res.Commit, res.Err, res.Changes)
		}()
		return
	}
	h.mu.Lock()
	ag := h.agents[it.sv.ID]
	h.mu.Unlock()
	if ag == nil || !ag.send("job", job) {
		h.logs.Append(it.b.ID, "==> agent not reachable")
		h.finish(it.b.ID, "", "agent not reachable", nil)
	}
}

func orDash(s string) string {
	if s == "" {
		return "system"
	}
	return s
}

func (h *Hub) cancelBuild(id string) error {
	var status, server string
	h.db.View(func(s *store.State) {
		for _, b := range s.Builds {
			if b.ID == id {
				status, server = b.Status, b.ServerID
			}
		}
	})
	switch status {
	case "queued", "awaiting":
		h.db.Update(func(s *store.State) {
			for _, b := range s.Builds {
				if b.ID == id && b.Status == status {
					b.Status, b.Finished = "cancelled", time.Now()
					if b.Approval != nil && b.Approval.State == "pending" {
						b.Approval.State = "cancelled"
					}
				}
			}
		})
		if status == "awaiting" {
			h.logs.Append(id, "==> cancelled while waiting for approval")
		} else {
			h.logs.Append(id, "==> cancelled while queued")
		}
		h.logs.Close(id)
		return nil
	case "running":
		h.mu.Lock()
		h.cancelReq[id] = true
		c := h.running[id]
		ag := h.agents[server]
		h.mu.Unlock()
		if c != nil {
			c()
		} else if ag != nil {
			ag.send("cancel", id)
		} else {
			return errors.New("cannot reach the build runner")
		}
		return nil
	}
	return errors.New("build is not active")
}

// finish records the outcome, fires follow-ups and notifications.
func (h *Hub) finish(id, commit, errStr string, rc *runner.Changes) {
	h.mu.Lock()
	cancelled := h.cancelReq[id]
	delete(h.cancelReq, id)
	mark, timedOut := h.timedOut[id]
	delete(h.timedOut, id)
	h.mu.Unlock()
	// a build that still finished cleanly after its stop keeps its result
	timedOut = timedOut && !cancelled && errStr != ""
	if timedOut {
		errStr = timeoutReason(mark.limit)
	}

	// the build that deployed the previous commit may be older than what
	// stays in memory: look in the history first, outside the lock
	since := 0
	if rc != nil && rc.Since != "" {
		if cur, ok := h.db.Build(id); ok && cur.Preview == 0 {
			since = h.db.LastDeployNumber(cur.ProjectID, cur.Number, cut(rc.Since, 64))
		}
	}
	var b store.Build
	var p store.Project
	var prev string
	var changed bool
	h.db.Update(func(s *store.State) {
		var bp *store.Build
		for _, x := range s.Builds {
			if x.ID == id {
				bp = x
			}
		}
		if bp == nil || bp.Status == "success" || bp.Status == "failed" || bp.Status == "cancelled" {
			return
		}
		bp.Finished = time.Now()
		switch {
		case cancelled:
			bp.Status = "cancelled"
		case errStr != "":
			bp.Status, bp.Reason = "failed", errStr
		default:
			bp.Status = "success"
		}
		bp.TimedOut = timedOut
		for i := range bp.Stages { // close stages a lost runner never reported
			if bp.Stages[i].End.IsZero() {
				bp.Stages[i].End = bp.Finished
				if bp.Status == "success" {
					bp.Stages[i].Status = "success"
				} else {
					bp.Stages[i].Status = bp.Status
				}
			}
		}
		if commit != "" {
			bp.Commit = commit
		}
		if rc != nil && (bp.Action == "deploy" || bp.Action == "rollback") {
			bp.Changes = storeChanges(rc, s.Builds, bp)
			if bp.Changes.Since != "" && since > bp.Changes.SinceBuild {
				bp.Changes.SinceBuild = since
			}
		}
		pp := h.projectByID(s, bp.ProjectID)
		if pp == nil {
			return
		}
		if bp.Status == "success" && commit != "" && bp.Preview == 0 {
			switch {
			case bp.Action == "poll":
				// while another branch runs, polling still watches the saved one
				base := pp.LastCommit
				if pp.LiveBranch != "" {
					base = pp.SavedCommit
				}
				changed = base != commit
			case bp.Action == "deploy" || bp.Action == "rollback":
				if bp.Branch != "" {
					if pp.LiveBranch == "" {
						pp.SavedCommit = pp.LastCommit
					}
					pp.LiveBranch, pp.LiveBuild = bp.Branch, bp.Number
				} else {
					pp.LiveBranch, pp.LiveBuild, pp.SavedCommit = "", 0, ""
				}
				pp.LastCommit = commit
			default:
				pp.LastCommit = commit
			}
		}
		for i := len(s.Builds) - 1; i >= 0; i-- {
			x := s.Builds[i]
			if x != bp && x.ProjectID == bp.ProjectID && x.Preview == bp.Preview && x.Action != "poll" && (x.Status == "success" || x.Status == "failed") && x.Finished.Before(bp.Finished) {
				prev = x.Status
				break
			}
		}
		b, p = *bp, *pp
	})
	if b.ID == "" {
		h.logs.Close(id) // already finished elsewhere: do not leak a reopened log file
		return
	}
	switch {
	case cancelled:
		h.logs.Append(id, "==> cancelled")
	case errStr != "":
		h.logs.Append(id, "==> FAILED: "+errStr)
	case b.Action != "poll":
		h.logs.Append(id, "==> SUCCESS")
		h.runChains(b, p)
	}
	h.logs.Close(id)
	if b.Status == "failed" {
		h.addFailure(&b)
	}
	if b.Status == "failed" && b.Preview == 0 && b.Action != "poll" {
		h.autoRollback(&b, p, mark.forced)
	}

	if b.Action == "poll" {
		if b.Status == "success" {
			h.dropBuild(id)
			if t, fromFile := effTriggers(&p); changed && !t.OnBranch() {
				why := "the branch has new commits, but the project deploys on " + t.Describe(savedBranch(&p))
				if fromFile {
					why += " (rules from dockup.yml)"
				}
				h.recordSkip(p.ID, push{Ref: "refs/heads/" + savedBranch(&p), Commit: b.Commit}, "poll", why)
			} else if changed {
				// polls always run with the declared defaults, and b.Params only
				// holds "****" for secret ones: let the deploy use the defaults too
				h.enqueue(p.ID, "deploy", "scm", "", nil, "")
			}
		} else {
			h.pruneFailedPolls(p.ID, id)
		}
		h.pump()
		return
	}
	if b.Preview > 0 {
		h.previewFinished(p, b, prev)
		h.pump()
		return
	}
	h.retain(p)
	h.notify(p, b, prev)
	h.pump()
}

// storeChanges copies what the runner found, capped, and names the build
// that deployed the previous commit.
func storeChanges(rc *runner.Changes, builds []*store.Build, b *store.Build) *store.Changes {
	c := &store.Changes{Subject: cut(rc.Subject, 120), Author: cut(rc.Author, 60), Since: cut(rc.Since, 64), Kind: rc.Kind, Count: max(rc.Count, 0), Back: max(rc.Back, 0)}
	switch c.Kind {
	case "first", "same", "ahead", "back", "diverged", "unknown":
	default:
		c.Kind = "unknown"
	}
	for i, x := range rc.Commits {
		if i == 15 {
			break
		}
		c.Commits = append(c.Commits, store.ChangeCommit{SHA: cut(x.SHA, 64), Author: cut(x.Author, 60), Subject: cut(x.Subject, 120)})
	}
	if c.Since != "" {
		for _, x := range builds {
			if x != b && x.ProjectID == b.ProjectID && x.Preview == b.Preview && x.Status == "success" && x.Number < b.Number && x.Number > c.SinceBuild &&
				(x.Action == "deploy" || x.Action == "rollback") && x.Commit != "" && strings.HasPrefix(x.Commit, c.Since) {
				c.SinceBuild = x.Number
			}
		}
	}
	return c
}

func (h *Hub) dropBuild(id string) {
	h.db.DeleteBuilds([]string{id})
	os.Remove(h.db.LogPath(id))
}

// pruneFailedPolls keeps only the newest failed SCM poll of a project, so a
// broken repository polled every minute cannot flood the state or the history.
func (h *Hub) pruneFailedPolls(pid, keep string) {
	for _, id := range h.db.PruneFailedPolls(pid, keep) {
		os.Remove(h.db.LogPath(id))
	}
}

// retain keeps the project's newest Keep finished builds in the history and
// removes older ones with their logs.
func (h *Hub) retain(p store.Project) {
	keep := p.Keep
	if keep <= 0 {
		keep = 50
	}
	for _, id := range h.db.Retain(p.ID, keep) {
		os.Remove(h.db.LogPath(id))
	}
}

func (h *Hub) notify(p store.Project, b store.Build, prev string) {
	h.sendAlerts(p, b, prev)
	if len(p.NotifyURLs) == 0 || b.Status == "cancelled" {
		return
	}
	switch p.NotifyOn {
	case "failure":
		if b.Status != "failed" {
			return
		}
	case "change":
		if prev == b.Status {
			return
		}
	}
	ev := buildEvents(b, prev)
	m := h.buildMsg(p, b, ev)
	link := m.Link
	// the original fields stay as they were; newer ones are only added
	msg := m.text()
	payload := map[string]any{"text": msg, "content": cut(msg, 1990), "project": p.Name, "build": b.Number,
		"status": b.Status, "action": b.Action, "commit": b.Commit, "url": link, "reason": b.Reason,
		"event": m.Event, "title": m.title(), "summary": m.Summary, "trigger": b.Trigger, "by": b.By,
		"started": b.Started, "finished": b.Finished}
	if !b.Started.IsZero() && !b.Finished.IsZero() {
		payload["durationSeconds"] = int(b.Finished.Sub(b.Started).Seconds())
	}
	for _, f := range m.Fields {
		switch f.Label {
		case "Server":
			payload["server"] = f.Value
		case "Branch":
			payload["branch"] = f.Value
		}
	}
	if b.Failure != nil {
		payload["failure"] = b.Failure
	}
	if b.TimedOut {
		payload["timedOut"] = true
	}
	if b.AutoRollback != nil {
		payload["autoRollback"] = b.AutoRollback
	}
	if b.RollbackOf > 0 {
		payload["rollbackOf"] = b.RollbackOf
	}
	if b.Changes != nil {
		payload["changes"] = b.Changes
		payload["subject"], payload["author"] = b.Changes.Subject, b.Changes.Author
	}
	body, _ := json.Marshal(payload)
	for _, u := range p.NotifyURLs {
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			continue
		}
		go func(u string) {
			c := &http.Client{Timeout: 10 * time.Second}
			resp, err := c.Post(u, "application/json", bytes.NewReader(body))
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
		}(u)
	}
}

// ---------------- scheduler ----------------

func (h *Hub) cronLoop(ctx context.Context) {
	cache := map[string]*cron.Schedule{}
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			key := now.Format("200601021504")
			if key == h.cronSeen {
				continue
			}
			h.cronSeen = key
			if on, _ := h.paused(); on {
				continue
			}
			var due []store.Project
			h.db.View(func(s *store.State) {
				for _, p := range s.Projects {
					if p.Cron == "" || p.Disabled {
						continue
					}
					sc := cache[p.Cron]
					if sc == nil {
						var err error
						if sc, err = cron.Parse(p.Cron); err != nil {
							continue
						}
						cache[p.Cron] = sc
					}
					if sc.Match(now) {
						due = append(due, *p)
					}
				}
			})
			for _, p := range due {
				if p.PollSCM && p.Source.Kind == "git" {
					h.enqueue(p.ID, "poll", "scm", "", nil, "")
				} else {
					h.enqueue(p.ID, "deploy", "schedule", "", nil, "")
				}
			}
		}
	}
}

// savedBranch is the branch a git project deploys unless told otherwise.
func savedBranch(p *store.Project) string {
	if p.Source.Branch == "" {
		return "main"
	}
	return p.Source.Branch
}

func jobFiles(fs []store.File) []runner.File {
	var out []runner.File
	for _, f := range fs {
		out = append(out, runner.File{Src: f.Src, Dest: f.Dest})
	}
	return out
}
