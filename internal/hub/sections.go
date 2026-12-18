package hub

import (
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Projects page sections. A project sits in the section it was moved to; a
// project never moved by hand sits in the section whose Auto rule fits how
// long ago it was last deployed (or created, before its first deploy).

const maxSections = 20

var autoRules = map[string]bool{"": true, "recent": true, "months": true, "years": true}

// autoRule is the rule that fits a project last active at t.
func autoRule(t, now time.Time) string {
	switch age := now.Sub(t); {
	case age <= 30*24*time.Hour:
		return "recent"
	case age <= 365*24*time.Hour:
		return "months"
	}
	return "years"
}

// placeProject returns the section a project shows in, and whether it was
// moved there by hand. A project whose section is gone falls back to its
// Auto rule; with no section for the rule it goes to the first section.
func placeProject(s *store.State, p *store.Project, active, now time.Time) (string, bool) {
	if len(s.Sections) == 0 {
		return "", false
	}
	if p.Section != "" {
		for _, sc := range s.Sections {
			if sc.ID == p.Section {
				return sc.ID, true
			}
		}
	}
	rule := autoRule(active, now)
	for _, sc := range s.Sections {
		if sc.Auto == rule {
			return sc.ID, false
		}
	}
	return s.Sections[0].ID, false
}

func sectionByID(s *store.State, id string) *store.Section {
	for _, sc := range s.Sections {
		if sc.ID == id {
			return sc
		}
	}
	return nil
}

// cleanSectionName trims a section name and checks it is short, printable
// and not already used by another section.
func cleanSectionName(s *store.State, v, self string) (string, string) {
	v = strings.Join(strings.Fields(v), " ")
	if v == "" {
		return "", "section name required"
	}
	if utf8.RuneCountInString(v) > 40 {
		return "", "section name is too long (40 characters at most)"
	}
	for _, c := range v {
		if !unicode.IsPrint(c) {
			return "", "section name has characters that cannot be shown"
		}
	}
	for _, sc := range s.Sections {
		if sc.ID != self && strings.EqualFold(sc.Name, v) {
			return "", "a section named " + sc.Name + " already exists"
		}
	}
	return v, ""
}

func sectionViews(s *store.State) []store.Section {
	out := make([]store.Section, 0, len(s.Sections))
	for _, sc := range s.Sections {
		out = append(out, *sc)
	}
	return out
}

// POST /api/sections {name}
func (h *Hub) createSection(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ Name string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	var msg string
	var sc *store.Section
	h.db.Mutate(func(s *store.State) bool {
		if len(s.Sections) >= maxSections {
			msg = "a hub can have 20 sections at most"
			return false
		}
		var name string
		if name, msg = cleanSectionName(s, b.Name, ""); msg != "" {
			return false
		}
		sc = &store.Section{ID: store.NewID(), Name: name}
		s.Sections = append(s.Sections, sc)
		return true
	})
	if msg != "" {
		fail(w, 400, msg)
		return
	}
	h.audit(r, u.Login, "section.create", sc.Name)
	writeJSON(w, 200, sc)
}

// PUT /api/sections/{id} {name?, auto?}: rename, or choose the activity rule
// it collects unmoved projects by (a rule belongs to one section at a time).
func (h *Hub) updateSection(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var b struct {
		Name *string `json:"name"`
		Auto *string `json:"auto"`
	}
	if readJSON(r, &b) != nil || (b.Name == nil && b.Auto == nil) {
		fail(w, 400, "bad request")
		return
	}
	if b.Auto != nil && !autoRules[*b.Auto] {
		fail(w, 400, "unknown auto rule")
		return
	}
	code, msg, old, name := 0, "", "", ""
	h.db.Mutate(func(s *store.State) bool {
		sc := sectionByID(s, id)
		if sc == nil {
			code, msg = 404, "section not found"
			return false
		}
		old, name = sc.Name, sc.Name
		if b.Name != nil {
			if name, msg = cleanSectionName(s, *b.Name, id); msg != "" {
				code = 400
				return false
			}
		}
		sc.Name = name
		if b.Auto != nil {
			if *b.Auto != "" {
				for _, o := range s.Sections {
					if o.Auto == *b.Auto {
						o.Auto = ""
					}
				}
			}
			sc.Auto = *b.Auto
		}
		return true
	})
	if code != 0 {
		fail(w, code, msg)
		return
	}
	switch {
	case old != name:
		h.audit(r, u.Login, "section.rename", old+" → "+name)
	case b.Auto != nil:
		h.audit(r, u.Login, "section.auto", name+": "+*b.Auto)
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// PUT /api/sections/order {ids}: the new order, every section exactly once.
func (h *Hub) orderSections(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ IDs []string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	ok := h.db.Mutate(func(s *store.State) bool {
		if len(b.IDs) != len(s.Sections) {
			return false
		}
		next := make([]*store.Section, 0, len(b.IDs))
		seen := map[string]bool{}
		for _, id := range b.IDs {
			sc := sectionByID(s, id)
			if sc == nil || seen[id] {
				return false
			}
			seen[id] = true
			next = append(next, sc)
		}
		s.Sections = next
		return true
	})
	if !ok {
		fail(w, 400, "the order must list every section once")
		return
	}
	h.audit(r, u.Login, "section.order", strings.Join(b.IDs, ","))
	writeJSON(w, 200, map[string]any{"ok": true})
}

// DELETE /api/sections/{id}?to=<id>: projects moved into it go to "to"
// (or back to automatic placement), and its activity rule moves to "to"
// when that section has none. Projects are never deleted.
func (h *Hub) deleteSection(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, to := r.PathValue("id"), r.URL.Query().Get("to")
	code, msg, name := 0, "", ""
	h.db.Mutate(func(s *store.State) bool {
		sc := sectionByID(s, id)
		if sc == nil {
			code, msg = 404, "section not found"
			return false
		}
		if len(s.Sections) == 1 {
			code, msg = 400, "keep at least one section"
			return false
		}
		var dest *store.Section
		if to != "" {
			if dest = sectionByID(s, to); dest == nil || dest.ID == id {
				code, msg = 400, "choose another section for its projects"
				return false
			}
		}
		name = sc.Name
		for _, p := range s.Projects {
			if p.Section == id {
				p.Section = to
			}
		}
		if dest != nil && dest.Auto == "" {
			dest.Auto = sc.Auto
		}
		out := s.Sections[:0]
		for _, o := range s.Sections {
			if o.ID != id {
				out = append(out, o)
			}
		}
		s.Sections = out
		return true
	})
	if code != 0 {
		fail(w, code, msg)
		return
	}
	h.audit(r, u.Login, "section.delete", name)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// PUT /api/projects/{id}/section {section}: move a project into a section;
// an empty section puts it back under automatic placement.
func (h *Hub) setProjectSection(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var b struct{ Section string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	code, msg, proj, sec := 0, "", "", "automatic"
	h.db.Mutate(func(s *store.State) bool {
		var p *store.Project
		for _, x := range s.Projects {
			if x.ID == id {
				p = x
			}
		}
		if p == nil {
			code, msg = 404, "project not found"
			return false
		}
		if b.Section != "" {
			sc := sectionByID(s, b.Section)
			if sc == nil {
				code, msg = 400, "section not found"
				return false
			}
			sec = sc.Name
		}
		proj = p.Name
		if p.Section == b.Section {
			return false
		}
		p.Section = b.Section
		return true
	})
	if code != 0 {
		fail(w, code, msg)
		return
	}
	h.audit(r, u.Login, "project.section", proj+" → "+sec)
	writeJSON(w, 200, map[string]any{"ok": true})
}
