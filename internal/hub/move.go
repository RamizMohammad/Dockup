package hub

// Moving a hub to another server: the hub remembers where it last ran, and
// a hub that finds itself somewhere else (a copied data folder or a restored
// backup) starts with scheduled and webhook builds paused until an admin
// finishes the move.

import (
	"log"
	"path/filepath"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// checkMoved records where the hub runs and pauses it when that changed.
func (h *Hub) checkMoved() {
	host := runner.HostName()
	dir, _ := filepath.Abs(h.cfg.DataDir)
	var moved bool
	var from string
	h.db.Update(func(s *store.State) {
		in := s.Instance
		if in == nil {
			s.Instance = &store.Instance{ID: store.NewID(), Host: host, DataDir: dir, URL: h.cfg.PublicURL}
			return
		}
		if in.ID == "" {
			in.ID = store.NewID()
		}
		if (in.Host != "" && host != "" && in.Host != host) || (in.DataDir != "" && in.DataDir != dir) {
			if !in.Paused || in.PausedWhy == "moving" {
				in.Paused, in.PausedWhy = true, "copied"
			}
			if in.MovedFrom == "" {
				in.MovedFrom, in.OldURL, in.MovedAt = in.Host, in.URL, time.Now()
			}
			in.MovedTo = ""
			moved, from = true, in.Host
		}
		in.Host, in.DataDir, in.URL = host, dir, h.cfg.PublicURL
	})
	if moved {
		log.Printf("this hub last ran on %s: scheduled and webhook builds are paused until an admin finishes the move (Settings > Backup & move)", from)
	}
}

// paused reports whether scheduled and webhook builds are held back, and why.
func (h *Hub) paused() (bool, string) {
	var on bool
	var why string
	h.db.View(func(s *store.State) {
		if s.Instance != nil {
			on, why = s.Instance.Paused, s.Instance.PausedWhy
		}
	})
	return on, why
}

// pausedMsg explains a webhook that was not built.
func pausedMsg(why string) string {
	if why == "moving" {
		return "this hub is moving to another server: webhook builds are paused"
	}
	return "this hub was moved and an admin has not finished the move yet: webhook builds are paused"
}

// moveBanner is what the top of every page shows admins while a move is
// under way, or nil.
func (h *Hub) moveBanner() map[string]any {
	var out map[string]any
	h.db.View(func(s *store.State) {
		if in := s.Instance; in != nil && (in.Paused || in.MovedTo != "") {
			out = map[string]any{"why": in.PausedWhy, "from": in.MovedFrom, "to": in.MovedTo, "paused": in.Paused}
		}
	})
	return out
}
