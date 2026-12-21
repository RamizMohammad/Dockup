package hub

// Moving an agent to another machine: each agent keeps a random machine ID.
// When a new machine connects with a server's token it takes the server
// over, the old machine is told to stop, and the server's saved files are
// written to the new machine.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// unpackState is the latest write-back of saved files to a server.
type unpackState struct {
	At     time.Time          `json:"at"`
	State  string             `json:"state"` // sent | done | failed
	Report runner.WriteReport `json:"report"`
	Error  string             `json:"error,omitempty"`
}

// claimMachine records which machine runs server id. It reports whether the
// machine is turned away (it was replaced) and whether it just took over.
func (h *Hub) claimMachine(id, machine string) (refused, moved bool, from string) {
	if machine == "" { // an agent older than machine IDs
		return false, false, ""
	}
	h.db.Update(func(s *store.State) {
		sv := h.serverByID(s, id)
		if sv == nil {
			return
		}
		for _, r := range sv.Retired {
			if r == machine {
				refused = true
				return
			}
		}
		switch {
		case sv.MachineID == "":
			sv.MachineID = machine
		case sv.MachineID != machine:
			sv.Retired = append(sv.Retired, sv.MachineID)
			if len(sv.Retired) > 20 {
				sv.Retired = sv.Retired[len(sv.Retired)-20:]
			}
			from = sv.Hostname
			sv.MovedFrom, sv.MovedAt, sv.MachineID = sv.Hostname, time.Now(), machine
			moved = true
		}
	})
	return
}

// afterMove writes the server's saved files to the machine that just took it
// over, if the hub has any.
func (h *Hub) afterMove(ac *agentConn, sv store.Server, from string) {
	h.audit(nil, "system", "server.moved", fmt.Sprintf("%s moved from %s to another machine", sv.Name, from))
	log.Printf("server %s now runs on another machine (was %s)", sv.Name, from)
	if _, err := os.Stat(serverFilesPath(h.cfg.DataDir, sv.ID)); err != nil {
		return
	}
	h.sendUnpack(ac, sv.ID)
}

func (h *Hub) sendUnpack(ac *agentConn, id string) bool {
	if !ac.send("unpack", map[string]string{"server": id}) {
		return false
	}
	h.mu.Lock()
	h.unpacks[id] = &unpackState{At: time.Now(), State: "sent"}
	h.mu.Unlock()
	return true
}

// GET /api/agent/serverfiles: the saved files of the calling agent's server.
func (h *Hub) agentServerFiles(w http.ResponseWriter, r *http.Request) {
	sv := h.agentAuth(r)
	if sv == nil {
		fail(w, 401, "bad agent token")
		return
	}
	rc, err := openServerFiles(h.cfg.DataDir, h.db.Key(), sv.ID)
	if err != nil {
		fail(w, 404, "no saved files for this server")
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", "application/x-tar")
	io.Copy(w, rc)
}

// POST /api/agent/serverfiles/report: what the agent wrote.
func (h *Hub) agentServerFilesReport(w http.ResponseWriter, r *http.Request) {
	sv := h.agentAuth(r)
	if sv == nil {
		fail(w, 401, "bad agent token")
		return
	}
	var in struct {
		Report runner.WriteReport `json:"report"`
		Error  string             `json:"error"`
	}
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad report")
		return
	}
	st := &unpackState{At: time.Now(), State: "done", Report: in.Report, Error: in.Error}
	if in.Error != "" {
		st.State = "failed"
	}
	h.mu.Lock()
	h.unpacks[sv.ID] = st
	h.mu.Unlock()
	h.audit(nil, "system", "server.files", fmt.Sprintf("%s: %d written, %d kept, %d failed %s", sv.Name, len(in.Report.Written), len(in.Report.Kept), len(in.Report.Failed), in.Error))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /api/servers/{id}/files: save the server's files on the hub now.
func (h *Hub) saveServerFiles(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var sv store.Server
	var paths []runner.PackPath
	found := false
	h.db.View(func(s *store.State) {
		if x := h.serverByID(s, id); x != nil {
			sv, found, paths = *x, true, serverPaths(s, id)
		}
	})
	if !found {
		fail(w, 404, "server not found")
		return
	}
	if len(paths) == 0 {
		writeJSON(w, 200, map[string]any{"report": runner.PackReport{}, "note": "no project on this server uses files outside Dockup's own folders"})
		return
	}
	tmp, err := os.CreateTemp("", "dockup-pack-*.tar")
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	var rep runner.PackReport
	if sv.Local {
		rep, err = runner.PackFiles(tmp, paths)
	} else {
		rep, err = h.collectAgent(ctx, sv, paths, tmp)
	}
	if err != nil {
		fail(w, 502, sv.Name+": "+err.Error())
		return
	}
	tmp.Sync()
	h.source().keep(sv, tmp.Name())
	h.audit(r, u.Login, "server.files.save", fmt.Sprintf("%s: %d files", sv.Name, rep.Count))
	writeJSON(w, 200, map[string]any{"report": rep})
}

// POST /api/servers/{id}/files/restore: write the saved files to the server
// again (files already there are left alone).
func (h *Hub) restoreServerFiles(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var sv store.Server
	found := false
	h.db.View(func(s *store.State) {
		if x := h.serverByID(s, id); x != nil {
			sv, found = *x, true
		}
	})
	if !found {
		fail(w, 404, "server not found")
		return
	}
	if sv.Local {
		rc, err := openServerFiles(h.cfg.DataDir, h.db.Key(), id)
		if err != nil {
			fail(w, 404, "no saved files for this server")
			return
		}
		defer rc.Close()
		rep, err := runner.WriteFiles(r.Context(), rc)
		st := &unpackState{At: time.Now(), State: "done", Report: rep}
		if err != nil {
			st.State, st.Error = "failed", err.Error()
		}
		h.mu.Lock()
		h.unpacks[id] = st
		h.mu.Unlock()
		writeJSON(w, 200, st)
		return
	}
	if _, err := os.Stat(serverFilesPath(h.cfg.DataDir, id)); err != nil {
		fail(w, 404, "no saved files for this server")
		return
	}
	h.mu.Lock()
	ac := h.agents[id]
	h.mu.Unlock()
	if ac == nil || !h.sendUnpack(ac, id) {
		fail(w, 409, sv.Name+" is offline")
		return
	}
	h.audit(r, u.Login, "server.files.restore", sv.Name)
	writeJSON(w, 200, map[string]string{"state": "sent"})
}

// POST /api/servers/{id}/redeploy: deploy every project on the server again,
// after a move.
func (h *Hub) redeployServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var ids []string
	found := false
	h.db.View(func(s *store.State) {
		if h.serverByID(s, id) != nil {
			found = true
		}
		for _, p := range s.Projects {
			if p.ServerID == id && !p.Disabled {
				ids = append(ids, p.ID)
			}
		}
	})
	if !found {
		fail(w, 404, "server not found")
		return
	}
	queued, failed := 0, []string{}
	for _, pid := range ids {
		if _, err := h.enqueue(pid, "deploy", "move", u.Login, nil, ""); err != nil {
			failed = append(failed, err.Error())
		} else {
			queued++
		}
	}
	h.audit(r, u.Login, "server.redeploy", fmt.Sprintf("%s: %d projects", id, queued))
	writeJSON(w, 200, map[string]any{"queued": queued, "failed": failed})
}

// POST /api/servers/{id}/moved/dismiss: hide the "moved" note on the card.
func (h *Hub) dismissMoved(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	ok := false
	h.db.Update(func(s *store.State) {
		if sv := h.serverByID(s, id); sv != nil {
			sv.MovedFrom, sv.MovedAt, ok = "", time.Time{}, true
		}
	})
	if !ok {
		fail(w, 404, "server not found")
		return
	}
	h.mu.Lock()
	delete(h.unpacks, id)
	h.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func replacedJSON(host string) []byte {
	b, _ := json.Marshal(map[string]string{"error": "replaced: this server's token now runs on another machine", "host": host})
	return b
}
