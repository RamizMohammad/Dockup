package hub

// Adopting running stacks: an admin lists the Compose projects already
// running on a server and turns one into a Dockup project (path mode, with
// the same compose files and compose project name) without redeploying or
// restarting it. Agents report their stacks on request; agents too old to
// know the request never answer, and the panel says to update them.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

type stackResult struct {
	Stacks []runner.RunningStack `json:"stacks"`
	Err    string                `json:"err,omitempty"`
}

type stackWait struct {
	serverID string
	done     chan stackResult
}

// stackWaitFor is how long the hub waits for an agent's list of stacks.
var stackWaitFor = 20 * time.Second

// serverStacks lists the stacks running on a server.
func (h *Hub) serverStacks(ctx context.Context, sv store.Server) ([]runner.RunningStack, error) {
	if sv.Local {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		return h.local.ListStacks(ctx)
	}
	h.mu.Lock()
	ac := h.agents[sv.ID]
	h.mu.Unlock()
	if ac == nil {
		return nil, fmt.Errorf("%s is offline: start its agent to list the stacks running there", sv.Name)
	}
	id := store.NewID()
	sw := &stackWait{serverID: sv.ID, done: make(chan stackResult, 1)}
	h.mu.Lock()
	h.stackReqs[id] = sw
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.stackReqs, id)
		h.mu.Unlock()
	}()
	if !ac.send("stacks", map[string]string{"id": id}) {
		return nil, errors.New("the agent did not take the request")
	}
	t := time.NewTimer(stackWaitFor)
	defer t.Stop()
	select {
	case res := <-sw.done:
		if res.Err != "" {
			return nil, errors.New(res.Err)
		}
		return res.Stacks, nil
	case <-t.C:
		msg := "The agent on " + sv.Name + " did not answer."
		if sv.Version != "" && !sameVersion(sv.Version, h.cfg.Version) {
			msg += " It runs Dockup " + sv.Version + ": agents before this version cannot list running stacks. Update it from its server card, then try again."
		}
		return nil, errors.New(msg)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// POST /api/agent/stacks/{id}: an agent's answer to a stacks request.
func (h *Hub) agentStacks(w http.ResponseWriter, r *http.Request) {
	sv := h.agentAuth(r)
	if sv == nil {
		fail(w, 401, "bad agent token")
		return
	}
	id := r.PathValue("id")
	h.mu.Lock()
	sw := h.stackReqs[id]
	h.mu.Unlock()
	if sw == nil || sw.serverID != sv.ID {
		fail(w, 404, "no such request")
		return
	}
	var res stackResult
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&res); err != nil {
		res = stackResult{Err: "the agent sent an unreadable list"}
	}
	select {
	case sw.done <- res:
	default:
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// stackView is a running stack as the panel shows it.
type stackView struct {
	runner.RunningStack
	ProjectID   string `json:"projectId,omitempty"`   // the Dockup project that runs it, if any
	ProjectName string `json:"projectName,omitempty"` // (for a preview: the project it previews)
	Preview     bool   `json:"preview,omitempty"`
}

// managedStacks maps the compose names Dockup runs on a server (projects and
// their pull request previews) to their project.
func managedStacks(s *store.State, serverID string) (map[string]*store.Project, map[string]bool) {
	own, previews := map[string]*store.Project{}, map[string]bool{}
	for _, p := range s.Projects {
		if p.ServerID == serverID {
			own[p.StackName(runner.ComposeName)] = p
		}
	}
	for _, pv := range s.Previews {
		for _, p := range s.Projects {
			if p.ID == pv.ProjectID && p.ServerID == serverID {
				n := previewStack(p, pv.PR)
				own[n], previews[n] = p, true
			}
		}
	}
	return own, previews
}

// GET /api/servers/{id}/stacks: the Compose stacks on a server, each marked
// with the project that runs it, if Dockup runs it.
func (h *Hub) listStacks(w http.ResponseWriter, r *http.Request, u *store.User) {
	sv, ok := h.serverCopy(r.PathValue("id"))
	if !ok {
		fail(w, 404, "unknown server")
		return
	}
	list, err := h.serverStacks(r.Context(), sv)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	out := make([]stackView, 0, len(list))
	h.db.View(func(s *store.State) {
		own, previews := managedStacks(s, sv.ID)
		for _, st := range list {
			v := stackView{RunningStack: st}
			if p := own[st.Name]; p != nil {
				v.ProjectID, v.ProjectName, v.Preview = p.ID, p.Name, previews[st.Name]
			}
			out = append(out, v)
		}
	})
	writeJSON(w, 200, map[string]any{"server": sv.Name, "stacks": out})
}

func (h *Hub) serverCopy(id string) (store.Server, bool) {
	var sv store.Server
	h.db.View(func(s *store.State) {
		if x := h.serverByID(s, id); x != nil {
			sv = *x
		}
	})
	return sv, sv.ID != ""
}

var reStackName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// adoptSource is the path source that deploys a stack with the compose files
// and project folder it was started with.
func adoptSource(st runner.RunningStack) store.Source {
	first := filepath.Clean(st.ConfigFiles[0])
	src := store.Source{Kind: "path", Path: first}
	for _, f := range st.ConfigFiles[1:] {
		src.MoreCompose = append(src.MoreCompose, filepath.Clean(f))
	}
	if wd := filepath.Clean(st.WorkingDir); wd != filepath.Dir(first) {
		src.ProjectDir = wd
	}
	return src
}

// adoptEnvFile is the env file to keep using, when compose recorded one that
// it would not pick up by itself (the project folder's .env).
func adoptEnvFile(st runner.RunningStack) string {
	for _, f := range st.EnvFiles {
		f = filepath.Clean(f)
		if filepath.IsAbs(f) && f != filepath.Join(filepath.Clean(st.WorkingDir), ".env") {
			return f
		}
	}
	return ""
}

// POST /api/servers/{id}/stacks/adopt {stack, name, folder}: makes a project
// from a running stack. Nothing is deployed, restarted or changed on the
// server: the next deploy of the project runs the same compose project.
func (h *Hub) adoptStack(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in struct {
		Stack  string `json:"stack"`
		Name   string `json:"name"`
		Folder string `json:"folder"`
	}
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad request")
		return
	}
	in.Name, in.Folder = strings.TrimSpace(in.Name), strings.TrimSpace(in.Folder)
	if in.Name == "" {
		in.Name = in.Stack
	}
	if len(in.Name) > 80 {
		fail(w, 400, "name required (max 80 chars)")
		return
	}
	if !reStackName.MatchString(in.Stack) {
		fail(w, 400, "unknown stack")
		return
	}
	sv, ok := h.serverCopy(r.PathValue("id"))
	if !ok {
		fail(w, 404, "unknown server")
		return
	}
	// list again: adopt what runs there now, never what the browser says
	list, err := h.serverStacks(r.Context(), sv)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	var st *runner.RunningStack
	for i := range list {
		if list[i].Name == in.Stack {
			st = &list[i]
		}
	}
	switch {
	case st == nil:
		fail(w, 404, "no stack named "+in.Stack+" on "+sv.Name+" any more")
		return
	case st.Missing != "":
		fail(w, 400, st.Missing)
		return
	}
	var saved store.Project
	h.db.Update(func(s *store.State) {
		own, _ := managedStacks(s, sv.ID)
		if p := own[st.Name]; p != nil {
			err = fmt.Errorf("Dockup already runs this stack as project %s", p.Name)
			return
		}
		for _, o := range s.Projects {
			if strings.EqualFold(o.Name, in.Name) {
				err = errors.New("a project with that name exists: choose another name")
				return
			}
		}
		p := &store.Project{ID: store.NewID(), Created: time.Now(), Adopted: time.Now(), Webhook: store.NewSecret(16),
			Name: in.Name, Folder: in.Folder, ServerID: sv.ID, Stack: st.Name, Source: adoptSource(*st), EnvFile: adoptEnvFile(*st),
			Desc: "Adopted from the running stack " + st.Name + " on " + sv.Name + "."}
		s.Projects = append(s.Projects, p)
		saved = *p
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "project.adopt", fmt.Sprintf("%s (stack %s on %s)", saved.Name, st.Name, sv.Name))
	writeJSON(w, 200, h.view(&saved, u, r))
}
