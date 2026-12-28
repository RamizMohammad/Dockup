package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/RamizMohammad/dockup/internal/repocfg"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// Project templates: the project form as one file (dockup.yml with a
// project: section) to download, fill in on your own machine and upload,
// or to keep as .dockup/dockup.yml in the repository and load from there.
// Uploading never saves anything: it fills in the project form, shows what
// changes, and the admin saves as usual, through every check a save runs.
// See docs/config-templates.md.

type tplRequest struct {
	Project string        `json:"project"` // the project being edited, "" for a new one
	Form    *projectInput `json:"form"`    // the form as it is now, unsaved changes included
	Env     *string       `json:"env"`     // the form's env text when it was opened in the editor
	Blank   bool          `json:"blank"`   // template: every key empty
	Text    string        `json:"text"`    // import: the file
	Git     bool          `json:"git"`     // import: read .dockup/dockup.yml from the form's repository
}

type tplChange struct {
	Key  string `json:"key"`
	From string `json:"from"`
	To   string `json:"to"`
}

// tplAccess: a new project needs a hub admin (who may create projects); an
// existing one an admin of that project.
func tplAccess(u *store.User, pid string) (int, string) {
	if pid == "" {
		if u.Limited || roleRank[u.Role] < roleRank["admin"] {
			return 403, "only hub admins can add projects"
		}
		return 0, ""
	}
	return projectGate(u, pid, "admin")
}

type envPair struct{ k, v string }

func parseEnvText(text string) []envPair {
	var out []envPair
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		k, v, _ := strings.Cut(t, "=")
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, envPair{k, v})
		}
	}
	return out
}

func envTextOf(ps []envPair) string {
	lines := make([]string, len(ps))
	for i, p := range ps {
		lines[i] = p.k + "=" + p.v
	}
	return strings.Join(lines, "\n")
}

func envNamesOf(ps []envPair) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.k
	}
	return out
}

func splitComma(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// inputOf is a saved project as the form holds it.
func inputOf(p *store.Project) projectInput {
	ar := !p.NoAutoRollback
	after := append([]string{}, p.After...)
	in := projectInput{Name: p.Name, Desc: p.Desc, Folder: p.Folder, ServerID: p.ServerID, Source: p.Source, EnvFile: p.EnvFile,
		Files: p.Files, Params: p.Params, Profiles: p.Profiles, PreCmd: p.PreCmd, PostCmd: p.PostCmd, HealthURL: p.HealthURL,
		HealthSecs: p.HealthSecs, Cron: p.Cron, PollSCM: p.PollSCM, NotifyURLs: p.NotifyURLs, NotifyOn: p.NotifyOn, Keep: p.Keep,
		NoCache: p.NoCache, Pull: p.Pull, Disabled: p.Disabled, Scale: p.Scale, Dockerfile: p.Dockerfile, Registries: p.Registries,
		HookSecrets: p.HookSecrets, RequireApproval: p.RequireApproval, SelfApprove: p.SelfApprove, ApprovalHours: p.ApprovalHours,
		AutoRollback: &ar, TimeoutMins: p.TimeoutMins, After: &after, Triggers: p.Triggers, RepoConfig: p.RepoConfig}
	for _, a := range p.Alerts {
		in.Alerts = append(in.Alerts, alertInput{a})
	}
	return in
}

// valuesOf is the form as the template writes it: servers, credentials and
// projects by name, env by name only.
func (h *Hub) valuesOf(s *store.State, in *projectInput, envNames []string) *repocfg.Values {
	credName := func(id string) string {
		if c := credByID(s, id); c != nil {
			return c.Name
		}
		return ""
	}
	v := &repocfg.Values{Compose: in.Source.ComposeFile, Profiles: splitComma(in.Profiles), Triggers: in.Triggers,
		HealthURL: in.HealthURL, HealthTimeout: in.HealthSecs, PreHook: in.PreCmd, PostHook: in.PostCmd, Pull: in.Pull, NoCache: in.NoCache,
		Timeout: in.TimeoutMins, Rollback: in.AutoRollback == nil || *in.AutoRollback,
		Name: in.Name, Desc: in.Desc, Folder: in.Folder, Kind: in.Source.Kind, Repo: in.Source.Repo, Branch: in.Source.Branch,
		GitHubApp: in.Source.Installation != 0, CheckoutDir: in.Source.CheckoutDir, Path: in.Source.Path, EnvFile: in.EnvFile, EnvNames: envNames,
		Cron: in.Cron, PollSCM: in.PollSCM, Keep: in.Keep, Disabled: in.Disabled,
		Approval: in.RequireApproval, SelfApprove: in.SelfApprove, ApprovalHours: in.ApprovalHours}
	if sv := h.serverByID(s, in.ServerID); sv != nil {
		v.Server = sv.Name
	}
	if in.Source.Installation == 0 {
		v.Credential = credName(in.Source.CredentialID)
	}
	if d := in.Dockerfile; d != nil {
		v.Dockerfile = &repocfg.Dockerfile{Enabled: &d.Enabled, Context: &d.Context, Dockerfile: &d.Dockerfile, Service: &d.Service,
			Port: &d.Port, Publish: &d.Publish, Restart: &d.Restart}
	}
	for _, f := range in.Files {
		v.Files = append(v.Files, repocfg.FileCopy{Src: f.Src, Dest: f.Dest})
	}
	for _, p := range in.Params {
		v.Params = append(v.Params, repocfg.Param{Name: p.Name, Default: p.Default, Choices: splitComma(p.Choices), Secret: p.Secret, Help: p.Help})
	}
	for _, id := range in.Registries {
		v.Registries = append(v.Registries, credName(id))
	}
	for _, x := range in.HookSecrets {
		v.HookSecrets = append(v.HookSecrets, repocfg.HookSecret{Name: x.Name, Credential: credName(x.CredentialID)})
	}
	if in.After != nil {
		for _, id := range *in.After {
			if p := h.projectByID(s, id); p != nil {
				v.After = append(v.After, p.Name)
			}
		}
	}
	if rc := in.RepoConfig; rc != nil {
		v.DockupFile, v.DockupHooks = rc.Enabled, rc.Hooks
	}
	if sc := in.Scale; sc != nil {
		v.Balancer = &repocfg.Balancer{Enabled: &sc.Enabled, Service: &sc.Service, Port: &sc.Port, Publish: &sc.Publish, Max: &sc.Max, CPUUp: &sc.CPUUp, CPUDown: &sc.CPUDown}
	}
	for _, a := range in.Alerts {
		en := a.Enabled
		x := repocfg.Alert{Kind: a.Kind, Name: a.Name, Enabled: &en, Events: append(repocfg.List{}, a.Events...)}
		for _, id := range a.CredIDs {
			x.Credentials = append(x.Credentials, credName(id))
		}
		v.Alerts = append(v.Alerts, x)
	}
	return v
}

// currentEnv is the env the form holds: its own text when the editor opened
// it, otherwise the one saved with the project.
func (h *Hub) currentEnv(req *tplRequest) ([]envPair, error) {
	if req.Env != nil {
		return parseEnvText(*req.Env), nil
	}
	if req.Project == "" {
		return nil, nil
	}
	var enc string
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, req.Project); p != nil {
			enc = p.EnvEnc
		}
	})
	if enc == "" {
		return nil, nil
	}
	v, err := h.db.Open(enc)
	if err != nil {
		return nil, errors.New("the saved env cannot be decrypted (secret key changed?)")
	}
	return parseEnvText(v), nil
}

func tplFileName(name string) string {
	base := strings.Trim(runner.ComposeName(name), "-_.")
	if base == "" {
		return "dockup.yml"
	}
	return base + ".dockup.yml"
}

// POST /api/projects/template: the template, blank or filled from the form.
func (h *Hub) projectTemplate(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req tplRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, 400, "bad request")
		return
	}
	if code, msg := tplAccess(u, req.Project); code != 0 && !(req.Blank && req.Project == "") {
		fail(w, code, msg)
		return
	}
	if req.Blank {
		text, fields := repocfg.Render(&repocfg.Values{Blank: true})
		writeJSON(w, 200, map[string]any{"name": "dockup.yml", "text": string(text), "fields": fields})
		return
	}
	if req.Form == nil {
		fail(w, 400, "the form is missing")
		return
	}
	env, err := h.currentEnv(&req)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	var v *repocfg.Values
	h.db.View(func(s *store.State) { v = h.valuesOf(s, req.Form, envNamesOf(env)) })
	text, fields := repocfg.Render(v)
	writeJSON(w, 200, map[string]any{"name": tplFileName(req.Form.Name), "text": string(text), "fields": fields})
}

// GET /api/projects/{id}/template: the saved project as a template; with
// ?download=1 as a file.
func (h *Hub) savedTemplate(w http.ResponseWriter, r *http.Request, u *store.User) {
	req := tplRequest{Project: r.PathValue("id")}
	var v *repocfg.Values
	var name string
	ok := false
	h.db.View(func(s *store.State) {
		p := h.projectByID(s, req.Project)
		if p == nil {
			return
		}
		ok, name = true, p.Name
		in := inputOf(p)
		req.Form = &in
	})
	if !ok {
		fail(w, 404, "not found")
		return
	}
	env, err := h.currentEnv(&req)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	h.db.View(func(s *store.State) { v = h.valuesOf(s, req.Form, envNamesOf(env)) })
	text, fields := repocfg.Render(v)
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+tplFileName(name)+`"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(text)
		return
	}
	writeJSON(w, 200, map[string]any{"name": tplFileName(name), "text": string(text), "fields": fields})
}

// POST /api/projects/import: fills the form from an uploaded file, or from
// .dockup/dockup.yml in the form's repository. Nothing is saved: the answer
// is the filled-in form and what changed, for the admin to check and save.
func (h *Hub) importTemplate(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req tplRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, 400, "bad request (the file may be larger than 1 MB)")
		return
	}
	if code, msg := tplAccess(u, req.Project); code != 0 {
		fail(w, code, msg)
		return
	}
	if req.Form == nil {
		fail(w, 400, "the form is missing")
		return
	}
	out := map[string]any{}
	if req.Git {
		src := req.Form.Source
		if src.Kind != "git" || strings.TrimSpace(src.Repo) == "" {
			fail(w, 400, "choose a git repository under Source first: the file is read from it")
			return
		}
		if !reRepo.MatchString(src.Repo) {
			fail(w, 400, "repo must be an https://, ssh:// or git@ URL")
			return
		}
		if src.Branch == "" {
			src.Branch = "main"
		}
		if !reBranch.MatchString(src.Branch) || strings.HasPrefix(src.Branch, "-") {
			fail(w, 400, "invalid branch name")
			return
		}
		var rerr error
		h.db.View(func(s *store.State) {
			if !u.Limited {
				return
			}
			lr := reachOf(s, u)
			if src.CredentialID != "" && src.Installation == 0 && !lr.creds[src.CredentialID] {
				rerr = errors.New("you can only use the credentials your projects already use")
			}
			if src.Installation != 0 && !lr.installs[src.Installation] {
				rerr = errors.New("you can only use the GitHub App installations your projects already use")
			}
		})
		if rerr != nil {
			fail(w, 403, rerr.Error())
			return
		}
		if src.Installation != 0 {
			if err := h.validateGitHubSource(&src); err != nil {
				fail(w, 400, err.Error())
				return
			}
		}
		tok, ssh, err := h.sourceAuth(src)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		rf, err := h.local.FetchRepoFile(r.Context(), runner.Job{Repo: src.Repo, Branch: src.Branch, GitToken: tok, SSHKey: ssh})
		if err != nil {
			fail(w, 400, "could not read the repository: "+err.Error())
			return
		}
		if rf.Name == "" {
			fail(w, 404, "branch "+src.Branch+" has no "+repocfg.Names[0]+" (or dockup.yml at the top)")
			return
		}
		req.Text = rf.Text
		out["file"], out["commit"] = rf.Name, rf.Commit
	}
	if strings.TrimSpace(req.Text) == "" {
		fail(w, 400, "the file is empty")
		return
	}
	f, err := repocfg.Parse([]byte(req.Text))
	if err != nil {
		fail(w, 400, "the file has a mistake: "+err.Error())
		return
	}
	// the GitHub App installation for the file's repository is looked up
	// before the state is locked: it asks GitHub
	var installs []ghInstallation
	if p := f.Project; p != nil && p.Source != nil && p.Source.GitHubApp != nil && *p.Source.GitHubApp {
		a := h.ghApp()
		if a == nil {
			fail(w, 400, "project.source.github_app: connect the GitHub App first (System Settings)")
			return
		}
		if installs, err = h.listInstallations(a); err != nil {
			fail(w, 400, "project.source.github_app: cannot list the GitHub App installations: "+err.Error())
			return
		}
	}
	before := cloneInput(req.Form)
	after := cloneInput(req.Form)
	envBefore, err := h.currentEnv(&req)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	var envAfter []envPair
	var warn []string
	var changes []tplChange
	h.db.View(func(s *store.State) {
		envAfter, warn, err = h.applyFile(s, u, after, f, envBefore, req.Git, installs)
		if err != nil {
			return
		}
		changes = diffValues(h.valuesOf(s, before, envNamesOf(envBefore)), h.valuesOf(s, after, envNamesOf(envAfter)))
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if f.Project != nil && f.Project.Env != nil {
		changes = append(changes, envChanges(envBefore, envAfter, f.Project.Env)...)
		out["env"] = envTextOf(envAfter)
	} else if req.Env != nil {
		out["env"] = *req.Env // the env being edited stays as it was
	}
	check := cloneInput(after)
	if err := validate(check); err != nil {
		warn = append(warn, "The form will not save yet: "+err.Error())
	}
	if changes == nil {
		changes = []tplChange{}
	}
	if warn == nil {
		warn = []string{}
	}
	out["form"], out["changes"], out["warnings"] = after, changes, warn
	h.audit(r, u.Login, "project.import", strings.TrimSpace(after.Name))
	writeJSON(w, 200, out)
}

func cloneInput(in *projectInput) *projectInput {
	var out projectInput
	b, _ := json.Marshal(in)
	json.Unmarshal(b, &out)
	return &out
}

// applyFile fills in the form from the file. Servers, credentials and
// projects are found by name among those the person may use.
func (h *Hub) applyFile(s *store.State, u *store.User, in *projectInput, f *repocfg.File, env []envPair, fromGit bool, installs []ghInstallation) ([]envPair, []string, error) {
	var warn []string
	var lr limitedReach
	if u.Limited {
		lr = reachOf(s, u)
	}
	vis := visible(u)
	credNamed := func(key, name string, ok func(*store.Credential) bool, what string) (string, error) {
		name = strings.TrimSpace(name)
		var hit []*store.Credential
		for _, c := range s.Credentials {
			if strings.EqualFold(c.Name, name) && ok(c) && (!u.Limited || lr.creds[c.ID]) {
				hit = append(hit, c)
			}
		}
		switch len(hit) {
		case 0:
			return "", fmt.Errorf("%s: no saved %s named %q (Credentials page)", key, what, name)
		case 1:
			return hit[0].ID, nil
		}
		for _, c := range hit { // an exact match settles a case-only clash
			if c.Name == name {
				return c.ID, nil
			}
		}
		return "", fmt.Errorf("%s: more than one %s is named %q: rename one", key, what, name)
	}

	// ---- deploy settings
	if f.Compose != nil {
		in.Source.ComposeFile = *f.Compose
	}
	if f.Profiles != nil {
		in.Profiles = strings.Join(*f.Profiles, ", ")
	}
	if f.Triggers != nil {
		in.Triggers = repocfg.Normalize(f.Triggers)
	}
	if hc := f.Health; hc != nil {
		if hc.URL != nil {
			in.HealthURL = *hc.URL
		}
		if hc.Timeout != nil {
			in.HealthSecs = *hc.Timeout
		}
	}
	if hk := f.Hooks; hk != nil {
		if hk.Pre != nil {
			in.PreCmd = *hk.Pre
		}
		if hk.Post != nil {
			in.PostCmd = *hk.Post
		}
		if fromGit && (hk.Pre != nil || hk.Post != nil) {
			warn = append(warn, "The pre and post deploy commands came from the repository and run on the server: read them before you save.")
		}
	}
	if b := f.Build; b != nil {
		if b.Pull != nil {
			in.Pull = *b.Pull
		}
		if b.NoCache != nil {
			in.NoCache = *b.NoCache
		}
	}
	if f.Timeout != nil {
		in.TimeoutMins = *f.Timeout
	}
	if f.Rollback != nil {
		v := *f.Rollback
		in.AutoRollback = &v
	}

	p := f.Project
	if p == nil {
		return env, warn, nil
	}
	if p.Name != nil {
		in.Name = *p.Name
	}
	if p.Description != nil {
		in.Desc = *p.Description
	}
	if p.Folder != nil {
		in.Folder = *p.Folder
	}
	if p.Server != nil {
		name := strings.TrimSpace(*p.Server)
		var hit []*store.Server
		for _, sv := range s.Servers {
			if strings.EqualFold(sv.Name, name) && (!u.Limited || lr.servers[sv.ID]) {
				hit = append(hit, sv)
			}
		}
		switch {
		case len(hit) == 0:
			return nil, nil, fmt.Errorf("project.server: no server named %q (Servers page)", name)
		case len(hit) > 1:
			return nil, nil, fmt.Errorf("project.server: more than one server is named %q: rename one", name)
		}
		in.ServerID = hit[0].ID
	}
	if sc := p.Source; sc != nil {
		if sc.Kind != nil {
			in.Source.Kind = strings.TrimSpace(*sc.Kind)
		}
		if sc.Repo != nil {
			in.Source.Repo = strings.TrimSpace(*sc.Repo)
		}
		if sc.Branch != nil {
			in.Source.Branch = strings.TrimSpace(*sc.Branch)
		}
		if sc.CheckoutDir != nil {
			in.Source.CheckoutDir = strings.TrimSpace(*sc.CheckoutDir)
		}
		if sc.Path != nil {
			in.Source.Path = strings.TrimSpace(*sc.Path)
		}
		if sc.Credential != nil {
			if strings.TrimSpace(*sc.Credential) == "" {
				in.Source.CredentialID = ""
			} else {
				id, err := credNamed("project.source.credential", *sc.Credential, func(c *store.Credential) bool { return gitKinds[c.Kind] }, "git credential")
				if err != nil {
					return nil, nil, err
				}
				in.Source.CredentialID, in.Source.Installation = id, 0
			}
		}
		if sc.GitHubApp != nil {
			if !*sc.GitHubApp {
				in.Source.Installation = 0
			} else {
				owner, _, ok := h.ghRepo(in.Source.Repo)
				if !ok {
					return nil, nil, fmt.Errorf("project.source.github_app: with the GitHub App the repository must be an %s/owner/name URL", h.ghWeb)
				}
				var inst int64
				for _, x := range installs {
					if strings.EqualFold(x.Account, owner) && !x.Suspended && (!u.Limited || lr.installs[x.ID]) {
						inst = x.ID
					}
				}
				if inst == 0 {
					return nil, nil, fmt.Errorf("project.source.github_app: the GitHub App is not installed on %s", owner)
				}
				in.Source.Installation, in.Source.CredentialID = inst, ""
			}
		}
	}
	if d := p.Dockerfile; d.Any() {
		if in.Dockerfile == nil {
			in.Dockerfile = &store.Dockerfile{}
		}
		x := in.Dockerfile
		if d.Enabled != nil {
			x.Enabled = *d.Enabled
		}
		if d.Context != nil {
			x.Context = *d.Context
		}
		if d.Dockerfile != nil {
			x.Dockerfile = *d.Dockerfile
		}
		if d.Service != nil {
			x.Service = *d.Service
		}
		if d.Port != nil {
			x.Port = *d.Port
		}
		if d.Publish != nil {
			x.Publish = *d.Publish
		}
		if d.Restart != nil {
			x.Restart = *d.Restart
		}
	}
	if p.EnvFile != nil {
		in.EnvFile = strings.TrimSpace(*p.EnvFile)
	}
	if p.Env != nil {
		old := map[string]string{}
		for _, e := range env {
			old[e.k] = e.v
		}
		var next []envPair
		dropped := false
		for _, e := range *p.Env {
			v, had := old[e.Name]
			if e.Set {
				if fromGit {
					if e.Value != "" {
						dropped = true
					}
				} else {
					v = e.Value
				}
			} else if !had {
				v = ""
			}
			next = append(next, envPair{e.Name, v})
		}
		if dropped {
			warn = append(warn, "Env values in a file from git are not used: secrets stay in Dockup. Only the names were taken; type the values in the Environment section.")
		}
		env = next
	}
	if p.Files != nil {
		in.Files = nil
		for _, x := range *p.Files {
			in.Files = append(in.Files, store.File{Src: strings.TrimSpace(x.Src), Dest: strings.TrimSpace(x.Dest)})
		}
	}
	if p.Params != nil {
		in.Params = nil
		for _, x := range *p.Params {
			in.Params = append(in.Params, store.Param{Name: strings.TrimSpace(x.Name), Default: x.Default, Choices: strings.Join(x.Choices, ", "), Secret: x.Secret, Help: x.Help})
		}
	}
	if sc := p.Schedule; sc != nil {
		if sc.Cron != nil {
			in.Cron = strings.TrimSpace(*sc.Cron)
		}
		if sc.PollSCM != nil {
			in.PollSCM = *sc.PollSCM
		}
	}
	if p.Keep != nil {
		in.Keep = *p.Keep
	}
	if p.Disabled != nil {
		in.Disabled = *p.Disabled
	}
	if p.Registries != nil {
		in.Registries = nil
		for _, n := range *p.Registries {
			id, err := credNamed("project.registries", n, func(c *store.Credential) bool { return c.Kind == "registry" }, "registry login")
			if err != nil {
				return nil, nil, err
			}
			in.Registries = append(in.Registries, id)
		}
	}
	if p.HookSecrets != nil {
		in.HookSecrets = nil
		for _, x := range *p.HookSecrets {
			id, err := credNamed("project.hook_secrets", x.Credential, func(c *store.Credential) bool { return c.Kind == "secret-text" }, "secret")
			if err != nil {
				return nil, nil, err
			}
			in.HookSecrets = append(in.HookSecrets, store.HookSecret{Name: strings.TrimSpace(x.Name), CredentialID: id})
		}
	}
	if a := p.Approvals; a != nil {
		if a.Required != nil {
			in.RequireApproval = *a.Required
		}
		if a.SelfApprove != nil {
			in.SelfApprove = *a.SelfApprove
		}
		if a.Hours != nil {
			in.ApprovalHours = *a.Hours
		}
	}
	if p.After != nil {
		ids := []string{}
		for _, n := range *p.After {
			var hit *store.Project
			for _, x := range s.Projects {
				if strings.EqualFold(x.Name, strings.TrimSpace(n)) && sees(vis, x.ID) {
					hit = x
				}
			}
			if hit == nil {
				return nil, nil, fmt.Errorf("project.after: no project named %q", n)
			}
			ids = append(ids, hit.ID)
		}
		in.After = &ids
	}
	if d := p.DockupFile; d.Any() {
		if in.RepoConfig == nil {
			in.RepoConfig = &store.RepoConfig{}
		}
		if d.Enabled != nil {
			in.RepoConfig.Enabled = *d.Enabled
		}
		if d.Hooks != nil {
			in.RepoConfig.Hooks = *d.Hooks
		}
	}
	if lb := p.LoadBalancer; lb.Any() {
		if in.Scale == nil {
			in.Scale = &store.Scale{Max: 3, CPUUp: 70, CPUDown: 20}
		}
		x := in.Scale
		if lb.Enabled != nil {
			x.Enabled = *lb.Enabled
		}
		if lb.Service != nil {
			x.Service = strings.TrimSpace(*lb.Service)
		}
		if lb.Port != nil {
			x.Port = *lb.Port
		}
		if lb.Publish != nil {
			x.Publish = *lb.Publish
		}
		if lb.Max != nil {
			x.Max = *lb.Max
		}
		if lb.CPUUp != nil {
			x.CPUUp = *lb.CPUUp
		}
		if lb.CPUDown != nil {
			x.CPUDown = *lb.CPUDown
		}
	}
	if p.Alerts != nil {
		prev := in.Alerts
		used := map[string]bool{}
		in.Alerts = nil
		for i, a := range *p.Alerts {
			x := store.Alert{Kind: a.Kind, Name: strings.TrimSpace(a.Name), Enabled: a.Enabled == nil || *a.Enabled, Events: append([]string{}, a.Events...)}
			// a channel of the same kind and name keeps its id
			for _, o := range prev {
				if o.Kind == x.Kind && strings.EqualFold(o.Name, x.Name) && o.ID != "" && !used[o.ID] {
					x.ID, used[o.ID] = o.ID, true
					break
				}
			}
			for _, n := range a.Credentials {
				kind := a.Kind
				id, err := credNamed(fmt.Sprintf("project.alerts[%d].credentials", i), n, func(c *store.Credential) bool { return c.Kind == kind }, kindLabel[kind]+" credential")
				if err != nil {
					return nil, nil, err
				}
				x.CredIDs = append(x.CredIDs, id)
			}
			in.Alerts = append(in.Alerts, alertInput{x})
		}
	}
	return env, warn, nil
}

// diffValues lists the template lines whose value changed.
func diffValues(a, b *repocfg.Values) []tplChange {
	_, fa := repocfg.Render(a)
	_, fb := repocfg.Render(b)
	old := map[string]string{}
	for _, x := range fa {
		if !x.Group {
			old[x.Key] = x.Value
		}
	}
	var out []tplChange
	for _, x := range fb {
		if x.Group || x.Key == "project.env" || strings.HasPrefix(x.Key, "project.env.") {
			continue
		}
		if from := old[x.Key]; from != x.Value {
			out = append(out, tplChange{Key: x.Key, From: shortVal(from), To: shortVal(x.Value)})
		}
	}
	return out
}

func shortVal(v string) string {
	v = strings.ReplaceAll(v, "\n", " ⏎ ")
	if r := []rune(v); len(r) > 90 {
		v = string(r[:90]) + "…"
	}
	return v
}

// envChanges says which env names were added or removed and which got a
// new value, never the values themselves.
func envChanges(before, after []envPair, file *repocfg.Env) []tplChange {
	old := map[string]string{}
	for _, e := range before {
		old[e.k] = e.v
	}
	now := map[string]bool{}
	var added, changed, removed []string
	for _, e := range after {
		now[e.k] = true
		v, had := old[e.k]
		switch {
		case !had:
			added = append(added, e.k)
		case v != e.v:
			changed = append(changed, e.k)
		}
	}
	for _, e := range before {
		if !now[e.k] {
			removed = append(removed, e.k)
		}
	}
	var out []tplChange
	add := func(what string, names []string) {
		if len(names) > 0 {
			out = append(out, tplChange{Key: "project.env", From: what, To: shortVal(strings.Join(names, ", "))})
		}
	}
	add("added", added)
	add("new value", changed)
	add("removed", removed)
	return out
}
