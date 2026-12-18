package hub

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

func TestSectionsPlaceAndMove(t *testing.T) {
	x := newTH(t, Config{})
	now := time.Now()
	x.h.db.Update(func(s *store.State) {
		s.Projects = append(s.Projects,
			&store.Project{ID: "p1", Name: "fresh", Created: now},
			&store.Project{ID: "p2", Name: "old", Created: now.AddDate(-2, 0, 0)},
			&store.Project{ID: "p3", Name: "mid", Created: now.AddDate(0, -3, 0)})
		s.Builds = append(s.Builds, &store.Build{ID: store.NewID(), ProjectID: "p2", Number: 1, Action: "deploy", Status: "success", Queued: now.AddDate(0, 0, -5)})
	})
	op, v := x.session("operator"), x.session("viewer")
	where := func() map[string]string {
		var d struct {
			Projects []struct{ ID, Section string }
		}
		json.Unmarshal(x.do("GET", "/api/dashboard", v, nil).Body.Bytes(), &d)
		out := map[string]string{}
		for _, p := range d.Projects {
			out[p.ID] = p.Section
		}
		return out
	}
	if got := where(); got["p1"] != "active" || got["p2"] != "active" || got["p3"] != "months" {
		t.Fatalf("automatic placement: %v", got)
	}
	if rec := x.do("PUT", "/api/sections/years", v, map[string]string{"name": "Archive"}); rec.Code != 403 {
		t.Fatalf("a viewer renamed a section: %d", rec.Code)
	}
	if rec := x.do("PUT", "/api/sections/years", op, map[string]string{"name": "Archive"}); rec.Code != 200 {
		t.Fatalf("rename: %d %s", rec.Code, rec.Body.String())
	}
	if rec := x.do("PUT", "/api/sections/months", op, map[string]string{"name": "archive"}); rec.Code != 400 {
		t.Fatalf("a duplicate name was accepted: %d", rec.Code)
	}
	if rec := x.do("PUT", "/api/projects/p1/section", op, map[string]string{"section": "years"}); rec.Code != 200 {
		t.Fatalf("move: %d %s", rec.Code, rec.Body.String())
	}
	if got := where(); got["p1"] != "years" {
		t.Fatalf("moved project: %v", got)
	}
	// deleting a section moves its projects, never deletes them
	if rec := x.do("DELETE", "/api/sections/years?to=months", op, nil); rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	var n int
	var p1 string
	x.h.db.View(func(s *store.State) {
		n = len(s.Projects)
		for _, p := range s.Projects {
			if p.ID == "p1" {
				p1 = p.Section
			}
		}
	})
	if n != 3 || p1 != "months" {
		t.Fatalf("after delete: %d projects, p1 in %q", n, p1)
	}
	if rec := x.do("PUT", "/api/sections/order", op, map[string][]string{"ids": {"months"}}); rec.Code != 400 {
		t.Fatalf("an order missing a section was accepted: %d", rec.Code)
	}
}
