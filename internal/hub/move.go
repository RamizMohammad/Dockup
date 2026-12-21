package hub

// Moving a hub to another server: the hub remembers where it last ran, and
// a hub that finds itself somewhere else (a copied data folder or a restored
// backup) starts with scheduled and webhook builds paused until an admin
// finishes the move.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	neturl "net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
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

// instanceProof proves to an agent (through its old hub) that the hub at an
// address holds this instance's key: only a restored copy of the old hub can
// answer with the same proof.
func instanceProof(key []byte, id, nonce string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("dockup-instance|" + id + "|" + nonce))
	return hex.EncodeToString(m.Sum(nil))
}

func (h *Hub) instanceID() string {
	id := ""
	h.db.View(func(s *store.State) {
		if s.Instance != nil {
			id = s.Instance.ID
		}
	})
	return id
}

// GET /api/instance/proof?nonce=…
func (h *Hub) handleProof(w http.ResponseWriter, r *http.Request) {
	if h.hit("proof|"+h.clientIP(r), 60, time.Minute) {
		fail(w, 429, "too many requests")
		return
	}
	n := r.URL.Query().Get("nonce")
	if len(n) < 16 || len(n) > 128 {
		fail(w, 400, "bad nonce")
		return
	}
	id := h.instanceID()
	writeJSON(w, 200, map[string]string{"id": id, "proof": instanceProof(h.db.Key(), id, n)})
}

// movedMsg is what tells an agent the hub has moved: the new address, and a
// nonce with the proof the new hub must give for it.
func (h *Hub) movedMsg(url string) map[string]string {
	n := store.NewSecret(16)
	id := h.instanceID()
	return map[string]string{"url": url, "id": id, "nonce": n, "proof": instanceProof(h.db.Key(), id, n)}
}

// movedTo is where this hub moved to ("" when it did not).
func (h *Hub) movedTo() string {
	to := ""
	h.db.View(func(s *store.State) {
		if s.Instance != nil {
			to = s.Instance.MovedTo
		}
	})
	return to
}

// POST /api/move/start: the old hub pauses scheduled and webhook builds
// before its backup is made.
func (h *Hub) moveStart(w http.ResponseWriter, r *http.Request, u *store.User) {
	h.db.Update(func(s *store.State) {
		if s.Instance == nil {
			s.Instance = &store.Instance{ID: store.NewID()}
		}
		s.Instance.Paused, s.Instance.PausedWhy = true, "moving"
	})
	h.audit(r, u.Login, "settings.move.start", "scheduled and webhook builds paused")
	running := 0
	h.db.View(func(s *store.State) {
		for _, b := range s.Builds {
			if b.Status == "running" || b.Status == "queued" {
				running++
			}
		}
	})
	writeJSON(w, 200, map[string]int{"running": running})
}

// POST /api/move/cancel: the move is called off before agents were sent on.
func (h *Hub) moveCancel(w http.ResponseWriter, r *http.Request, u *store.User) {
	ok := false
	h.db.Update(func(s *store.State) {
		if in := s.Instance; in != nil && in.PausedWhy == "moving" && in.MovedTo == "" {
			in.Paused, in.PausedWhy = false, ""
			ok = true
		}
	})
	if !ok {
		fail(w, 409, "there is no move to call off")
		return
	}
	h.audit(r, u.Login, "settings.move.cancel", "")
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// cleanHubURL checks an address agents are to use.
func cleanHubURL(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := neturl.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" {
		return "", errors.New("enter the new hub's address, like https://deploy.example.com")
	}
	if u.Scheme == "http" && !envx.AllowInsecure() {
		return "", errors.New("agents only follow a hub on https:// (or set DOCKUP_ALLOW_INSECURE=1 on a closed network)")
	}
	return raw, nil
}

// POST /api/move/agents {url}: after the backup was restored on the new hub,
// check that it is that copy and send every agent there.
func (h *Hub) moveAgents(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ URL string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	url, err := cleanHubURL(b.URL)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if on, why := h.paused(); !on || why != "moving" {
		fail(w, 409, "start the move first (Move this hub)")
		return
	}
	n := store.NewSecret(16)
	cl := &http.Client{Timeout: 15 * time.Second}
	resp, err := cl.Get(url + "/api/instance/proof?nonce=" + n)
	if err != nil {
		fail(w, 502, "could not reach "+url+": "+err.Error())
		return
	}
	defer resp.Body.Close()
	var got struct{ ID, Proof string }
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&got) != nil {
		fail(w, 502, url+" did not answer like a Dockup hub: is the backup restored there, and does it run this version or newer?")
		return
	}
	id := h.instanceID()
	if got.ID != id || !hmac.Equal([]byte(got.Proof), []byte(instanceProof(h.db.Key(), id, n))) {
		fail(w, 409, url+" is a Dockup hub, but not a restored copy of this one: restore this hub's backup there first")
		return
	}
	h.db.Update(func(s *store.State) { s.Instance.MovedTo = url })
	sent, offline := 0, []string{}
	var servers []store.Server
	h.db.View(func(s *store.State) {
		for _, sv := range s.Servers {
			if !sv.Local {
				servers = append(servers, *sv)
			}
		}
	})
	for _, sv := range servers {
		h.mu.Lock()
		ac := h.agents[sv.ID]
		h.mu.Unlock()
		if ac != nil && ac.send("hub-moved", h.movedMsg(url)) {
			sent++
		} else {
			offline = append(offline, sv.Name)
		}
	}
	h.audit(r, u.Login, "settings.move.agents", url)
	writeJSON(w, 200, map[string]any{"sent": sent, "offline": offline})
}

func hostOf(u string) string {
	p, err := neturl.Parse(u)
	if err != nil {
		return ""
	}
	return strings.ToLower(p.Host)
}

// GET /api/move: the Finish move page.
func (h *Hub) moveStatus(w http.ResponseWriter, r *http.Request, u *store.User) {
	type agent struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Online  bool   `json:"online"`
		Version string `json:"version"`
	}
	type proj struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Missing []string `json:"missing,omitempty"`
	}
	var in store.Instance
	var agents []agent
	var local []proj
	var localID, localName string
	var hooks, passkeyOnly []string
	gh := false
	var paths = map[string][]string{}
	h.db.View(func(s *store.State) {
		if s.Instance != nil {
			in = *s.Instance
		}
		gh = s.GitHub != nil
		for _, sv := range s.Servers {
			if sv.Local {
				localID, localName = sv.ID, sv.Name
				continue
			}
			agents = append(agents, agent{ID: sv.ID, Name: sv.Name, Version: sv.Version})
		}
		for _, p := range s.Projects {
			if p.Webhook != "" {
				hooks = append(hooks, p.Name)
			}
			if p.ServerID != localID {
				continue
			}
			local = append(local, proj{ID: p.ID, Name: p.Name})
			one := *p
			for _, pp := range serverPaths(&store.State{Projects: []*store.Project{&one}}, localID) {
				paths[p.ID] = append(paths[p.ID], pp.Path)
			}
		}
		for _, x := range s.Users {
			if len(x.Passkeys) == 0 || (x.Allows("password") && x.PassHash != "") {
				continue
			}
			other := false
			for _, l := range x.Linked() {
				if x.Allows(l) {
					other = true
				}
			}
			if !other {
				passkeyOnly = append(passkeyOnly, x.Login)
			}
		}
	})
	h.mu.Lock()
	for i := range agents {
		agents[i].Online = h.agents[agents[i].ID] != nil
	}
	h.mu.Unlock()
	for i := range local {
		for _, p := range paths[local[i].ID] {
			if !runner.OnServer(p) {
				local[i].Missing = append(local[i].Missing, p)
			}
		}
	}
	changed := in.OldURL != "" && hostOf(in.OldURL) != hostOf(h.cfg.PublicURL)
	out := map[string]any{"instance": in, "url": h.cfg.PublicURL, "urlChanged": changed, "agents": agents,
		"local": map[string]any{"id": localID, "name": localName, "projects": local}}
	if changed {
		provs := []string{}
		for _, p := range h.providers() {
			provs = append(provs, p.ID)
		}
		out["address"] = map[string]any{"providers": provs, "callbackBase": h.baseURL(r) + "/auth/", "githubApp": gh,
			"webhooks": hooks, "hookBase": h.baseURL(r) + "/hooks/", "passkeyOnly": passkeyOnly}
	}
	writeJSON(w, 200, out)
}

// POST /api/move/finish: scheduled and webhook builds run again.
func (h *Hub) moveFinish(w http.ResponseWriter, r *http.Request, u *store.User) {
	ok := false
	h.db.Update(func(s *store.State) {
		if in := s.Instance; in != nil && in.Paused && in.PausedWhy != "moving" {
			in.Paused, in.PausedWhy, in.MovedFrom, in.OldURL = false, "", "", ""
			ok = true
		}
	})
	if !ok {
		fail(w, 409, "there is no move to finish")
		return
	}
	h.audit(r, u.Login, "settings.move.finish", "scheduled and webhook builds run again")
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /api/move/github-hook: point the GitHub App's webhook at this hub.
func (h *Hub) moveGitHubHook(w http.ResponseWriter, r *http.Request, u *store.User) {
	a := h.ghApp()
	if a == nil {
		fail(w, 404, "no GitHub App is connected")
		return
	}
	tok, err := a.jwt()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	url := h.baseURL(r) + "/hooks/github"
	if err := h.ghDo("PATCH", "/app/hook/config", "Bearer "+tok, map[string]string{"url": url}, nil); err != nil {
		fail(w, 502, err.Error())
		return
	}
	h.audit(r, u.Login, "github.hook", url)
	writeJSON(w, 200, map[string]string{"url": url, "settings": a.HTMLURL})
}
