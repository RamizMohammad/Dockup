package hub

import (
	"fmt"
	"net/http"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Build slots: each server can cap how many builds run on it at once. A
// build over the cap stays queued, marked as waiting for a slot, and starts
// when one frees up, oldest first. The hub decides when a build starts, so
// agents need no update for this.

const maxSlots = 64

func (h *Hub) setServerSlots(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in struct {
		Slots int `json:"slots"`
	}
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad request")
		return
	}
	if in.Slots < 0 || in.Slots > maxSlots {
		fail(w, 400, fmt.Sprintf("build slots must be 0 (no limit) to %d", maxSlots))
		return
	}
	id := r.PathValue("id")
	name := ""
	h.db.Update(func(s *store.State) {
		if sv := h.serverByID(s, id); sv != nil {
			sv.Slots, name = in.Slots, sv.Name
		}
	})
	if name == "" {
		fail(w, 404, "server not found")
		return
	}
	h.audit(r, u.Login, "server.slots", fmt.Sprintf("%s: %d", name, in.Slots))
	h.pump() // a raised limit can start waiting builds now
	writeJSON(w, 200, map[string]any{"ok": true, "slots": in.Slots})
}
