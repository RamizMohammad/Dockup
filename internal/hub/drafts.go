package hub

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Project drafts: a new project form with some details filled in is kept
// as a draft until it is created or discarded. Each person sees only their
// own drafts. The form is stored sealed; a blank form is never saved (the
// panel decides what counts as blank and deletes the draft when cleared).

const (
	maxDrafts    = 20
	maxDraftSize = 256 << 10
)

type draftView struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Summary   string          `json:"summary"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Data      json.RawMessage `json:"data,omitempty"`
}

func viewOf(d *store.Draft) draftView {
	return draftView{ID: d.ID, Name: d.Name, Summary: d.Summary, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

// clip keeps a short single-line label.
func clip(v string, n int) string {
	v = strings.Join(strings.Fields(v), " ")
	if utf8.RuneCountInString(v) > n {
		v = string([]rune(v)[:n])
	}
	return v
}

// GET /api/drafts: the caller's drafts, newest first, without their data.
func (h *Hub) listDrafts(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []draftView{}
	h.db.View(func(s *store.State) {
		for i := len(s.Drafts) - 1; i >= 0; i-- {
			if d := s.Drafts[i]; d.Owner == u.ID {
				out = append(out, viewOf(d))
			}
		}
	})
	for i := 1; i < len(out); i++ { // newest edit first
		for j := i; j > 0 && out[j].UpdatedAt.After(out[j-1].UpdatedAt); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	writeJSON(w, 200, out)
}

// GET /api/drafts/{id}: one draft with its form data.
func (h *Hub) getDraft(w http.ResponseWriter, r *http.Request, u *store.User) {
	var d store.Draft
	found := false
	h.db.View(func(s *store.State) {
		for _, x := range s.Drafts {
			if x.ID == r.PathValue("id") && x.Owner == u.ID {
				d, found = *x, true
			}
		}
	})
	if !found {
		fail(w, 404, "draft not found")
		return
	}
	raw, err := h.db.Open(d.DataEnc)
	if err != nil || !json.Valid([]byte(raw)) {
		fail(w, 500, "draft could not be read")
		return
	}
	v := viewOf(&d)
	v.Data = json.RawMessage(raw)
	writeJSON(w, 200, v)
}

// PUT /api/drafts/{id} {data}: create ("new") or replace a draft.
func (h *Hub) saveDraft(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Data json.RawMessage `json:"data"`
	}
	if readJSON(r, &b) != nil || len(b.Data) == 0 || b.Data[0] != '{' {
		fail(w, 400, "bad request")
		return
	}
	if len(b.Data) > maxDraftSize {
		fail(w, 400, "draft is too large")
		return
	}
	var meta struct {
		Name   string `json:"name"`
		Source struct {
			Kind string `json:"kind"`
			Repo string `json:"repo"`
			Path string `json:"path"`
		} `json:"source"`
	}
	_ = json.Unmarshal(b.Data, &meta)
	sum := meta.Source.Path
	if meta.Source.Kind == "git" {
		sum = meta.Source.Repo
	}
	id, now, msg := r.PathValue("id"), time.Now().UTC(), ""
	enc := h.db.Seal(string(b.Data))
	var d *store.Draft
	h.db.Mutate(func(s *store.State) bool {
		if id != "new" {
			for _, x := range s.Drafts {
				if x.ID == id && x.Owner == u.ID {
					d = x
				}
			}
			if d == nil {
				msg = "draft not found"
				return false
			}
		} else {
			n := 0
			for _, x := range s.Drafts {
				if x.Owner == u.ID {
					n++
				}
			}
			if n >= maxDrafts {
				msg = "you have 20 drafts already: finish or discard one first"
				return false
			}
			d = &store.Draft{ID: store.NewID(), Owner: u.ID, CreatedAt: now}
			s.Drafts = append(s.Drafts, d)
		}
		d.Name, d.Summary, d.DataEnc, d.UpdatedAt = clip(meta.Name, 80), clip(sum, 200), enc, now
		return true
	})
	if msg == "draft not found" {
		fail(w, 404, msg)
		return
	}
	if msg != "" {
		fail(w, 400, msg)
		return
	}
	writeJSON(w, 200, viewOf(d))
}

// DELETE /api/drafts/{id}: discard a draft (also called after the project
// is created from it, with ?quiet=1 so it is not logged as discarded).
func (h *Hub) deleteDraft(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, name := r.PathValue("id"), ""
	ok := h.db.Mutate(func(s *store.State) bool {
		for i, x := range s.Drafts {
			if x.ID == id && x.Owner == u.ID {
				name = x.Name
				s.Drafts = append(s.Drafts[:i], s.Drafts[i+1:]...)
				return true
			}
		}
		return false
	})
	if !ok {
		fail(w, 404, "draft not found")
		return
	}
	if r.URL.Query().Get("quiet") == "" {
		if name == "" {
			name = "untitled"
		}
		h.audit(r, u.Login, "draft.discard", name)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
