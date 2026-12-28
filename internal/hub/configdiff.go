package hub

// Config diff: every deploy records the compose file and env it ran with
// (runner.Config), stored as two deduplicated snapshots in history.db. The
// build page compares a deploy with the previous successful one of the same
// project.

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
	"github.com/RamizMohammad/dockup/internal/textdiff"
)

// envSnapshot is the env part of a config snapshot, as stored.
type envSnapshot struct {
	Env      []runner.EnvVar `json:"env"`
	Profiles []string        `json:"profiles,omitempty"`
}

// saveConfig stores what a deploy ran with and names it on the build. It
// runs before finish, so the build is still active.
func (h *Hub) saveConfig(id string, c *runner.Config) {
	if c == nil || id == "" {
		return
	}
	compose := c.Compose
	if len(compose) > runner.MaxConfigCompose {
		compose, c.Cut = compose[:runner.MaxConfigCompose], true
	}
	compose = strings.ToValidUTF8(compose, "?")
	es := envSnapshot{Profiles: c.Profiles}
	seen := map[string]bool{}
	for _, e := range c.Env { // an agent's report is checked like any input
		if e.Key == "" || seen[e.Key] || len(es.Env) >= 500 || !utf8.ValidString(e.Key+e.Value) {
			continue
		}
		seen[e.Key] = true
		e.Key, e.Value, e.From = cut(e.Key, 200), cut(e.Value, 300), cut(e.From, 10)
		es.Env = append(es.Env, e)
	}
	slices.SortFunc(es.Env, func(a, b runner.EnvVar) int { return strings.Compare(a.Key, b.Key) })
	ej, _ := json.Marshal(es)
	ch, err := h.db.PutSnapshot([]byte(compose))
	if err != nil {
		return
	}
	eh, err := h.db.PutSnapshot(ej)
	if err != nil {
		return
	}
	ref := &store.ConfigRef{File: cut(c.File, 300), Compose: ch, Env: eh, Cut: c.Cut, Vars: len(es.Env)}
	h.db.Update(func(s *store.State) {
		for _, b := range s.Builds {
			if b.ID == id && store.ActiveStatus(b.Status) {
				b.Config = ref
			}
		}
	})
}

// configSide is one deploy in a comparison.
type configSide struct {
	ID       string    `json:"id"`
	Number   int       `json:"number"`
	Commit   string    `json:"commit,omitempty"`
	Branch   string    `json:"branch,omitempty"` // a one-off branch, "" for the saved one
	Finished time.Time `json:"finished"`
	File     string    `json:"file"`
	Cut      bool      `json:"cut,omitempty"`
}

// envChange is one variable that was added, removed or changed. Old and New
// are left out for masked values and for people who may not see values.
type envChange struct {
	Key    string `json:"k"`
	Change string `json:"change"` // added | removed | changed
	Old    string `json:"old,omitempty"`
	New    string `json:"new,omitempty"`
	From   string `json:"from,omitempty"`
	Masked bool   `json:"masked,omitempty"`
}

// envVarView is one variable of a first deploy.
type envVarView struct {
	Key    string `json:"k"`
	Value  string `json:"v,omitempty"`
	From   string `json:"from,omitempty"`
	Masked bool   `json:"masked,omitempty"`
}

type configDiffView struct {
	Available bool             `json:"available"`
	Why       string           `json:"why,omitempty"`
	Build     *configSide      `json:"build,omitempty"`
	Base      *configSide      `json:"base,omitempty"` // nil: nothing earlier to compare with
	Values    bool             `json:"values"`         // env values are shown to this person
	Compose   *textdiff.Result `json:"compose,omitempty"`
	FileMoved bool             `json:"fileMoved,omitempty"`
	Env       []envChange      `json:"env"`
	EnvSame   int              `json:"envSame"`
	Profiles  [2][]string      `json:"profiles,omitempty"` // old, new when they differ
	Changes   *store.Changes   `json:"changes,omitempty"`  // commits between the two
	// a first deploy shows what it ran with instead of a comparison
	Text string       `json:"text,omitempty"`
	Vars []envVarView `json:"vars,omitempty"`
}

func side(b store.Build) *configSide {
	return &configSide{ID: b.ID, Number: b.Number, Commit: b.Commit, Branch: b.Branch, Finished: b.Finished, File: b.Config.File, Cut: b.Config.Cut}
}

func (h *Hub) loadEnvSnapshot(hash string) (envSnapshot, bool) {
	var es envSnapshot
	raw, ok := h.db.Snapshot(hash)
	if !ok || json.Unmarshal(raw, &es) != nil {
		return es, false
	}
	return es, true
}

// buildConfig answers GET /api/builds/{id}/config: what changed in the
// compose file and env since the previous successful deploy. Env values are
// shown only to admins of the project, as the env itself is.
func (h *Hub) buildConfig(w http.ResponseWriter, r *http.Request, u *store.User) {
	b, ok := h.db.Build(r.PathValue("id"))
	if !ok {
		fail(w, 404, "not found")
		return
	}
	v := configDiffView{Env: []envChange{}, Values: u.Can(b.ProjectID, "admin")}
	if b.Config == nil {
		switch {
		case b.Action != "deploy" && b.Action != "rollback":
			v.Why = "Only deploys and rollbacks record their compose file and env."
		case store.ActiveStatus(b.Status):
			v.Why = "The compose file and env are recorded once the deploy has read them."
		default:
			v.Why = "This deploy did not record its compose file and env: it failed before reading them, or ran on an older Dockup or agent."
		}
		writeJSON(w, 200, v)
		return
	}
	cur, ok1 := h.db.Snapshot(b.Config.Compose)
	ce, ok2 := h.loadEnvSnapshot(b.Config.Env)
	if !ok1 || !ok2 {
		v.Why = "The recorded compose file and env of this deploy are no longer kept."
		writeJSON(w, 200, v)
		return
	}
	v.Available, v.Build = true, side(b)
	prev, found := h.db.PrevConfigBuild(b)
	var old []byte
	var oe envSnapshot
	if found {
		var okc, oke bool
		old, okc = h.db.Snapshot(prev.Config.Compose)
		oe, oke = h.loadEnvSnapshot(prev.Config.Env)
		found = okc && oke
	}
	if !found {
		v.Text = string(cur)
		for _, e := range ce.Env {
			x := envVarView{Key: e.Key, From: e.From, Masked: e.Masked}
			if v.Values && !e.Masked {
				x.Value = e.Value
			}
			v.Vars = append(v.Vars, x)
		}
		writeJSON(w, 200, v)
		return
	}
	v.Base = side(prev)
	v.FileMoved = prev.Config.File != b.Config.File
	d := textdiff.Diff(string(old), string(cur), 3)
	v.Compose = &d
	v.Env, v.EnvSame = envDiff(oe.Env, ce.Env, v.Values)
	if !slices.Equal(oe.Profiles, ce.Profiles) {
		v.Profiles = [2][]string{oe.Profiles, ce.Profiles}
	}
	if b.Changes != nil && (b.Changes.SinceBuild == 0 || b.Changes.SinceBuild == prev.Number) {
		v.Changes = b.Changes
	}
	writeJSON(w, 200, v)
}

// envDiff lists the variables that differ between two snapshots (sorted by
// key) and counts the ones that stayed the same.
func envDiff(old, cur []runner.EnvVar, values bool) ([]envChange, int) {
	out := []envChange{}
	same := 0
	om := map[string]runner.EnvVar{}
	for _, e := range old {
		om[e.Key] = e
	}
	show := func(e runner.EnvVar) string {
		if !values || e.Masked {
			return ""
		}
		return e.Value
	}
	for _, e := range cur {
		o, had := om[e.Key]
		delete(om, e.Key)
		switch {
		case !had:
			out = append(out, envChange{Key: e.Key, Change: "added", New: show(e), From: e.From, Masked: e.Masked})
		case o.Value != e.Value || o.Masked != e.Masked:
			out = append(out, envChange{Key: e.Key, Change: "changed", Old: show(o), New: show(e), From: e.From, Masked: e.Masked || o.Masked})
		default:
			same++
		}
	}
	for _, o := range om {
		out = append(out, envChange{Key: o.Key, Change: "removed", Old: show(o), From: o.From, Masked: o.Masked})
	}
	slices.SortFunc(out, func(a, b envChange) int { return strings.Compare(a.Key, b.Key) })
	return out, same
}
