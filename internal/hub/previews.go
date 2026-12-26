package hub

// Pull request previews.
//
// A project that turns previews on gets one short-lived stack per open pull
// request against its branch, on the project's own server. The GitHub App's
// pull_request deliveries drive it: opened, reopened and new pushes deploy
// the preview, closed (merged or not) removes it. Each preview runs under
// its own compose project name and checkout, publishes only the chosen
// service on a port from the project's range, and gets a link built from
// the project's URL template.
//
// Preview builds are ordinary builds with Build.Preview set to the pull
// request number, so the console, stages and cancel all work as usual.
// They never change the project's deployed commit, its build history
// counts, its sections or what a rollback may go back to.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

const (
	previewMaxCap     = 10 // previews at once per project, at most
	previewKeepBuilds = 5  // finished builds kept per pull request
)

// stackKey names the stack a build works on, so one build runs per stack:
// the project's own, or one of its previews.
func stackKey(b *store.Build) string {
	if b.Preview > 0 {
		return b.ProjectID + "#pr-" + strconv.Itoa(b.Preview)
	}
	return b.ProjectID
}

func previewMax(c *store.Previews) int {
	if c == nil || c.Max <= 0 {
		return 3
	}
	return min(c.Max, previewMaxCap)
}

// previewStack is the compose project name of a pull request's preview.
func previewStack(p *store.Project, pr int) string {
	return p.StackName(runner.ComposeName) + "-pr-" + strconv.Itoa(pr)
}

func previewByPR(s *store.State, pid string, pr int) *store.Preview {
	for _, x := range s.Previews {
		if x.ProjectID == pid && x.PR == pr {
			return x
		}
	}
	return nil
}

// freeSlot is the lowest port slot of the project that no preview holds,
// or -1 when every slot is taken.
func freeSlot(s *store.State, p *store.Project) int {
	used := map[int]bool{}
	for _, x := range s.Previews {
		if x.ProjectID == p.ID && x.Slot >= 0 {
			used[x.Slot] = true
		}
	}
	for i := 0; i < previewMax(p.Previews); i++ {
		if !used[i] {
			return i
		}
	}
	return -1
}

// previewHost is the address a preview link uses for {host}.
func (h *Hub) previewHost(sv *store.Server) string {
	if sv == nil {
		return "localhost"
	}
	if sv.Local && h.cfg.PublicURL != "" {
		if u, err := url.Parse(h.cfg.PublicURL); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	if sv.Hostname != "" {
		return sv.Hostname
	}
	return "localhost"
}

// previewURL is the link to a preview, from the project's template.
func (h *Hub) previewURL(p *store.Project, pv *store.Preview, sv *store.Server) string {
	c := p.Previews
	if c == nil || pv.Slot < 0 {
		return ""
	}
	t := c.URL
	if t == "" {
		t = "http://{host}:{port}"
	}
	return strings.NewReplacer("{pr}", strconv.Itoa(pv.PR), "{port}", strconv.Itoa(c.PortFrom+pv.Slot),
		"{host}", h.previewHost(sv), "{branch}", runner.ComposeName(pv.Branch), "{project}", p.StackName(runner.ComposeName)).Replace(t)
}

// ---------------- opening, deploying, removing ----------------

// prInfo is what a pull request delivery says about the pull request.
type prInfo struct {
	PR                         int
	Title, Branch, Author, SHA string
	Link                       string
	Fork                       bool
}

// previewDeploy records the pull request and queues its preview, or leaves
// it waiting when every slot of the project is taken. info may be nil to
// redeploy what is recorded.
func (h *Hub) previewDeploy(pid string, pr int, info *prInfo, trigger, by string) (*store.Preview, error) {
	var err error
	start := false
	var out store.Preview
	h.db.Update(func(s *store.State) {
		p := h.projectByID(s, pid)
		if p == nil {
			err = errors.New("project not found")
			return
		}
		if p.Previews == nil || !p.Previews.Enabled {
			err = errors.New("pull request previews are off for this project")
			return
		}
		pv := previewByPR(s, pid, pr)
		if pv == nil {
			if info == nil {
				err = errors.New("no preview for that pull request")
				return
			}
			pv = &store.Preview{ID: store.NewID(), ProjectID: pid, PR: pr, Slot: -1, Created: time.Now()}
			s.Previews = append(s.Previews, pv)
		}
		if pv.Status == "removing" {
			err = errors.New("the preview is being removed: deploy it again once that finishes")
			return
		}
		if info != nil {
			pv.Title, pv.Branch, pv.Author, pv.Link, pv.Fork = cut(info.Title, 200), cut(info.Branch, 200), cut(info.Author, 60), info.Link, info.Fork
			if info.SHA != "" {
				pv.Head = info.SHA
			}
			pv.Pushed = time.Now()
		}
		if pv.Slot < 0 {
			pv.Slot = freeSlot(s, p)
		}
		if pv.Slot < 0 {
			pv.Status = "waiting"
		} else {
			start = true
		}
		out = *pv
	})
	if err != nil || !start {
		return &out, err
	}
	b, err := h.enqueueFor(pid, pr, "deploy", trigger, by, nil, "", "")
	h.db.Update(func(s *store.State) {
		if pv := previewByPR(s, pid, pr); pv != nil {
			if err != nil {
				pv.Status = "failed"
			} else {
				pv.Status, pv.Build = "deploying", b.ID
			}
			out = *pv
		}
	})
	return &out, err
}

// previewRemove takes a preview down: queued deploys of it are cancelled
// and its stack, volumes, images and checkout are removed.
func (h *Hub) previewRemove(pid string, pr int, trigger, by string) error {
	var cancel []string
	found, deployed, already := false, false, false
	h.db.Update(func(s *store.State) {
		pv := previewByPR(s, pid, pr)
		if pv == nil {
			return
		}
		found = true
		if already = pv.Status == "removing"; already {
			return
		}
		for _, b := range s.Builds {
			if b.ProjectID == pid && b.Preview == pr && b.Status == "queued" && b.Action == "deploy" {
				cancel = append(cancel, b.ID)
			}
		}
		// it never ran when it never held a slot, or its only deploy is
		// still queued
		deployed = pv.Slot >= 0 && (pv.Commit != "" || pv.Status != "deploying" || len(cancel) == 0)
		if !deployed {
			dropPreview(s, pv)
			return
		}
		pv.Status = "removing"
	})
	if !found {
		return errors.New("no preview for that pull request")
	}
	if already {
		return nil
	}
	for _, id := range cancel {
		h.cancelBuild(id)
	}
	if !deployed {
		h.startWaiting(pid)
		return nil
	}
	b, err := h.enqueueFor(pid, pr, "down", trigger, by, nil, "", "")
	h.db.Update(func(s *store.State) {
		if pv := previewByPR(s, pid, pr); pv != nil {
			if err != nil {
				pv.Status = "failed"
			} else {
				pv.Build = b.ID
			}
		}
	})
	return err
}

func dropPreview(s *store.State, pv *store.Preview) {
	out := s.Previews[:0]
	for _, x := range s.Previews {
		if x != pv {
			out = append(out, x)
		}
	}
	s.Previews = out
}

// startWaiting gives free slots to previews that wait for one, oldest first.
func (h *Hub) startWaiting(pid string) {
	var prs []int
	h.db.Update(func(s *store.State) {
		p := h.projectByID(s, pid)
		if p == nil || p.Previews == nil || !p.Previews.Enabled {
			return
		}
		var wait []*store.Preview
		for _, x := range s.Previews {
			if x.ProjectID == pid && x.Slot < 0 && x.Status == "waiting" {
				wait = append(wait, x)
			}
		}
		sort.Slice(wait, func(i, j int) bool { return wait[i].Created.Before(wait[j].Created) })
		for _, x := range wait {
			if x.Slot = freeSlot(s, p); x.Slot < 0 {
				return
			}
			prs = append(prs, x.PR)
		}
	})
	for _, pr := range prs {
		h.previewDeploy(pid, pr, nil, "github", "")
	}
}

// previewJob turns a preview build's job into one for the preview stack.
func (h *Hub) previewJob(j *runner.Job, b store.Build, p store.Project, sv store.Server) error {
	var pv store.Preview
	found := false
	h.db.View(func(s *store.State) {
		if x := previewByPR(s, p.ID, b.Preview); x != nil {
			pv, found = *x, true
		}
	})
	if !found {
		return fmt.Errorf("the preview of pull request #%d was removed", b.Preview)
	}
	if p.Source.Kind != "git" {
		return errors.New("previews need a git source")
	}
	if !sv.Local {
		if older, ok := olderVersion(sv.Version, h.cfg.Version); ok && older {
			return fmt.Errorf("the agent on %s runs %s: update it to %s to deploy previews", sv.Name, sv.Version, h.cfg.Version)
		}
	}
	j.Preview = &runner.Preview{PR: b.Preview}
	j.ComposeProject = previewStack(&p, b.Preview)
	j.Scale, j.PreCmd, j.PostCmd, j.HealthURL, j.CheckoutDir = nil, "", "", "", ""
	if b.Action == "down" {
		return nil
	}
	if b.Action != "deploy" {
		return errors.New("a preview can only be deployed or removed")
	}
	c := p.Previews
	if c == nil || !c.Enabled {
		return errors.New("pull request previews are off for this project")
	}
	if pv.Slot < 0 {
		return errors.New("the preview has no port yet: every preview slot of the project is taken")
	}
	j.Preview.Ref = fmt.Sprintf("refs/pull/%d/head", b.Preview)
	j.Preview.Service, j.Preview.Port, j.Preview.HostPort = c.Service, c.Port, c.PortFrom+pv.Slot
	j.Commit, j.PrevCommit = "", pv.Commit
	if c.EnvEnc != "" {
		v, err := h.db.Open(c.EnvEnc)
		if err != nil {
			return errors.New("cannot decrypt the preview env (secret key changed?)")
		}
		// later lines win, so the preview's values replace the project's
		j.EnvInline = strings.TrimSpace(j.EnvInline + "\n" + v)
	}
	if j.Params == nil {
		j.Params = map[string]string{}
	}
	j.Params["PREVIEW_PR"] = strconv.Itoa(b.Preview)
	j.Params["PREVIEW_PORT"] = strconv.Itoa(j.Preview.HostPort)
	j.Params["PREVIEW_BRANCH"] = pv.Branch
	j.Params["PREVIEW_URL"] = h.previewURL(&p, &pv, &sv)
	return nil
}

// previewFinished records how a preview build ended, keeps its history
// short, sends alerts when the project asked for them, and hands a freed
// slot to a waiting pull request.
func (h *Hub) previewFinished(p store.Project, b store.Build, prev string) {
	freed := false
	h.db.Update(func(s *store.State) {
		pv := previewByPR(s, p.ID, b.Preview)
		if pv == nil {
			return
		}
		switch b.Action {
		case "deploy":
			if b.Status == "success" && b.Commit != "" {
				pv.Commit = b.Commit
			}
			if pv.Build != b.ID || pv.Status == "removing" {
				return
			}
			switch b.Status {
			case "success":
				pv.Status = "ready"
			case "failed":
				pv.Status = "failed"
			default: // cancelled: what ran before still runs
				if pv.Commit != "" {
					pv.Status = "ready"
				} else {
					pv.Status = "failed"
				}
			}
		case "down":
			if b.Status == "success" {
				dropPreview(s, pv)
				freed = true
			} else if pv.Build == b.ID {
				pv.Status = "failed"
			}
		}
	})
	h.retainPreviews(p.ID)
	if p.Previews != nil && p.Previews.Alerts {
		h.notify(p, b, prev)
	}
	if freed {
		h.startWaiting(p.ID)
	}
}

// retainPreviews keeps the newest finished builds of each pull request,
// and of a preview that is gone only its last deploy and its removal.
func (h *Hub) retainPreviews(pid string) {
	live := map[int]bool{}
	h.db.View(func(s *store.State) {
		for _, x := range s.Previews {
			if x.ProjectID == pid {
				live[x.PR] = true
			}
		}
	})
	for _, id := range h.db.RetainPreviews(pid, live, previewKeepBuilds, 2) {
		os.Remove(h.db.LogPath(id))
	}
}

// previewLoop removes previews that went without a push for longer than the
// project allows, and settles previews whose build ended without word (a
// hub restart, an agent that went away).
func (h *Hub) previewLoop(ctx context.Context) {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.previewSweep(time.Now())
		}
	}
}

func (h *Hub) previewSweep(now time.Time) {
	type key struct {
		pid string
		pr  int
	}
	// builds that left memory are looked up in the history, outside the lock
	var ask []string
	h.db.View(func(s *store.State) {
		live := map[string]bool{}
		for _, b := range s.Builds {
			live[b.ID] = true
		}
		for _, x := range s.Previews {
			if (x.Status == "deploying" || x.Status == "removing") && x.Build != "" && !live[x.Build] {
				ask = append(ask, x.Build)
			}
		}
	})
	status := map[string]string{}
	for _, id := range ask {
		if b, ok := h.db.Build(id); ok {
			status[id] = b.Status
		}
	}
	paused, _ := h.paused()
	var idle []key
	h.db.Update(func(s *store.State) {
		for _, b := range s.Builds {
			if b.Preview > 0 {
				status[b.ID] = b.Status
			}
		}
		for _, x := range s.Previews {
			if x.Status == "deploying" || x.Status == "removing" {
				switch st := status[x.Build]; st {
				case "queued", "running":
				case "success":
					if x.Status == "deploying" {
						x.Status = "ready"
					}
				default: // failed, cancelled, or the build is gone
					x.Status = "failed"
				}
			}
			p := h.projectByID(s, x.ProjectID)
			if p == nil || p.Previews == nil || p.Previews.IdleDays <= 0 || x.Status == "removing" || x.Pushed.IsZero() {
				continue
			}
			if !paused && now.Sub(x.Pushed) > time.Duration(p.Previews.IdleDays)*24*time.Hour {
				idle = append(idle, key{x.ProjectID, x.PR})
			}
		}
	})
	for _, k := range idle {
		if err := h.previewRemove(k.pid, k.pr, "schedule", ""); err == nil {
			h.audit(nil, "system", "preview.remove", fmt.Sprintf("%s #%d (no push for a while)", k.pid, k.pr))
		}
	}
}

// ---------------- GitHub ----------------

// githubPRHook handles a pull_request delivery (already verified).
func (h *Hub) githubPRHook(w http.ResponseWriter, body []byte) {
	var ev struct {
		Action string `json:"action"`
		Number int    `json:"number"`
		PR     struct {
			Title   string `json:"title"`
			HTMLURL string `json:"html_url"`
			User    struct {
				Login string `json:"login"`
			} `json:"user"`
			Head struct {
				Ref  string `json:"ref"`
				SHA  string `json:"sha"`
				Repo *struct {
					FullName string `json:"full_name"`
				} `json:"repo"`
			} `json:"head"`
			Base struct {
				Ref  string `json:"ref"`
				Repo struct {
					FullName string `json:"full_name"`
				} `json:"repo"`
			} `json:"base"`
		} `json:"pull_request"`
		Repo struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
		Installation struct {
			ID int64 `json:"id"`
		} `json:"installation"`
	}
	if json.Unmarshal(body, &ev) != nil || ev.Installation.ID == 0 || ev.Number <= 0 {
		fail(w, 400, "bad payload")
		return
	}
	deploy := false
	switch ev.Action {
	case "opened", "reopened", "synchronize", "ready_for_review":
		deploy = true
	case "closed":
	case "edited":
	default:
		writeJSON(w, 200, map[string]string{"ignored": ev.Action})
		return
	}
	fork := ev.PR.Head.Repo == nil || !strings.EqualFold(ev.PR.Head.Repo.FullName, ev.PR.Base.Repo.FullName)
	info := &prInfo{PR: ev.Number, Title: ev.PR.Title, Branch: ev.PR.Head.Ref, Author: ev.PR.User.Login, SHA: ev.PR.Head.SHA, Fork: fork}
	if u := ev.PR.HTMLURL; strings.HasPrefix(u, h.ghWeb+"/") {
		info.Link = u
	}
	var ids []string
	skippedFork := false
	h.db.View(func(s *store.State) {
		for _, p := range s.Projects {
			c := p.Previews
			if p.Disabled || p.Source.Kind != "git" || p.Source.Installation != ev.Installation.ID {
				continue
			}
			// a closed pull request is removed even after previews were turned off
			if (c == nil || !c.Enabled) && (deploy || previewByPR(s, p.ID, ev.Number) == nil) {
				continue
			}
			owner, name, ok := h.ghRepo(p.Source.Repo)
			pb := p.Source.Branch
			if pb == "" {
				pb = "main"
			}
			if !ok || !strings.EqualFold(owner+"/"+name, ev.Repo.FullName) || pb != ev.PR.Base.Ref {
				continue
			}
			if fork && deploy && !c.Forks {
				skippedFork = true
				continue
			}
			ids = append(ids, p.ID)
		}
	})
	if len(ids) == 0 {
		why := "no project previews pull requests to that branch"
		if skippedFork {
			why = "pull request from a fork: previews of forks are off"
		}
		writeJSON(w, 200, map[string]string{"skipped": why})
		return
	}
	if on, why := h.paused(); on && deploy {
		fail(w, 503, pausedMsg(why))
		return
	}
	done := 0
	for _, pid := range ids {
		var err error
		switch {
		case ev.Action == "closed":
			err = h.previewRemove(pid, ev.Number, "github", "")
		case ev.Action == "edited":
			h.db.Update(func(s *store.State) {
				if pv := previewByPR(s, pid, ev.Number); pv != nil {
					pv.Title = cut(info.Title, 200)
				} else {
					err = errors.New("no preview")
				}
			})
		default:
			_, err = h.previewDeploy(pid, ev.Number, info, "github", "")
		}
		if err == nil {
			done++
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true, "previews": done})
}

// ghPreviewReady caches whether the GitHub App receives pull request events
// and may read pull requests, as GitHub reports for the app.
var ghPreviewReady struct {
	sync.Mutex
	at      time.Time
	appID   int64
	ok      bool
	missing []string
}

func (h *Hub) githubPreviewReady() (connected, ok bool, missing []string) {
	a := h.ghApp()
	if a == nil {
		return false, false, nil
	}
	c := &ghPreviewReady
	c.Lock()
	defer c.Unlock()
	if c.appID == a.AppID && time.Since(c.at) < 5*time.Minute {
		return true, c.ok, c.missing
	}
	jwt, err := a.jwt()
	if err != nil {
		return true, false, []string{"could not sign in as the GitHub App"}
	}
	var app struct {
		Events      []string          `json:"events"`
		Permissions map[string]string `json:"permissions"`
	}
	if err := h.ghDo("GET", "/app", "Bearer "+jwt, nil, &app); err != nil {
		return true, false, []string{"could not ask GitHub: " + err.Error()}
	}
	missing = nil
	if app.Permissions["pull_requests"] == "" {
		missing = append(missing, "the Pull requests permission (read-only)")
	}
	ev := false
	for _, e := range app.Events {
		ev = ev || e == "pull_request"
	}
	if !ev {
		missing = append(missing, "the Pull request event")
	}
	c.at, c.appID, c.ok, c.missing = time.Now(), a.AppID, len(missing) == 0, missing
	return true, c.ok, missing
}

// ---------------- API ----------------

type previewView struct {
	store.Preview
	URL   string `json:"url,omitempty"`
	Port  int    `json:"port,omitempty"`
	Stack string `json:"stack"`
}

type previewsConfigView struct {
	store.Previews
	EnvEnc string `json:"-"`
	HasEnv bool   `json:"hasEnv"`
}

// GET /api/projects/{id}/previews
func (h *Hub) listPreviews(w http.ResponseWriter, r *http.Request, u *store.User) {
	pid := r.PathValue("id")
	var cfg previewsConfigView
	list := []previewView{}
	eligible, why := true, ""
	found := false
	h.db.View(func(s *store.State) {
		p := h.projectByID(s, pid)
		if p == nil {
			return
		}
		found = true
		if p.Previews != nil {
			cfg.Previews = *p.Previews
			cfg.HasEnv = p.Previews.EnvEnc != ""
		}
		cfg.Previews.EnvEnc = ""
		if cfg.Max == 0 {
			cfg.Max = 3
		}
		switch {
		case p.Source.Kind != "git":
			eligible, why = false, "Previews need a git source."
		case p.Source.Installation == 0:
			eligible, why = false, "Previews need the GitHub App as the project's repository access."
		}
		sv := h.serverByID(s, p.ServerID)
		for _, x := range s.Previews {
			if x.ProjectID != pid {
				continue
			}
			v := previewView{Preview: *x, Stack: previewStack(p, x.PR), URL: h.previewURL(p, x, sv)}
			if x.Slot >= 0 && p.Previews != nil {
				v.Port = p.Previews.PortFrom + x.Slot
			}
			list = append(list, v)
		}
	})
	if !found {
		fail(w, 404, "not found")
		return
	}
	sort.Slice(list, func(i, j int) bool { return list[i].PR > list[j].PR })
	gh := map[string]any{"connected": false, "ready": false}
	if conn, ok, missing := h.githubPreviewReady(); conn {
		gh["connected"], gh["ready"], gh["missing"] = true, ok, missing
		if a := h.ghApp(); a != nil && u.Can(pid, "admin") {
			gh["settingsUrl"] = a.HTMLURL
		}
	}
	writeJSON(w, 200, map[string]any{"config": cfg, "previews": list, "eligible": eligible, "reason": why, "github": gh})
}

var rePreviewURL = regexp.MustCompile(`^https?://[^\s"'<>]+$`)

// PUT /api/projects/{id}/previews
func (h *Hub) savePreviews(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in struct {
		store.Previews
		Env *string `json:"env"`
	}
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad request")
		return
	}
	c := in.Previews
	c.Service, c.URL = strings.TrimSpace(c.Service), strings.TrimSpace(c.URL)
	if c.Max == 0 {
		c.Max = 3
	}
	if c.Enabled {
		switch {
		case !serviceRe.MatchString(c.Service):
			fail(w, 400, "previews: enter the compose service that serves the app")
			return
		case c.Port < 1 || c.Port > 65535:
			fail(w, 400, "previews: the service's container port must be 1-65535")
			return
		case c.Max < 1 || c.Max > previewMaxCap:
			fail(w, 400, fmt.Sprintf("previews: at most 1 to %d previews at once", previewMaxCap))
			return
		case c.PortFrom < 1024 || c.PortFrom+c.Max-1 > 65535:
			fail(w, 400, "previews: the first host port must be 1024-65535, with room for every preview")
			return
		}
	}
	if c.URL != "" && (len(c.URL) > 300 || !rePreviewURL.MatchString(c.URL)) {
		fail(w, 400, "previews: the link must start with http:// or https:// and have no spaces")
		return
	}
	if c.IdleDays < 0 || c.IdleDays > 365 {
		fail(w, 400, "previews: remove after 0 to 365 days without a push")
		return
	}
	pid := r.PathValue("id")
	var err error
	var name string
	h.db.Update(func(s *store.State) {
		p := h.projectByID(s, pid)
		if p == nil {
			err = errors.New("not found")
			return
		}
		if c.Enabled {
			if p.Source.Kind != "git" || p.Source.Installation == 0 {
				err = errors.New("previews need a git source that uses the GitHub App")
				return
			}
			lo, hi := c.PortFrom, c.PortFrom+c.Max-1
			if sc := p.Scale; sc != nil && sc.Enabled && sc.Publish >= lo && sc.Publish <= hi {
				err = fmt.Errorf("previews: port %d is the project's load balancer port", sc.Publish)
				return
			}
			for _, o := range s.Projects {
				oc := o.Previews
				if o == p || o.ServerID != p.ServerID || oc == nil || !oc.Enabled {
					continue
				}
				if olo, ohi := oc.PortFrom, oc.PortFrom+previewMax(oc)-1; lo <= ohi && olo <= hi {
					err = fmt.Errorf("previews: ports %d-%d overlap the preview ports of project %s (%d-%d) on this server", lo, hi, o.Name, olo, ohi)
					return
				}
				if sc := o.Scale; sc != nil && sc.Enabled && sc.Publish >= lo && sc.Publish <= hi {
					err = fmt.Errorf("previews: port %d is the load balancer port of project %s", sc.Publish, o.Name)
					return
				}
			}
			// a preview holding a slot keeps its port: the range may not move under it
			if old := p.Previews; old != nil {
				for _, x := range s.Previews {
					if x.ProjectID == pid && x.Slot >= 0 && old.PortFrom != c.PortFrom {
						err = errors.New("previews: remove the running previews before you change the first host port")
						return
					}
				}
			}
		}
		env := ""
		if p.Previews != nil {
			env = p.Previews.EnvEnc
		}
		if in.Env != nil {
			env = h.db.Seal(strings.TrimSpace(*in.Env))
		}
		c.EnvEnc = env
		cc := c
		p.Previews, name = &cc, p.Name
	})
	if err != nil {
		code := 400
		if err.Error() == "not found" {
			code = 404
		}
		fail(w, code, err.Error())
		return
	}
	h.audit(r, u.Login, "preview.settings", name)
	if c.Enabled {
		h.startWaiting(pid)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// GET /api/projects/{id}/previews/env
func (h *Hub) getPreviewEnv(w http.ResponseWriter, r *http.Request, u *store.User) {
	var enc string
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, r.PathValue("id")); p != nil && p.Previews != nil {
			enc = p.Previews.EnvEnc
		}
	})
	v, err := h.db.Open(enc)
	if err != nil {
		fail(w, 500, "cannot decrypt")
		return
	}
	h.audit(r, u.Login, "preview.env.read", r.PathValue("id"))
	writeJSON(w, 200, map[string]string{"env": v})
}

func prParam(r *http.Request) (int, bool) {
	n, err := strconv.Atoi(r.PathValue("pr"))
	return n, err == nil && n > 0 && n < 1e9
}

// POST /api/projects/{id}/previews/{pr}/deploy
func (h *Hub) redeployPreview(w http.ResponseWriter, r *http.Request, u *store.User) {
	pr, ok := prParam(r)
	if !ok {
		fail(w, 404, "no such pull request")
		return
	}
	pv, err := h.previewDeploy(r.PathValue("id"), pr, nil, "manual", u.Login)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "preview.deploy", fmt.Sprintf("%s #%d", r.PathValue("id"), pr))
	writeJSON(w, 200, pv)
}

// DELETE /api/projects/{id}/previews/{pr}
func (h *Hub) deletePreview(w http.ResponseWriter, r *http.Request, u *store.User) {
	pr, ok := prParam(r)
	if !ok {
		fail(w, 404, "no such pull request")
		return
	}
	if err := h.previewRemove(r.PathValue("id"), pr, "manual", u.Login); err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "preview.remove", fmt.Sprintf("%s #%d", r.PathValue("id"), pr))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// previewAlertFields adds the pull request and the preview link to an alert.
func (h *Hub) previewAlertFields(p store.Project, b store.Build, add func(label, value string, code bool, url string)) {
	var pv store.Preview
	var sv *store.Server
	found := false
	h.db.View(func(s *store.State) {
		if x := previewByPR(s, p.ID, b.Preview); x != nil {
			pv, found = *x, true
		}
		if x := h.serverByID(s, p.ServerID); x != nil {
			c := *x
			sv = &c
		}
	})
	title := "#" + strconv.Itoa(b.Preview)
	if found && pv.Title != "" {
		title += " " + cut(pv.Title, 80)
	}
	add("Pull request", title, false, pv.Link)
	if found {
		add("Branch", pv.Branch, true, "")
		if b.Action == "deploy" && b.Status == "success" {
			if u := h.previewURL(&p, &pv, sv); u != "" {
				add("Preview", u, false, u)
			}
		}
	}
}
