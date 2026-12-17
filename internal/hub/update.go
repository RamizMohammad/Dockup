package hub

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Updating an agent from the hub: the hub sends an "update" event with its own
// version, the agent pulls <its image repo>:<version> and hands over to a
// helper container that recreates the agent on the new image (see package
// selfupdate). Progress comes back on /api/agent/update; the update counts as
// done when the agent reconnects reporting a different version.

type agentUpdate struct {
	State   string    `json:"state"` // requested | pulling | restarting | done | failed
	Message string    `json:"message"`
	From    string    `json:"from"`
	Target  string    `json:"target"`
	Started time.Time `json:"started"`
	Updated time.Time `json:"updated"`
}

func (u *agentUpdate) active() bool {
	return u.State == "requested" || u.State == "pulling" || u.State == "restarting"
}

// updateTimeout is how long an update may go without the agent coming back.
var updateTimeout = 10 * time.Minute

// sameVersion compares versions ignoring case and a leading v ("V4.2" = "v4.2" = "4.2").
func sameVersion(a, b string) bool {
	n := func(s string) string { return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "v") }
	return n(a) == n(b)
}

// tooOldNote is shown for agents that predate updating from the hub.
const tooOldNote = "This agent is too old to update from the hub. Update it once on that server, then this button works for later versions."

const manualUpdate = "docker compose -f docker-compose.agent.yml pull && docker compose -f docker-compose.agent.yml up -d"

// updateView fills the update fields of a server card. Call without h.mu held.
func (h *Hub) updateView(v *serverView) {
	if v.Local {
		return
	}
	v.Outdated = v.Version != "" && !sameVersion(v.Version, h.cfg.Version)
	h.mu.Lock()
	defer h.mu.Unlock()
	if u := h.updates[v.ID]; u != nil {
		switch {
		case u.active() && time.Since(u.Started) > updateTimeout:
			u.State, u.Updated = "failed", time.Now()
			u.Message = "The agent did not come back on the new version within 10 minutes. Check docker ps and docker logs for the agent on that server."
		case !u.active() && time.Since(u.Updated) > 30*time.Minute:
			delete(h.updates, v.ID)
			u = nil
		}
		if u != nil {
			c := *u
			v.Update = &c
		}
	}
	why, known := h.agentUpd[v.ID]
	switch {
	case !v.Online:
		v.UpdateNote = "The server is offline."
	case !known:
		v.UpdateNote, v.UpdateCmd = tooOldNote, manualUpdate
	case why != "":
		v.UpdateNote = "This agent cannot update itself: " + why + "."
	case h.cfg.Version == "" || h.cfg.Version == "dev":
		v.UpdateNote = "The hub runs a development build, so there is no image tag to update to."
	}
	v.CanUpdate = v.Online && v.Outdated && v.UpdateNote == "" && (v.Update == nil || !v.Update.active())
}

// POST /api/servers/{id}/update : ask an agent to move to the hub's version.
func (h *Hub) updateServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var sv *store.Server
	running := 0
	h.db.View(func(s *store.State) {
		if x := h.serverByID(s, id); x != nil {
			c := *x
			sv = &c
		}
		for _, b := range s.Builds {
			if b.ServerID == id && b.Status == "running" {
				running++
			}
		}
	})
	switch {
	case sv == nil:
		fail(w, 404, "server not found")
		return
	case sv.Local:
		fail(w, 400, "the hub updates on its own server: "+strings.ReplaceAll(manualUpdate, " -f docker-compose.agent.yml", ""))
		return
	case running > 0:
		fail(w, 409, fmt.Sprintf("%d build(s) are running on %s; update when they finish", running, sv.Name))
		return
	}
	v := serverView{ID: sv.ID, Version: sv.Version}
	h.mu.Lock()
	ag := h.agents[id]
	h.mu.Unlock()
	v.Online = ag != nil
	h.updateView(&v)
	switch {
	case v.Update != nil && v.Update.active():
		fail(w, 409, "an update is already under way")
		return
	case !v.Outdated:
		fail(w, 409, sv.Name+" already runs "+h.cfg.Version)
		return
	case !v.CanUpdate:
		fail(w, 409, v.UpdateNote)
		return
	}
	now := time.Now()
	up := &agentUpdate{State: "requested", Message: "Asked the agent to update", From: sv.Version, Target: h.cfg.Version, Started: now, Updated: now}
	h.mu.Lock()
	h.updates[id] = up
	h.mu.Unlock()
	if !ag.send("update", map[string]string{"version": h.cfg.Version}) {
		h.mu.Lock()
		up.State, up.Message, up.Updated = "failed", "The agent did not take the request; it may be reconnecting. Try again.", time.Now()
		h.mu.Unlock()
		fail(w, 503, up.Message)
		return
	}
	h.audit(r, u.Login, "server.update", sv.Name+" "+sv.Version+" -> "+h.cfg.Version)
	writeJSON(w, 200, map[string]any{"ok": true, "target": h.cfg.Version})
}

// POST /api/agent/update : progress from the agent, or from its update helper.
func (h *Hub) agentUpdateReport(w http.ResponseWriter, r *http.Request) {
	sv := h.agentAuth(r)
	if sv == nil {
		fail(w, 401, "bad agent token")
		return
	}
	var in struct{ State, Message string }
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad body")
		return
	}
	if in.State != "pulling" && in.State != "restarting" && in.State != "failed" {
		fail(w, 400, "unknown state")
		return
	}
	if len(in.Message) > 1000 {
		in.Message = in.Message[:1000]
	}
	h.mu.Lock()
	u := h.updates[sv.ID]
	if u == nil { // the hub restarted since the request
		u = &agentUpdate{From: sv.Version, Target: h.cfg.Version, Started: time.Now()}
		h.updates[sv.ID] = u
	}
	if u.State != "done" {
		u.State, u.Message, u.Updated = in.State, in.Message, time.Now()
	}
	h.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// updating reports the servers whose agent is restarting for an update:
// builds for them wait in the queue instead of being sent to a dying agent.
func (h *Hub) updatingServers() map[string]bool {
	out := map[string]bool{}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, u := range h.updates {
		if u.active() && time.Since(u.Started) < updateTimeout {
			out[id] = true
		}
	}
	return out
}
