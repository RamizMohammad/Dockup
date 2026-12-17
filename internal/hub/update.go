package hub

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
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
	if older, ok := olderVersion(v.Version, h.cfg.Version); ok && older && v.CanUpdate && h.autoTried[v.ID] != h.cfg.Version {
		v.AutoUpdate = true // serverViews clears it when auto-update is off
	}
}

// POST /api/servers/{id}/update : ask an agent to move to the hub's version.
func (h *Hub) updateServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	name, from, code, err := h.startUpdate(r.PathValue("id"))
	if err != nil {
		fail(w, code, err.Error())
		return
	}
	h.audit(r, u.Login, "server.update", name+" "+from+" -> "+h.cfg.Version)
	writeJSON(w, 200, map[string]any{"ok": true, "target": h.cfg.Version})
}

// startUpdate sends the update request to a server's agent. It returns the
// server's name and version, or an HTTP status and the reason it cannot.
func (h *Hub) startUpdate(id string) (name, from string, code int, err error) {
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
		return "", "", 404, errors.New("server not found")
	case sv.Local:
		return "", "", 400, errors.New("the hub updates on its own server: " + strings.ReplaceAll(manualUpdate, " -f docker-compose.agent.yml", ""))
	case running > 0:
		return "", "", 409, fmt.Errorf("%d build(s) are running on %s; update when they finish", running, sv.Name)
	}
	v := serverView{ID: sv.ID, Version: sv.Version}
	h.mu.Lock()
	ag := h.agents[id]
	h.mu.Unlock()
	v.Online = ag != nil
	h.updateView(&v)
	switch {
	case v.Update != nil && v.Update.active():
		return "", "", 409, errors.New("an update is already under way")
	case !v.Outdated:
		return "", "", 409, errors.New(sv.Name + " already runs " + h.cfg.Version)
	case !v.CanUpdate:
		return "", "", 409, errors.New(v.UpdateNote)
	}
	now := time.Now()
	up := &agentUpdate{State: "requested", Message: "Asked the agent to update", From: sv.Version, Target: h.cfg.Version, Started: now, Updated: now}
	h.mu.Lock()
	if cur := h.updates[id]; cur != nil && cur.active() {
		h.mu.Unlock()
		return "", "", 409, errors.New("an update is already under way")
	}
	h.updates[id] = up
	h.mu.Unlock()
	if !ag.send("update", map[string]string{"version": h.cfg.Version}) {
		h.mu.Lock()
		up.State, up.Message, up.Updated = "failed", "The agent did not take the request; it may be reconnecting. Try again.", time.Now()
		h.mu.Unlock()
		return "", "", 503, errors.New(up.Message)
	}
	return sv.Name, sv.Version, 200, nil
}

// ---------------- automatic updates ----------------

// autoUpdateOn reports whether the hub updates older agents by itself (the default).
func (h *Hub) autoUpdateOn() bool {
	off := false
	h.db.View(func(s *store.State) { off = s.Settings.NoAgentAutoUpdate })
	return !off
}

// autoUpdate updates an agent that runs an older version than the hub, once
// per hub version: a failed attempt is not retried in a loop (the card shows
// the error and a Try again button). Called on every agent ping, so an agent
// that is busy is updated once its builds finish.
func (h *Hub) autoUpdate(id string) {
	if !h.autoUpdateOn() {
		return
	}
	var version string
	h.db.View(func(s *store.State) {
		if sv := h.serverByID(s, id); sv != nil && !sv.Local {
			version = sv.Version
		}
	})
	if older, ok := olderVersion(version, h.cfg.Version); !ok || !older {
		return // never downgrade, and leave unknown version schemes alone
	}
	h.mu.Lock()
	why, known := h.agentUpd[id]
	tried := h.autoTried[id] == h.cfg.Version
	cur := h.updates[id]
	h.mu.Unlock()
	if !known || why != "" || tried || (cur != nil && cur.active()) {
		return
	}
	busy := false
	h.db.View(func(s *store.State) {
		for _, b := range s.Builds {
			if b.ServerID == id && (b.Status == "running" || b.Status == "queued") {
				busy = true
			}
		}
	})
	if busy {
		return // try again on a later ping
	}
	h.mu.Lock()
	h.autoTried[id] = h.cfg.Version
	h.mu.Unlock()
	name, from, _, err := h.startUpdate(id)
	if err != nil {
		log.Printf("auto-update of agent %s: %v", id, err)
		return
	}
	log.Printf("auto-updating agent %s from %s to %s", name, from, h.cfg.Version)
	h.audit(nil, "system", "server.update", name+" "+from+" -> "+h.cfg.Version+" (automatic)")
}

// olderVersion reports whether version a is older than b, comparing the
// dotted numbers ("v4.2" < "V4.10"). ok is false when either is not of that form.
func olderVersion(a, b string) (older, ok bool) {
	pa, oka := versionParts(a)
	pb, okb := versionParts(b)
	if !oka || !okb {
		return false, false
	}
	for i := 0; i < len(pa) || i < len(pb); i++ {
		x, y := 0, 0
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x < y, true
		}
	}
	return false, true
}

func versionParts(v string) ([]int, bool) {
	v = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(v)), "v")
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil, false
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

// GET/PUT /api/settings/agents : whether the hub updates older agents by itself.
func (h *Hub) getAgentSettings(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, 200, map[string]bool{"autoUpdate": h.autoUpdateOn()})
}

func (h *Hub) putAgentSettings(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in struct {
		AutoUpdate *bool `json:"autoUpdate"`
	}
	if readJSON(r, &in) != nil || in.AutoUpdate == nil {
		fail(w, 400, "autoUpdate (true or false) required")
		return
	}
	h.db.Update(func(s *store.State) { s.Settings.NoAgentAutoUpdate = !*in.AutoUpdate })
	state := "off"
	if *in.AutoUpdate {
		state = "on"
		h.mu.Lock()
		h.autoTried = map[string]string{} // turning it on again gives failed agents a fresh try
		h.mu.Unlock()
	}
	h.audit(r, u.Login, "settings.update", "agent auto-update "+state)
	writeJSON(w, 200, map[string]bool{"autoUpdate": *in.AutoUpdate})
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
