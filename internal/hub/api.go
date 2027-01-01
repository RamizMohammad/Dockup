package hub

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/cron"
	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

var (
	reRepo   = regexp.MustCompile(`^(https?://|ssh://|git://|git@)[^\s]+$`)
	reBranch = regexp.MustCompile(`^[A-Za-z0-9._/@+-]+$`)
	reCommit = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	reParam  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func (h *Hub) routes(m *http.ServeMux) {
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("GET /api/boot", h.handleBoot)
	m.HandleFunc("POST /api/setup", sameOrigin(h.handleSetup))
	m.HandleFunc("POST /api/restore", sameOrigin(h.handleRestore))
	m.HandleFunc("POST /api/login", sameOrigin(h.handleLogin))
	m.HandleFunc("POST /api/logout", sameOrigin(h.handleLogout))
	m.HandleFunc("POST /api/login/mfa", sameOrigin(h.handleMFA))
	m.HandleFunc("POST /api/login/mfa/cancel", sameOrigin(h.cancelMFA))
	m.HandleFunc("POST /api/login/forgot", sameOrigin(h.handleForgot))
	m.HandleFunc("POST /api/login/reset/check", sameOrigin(h.handleResetCheck))
	m.HandleFunc("POST /api/login/reset", sameOrigin(h.handleReset))
	m.HandleFunc("POST /api/login/passkey/options", sameOrigin(h.loginPasskeyOptions))
	m.HandleFunc("POST /api/login/passkey", sameOrigin(h.loginPasskey))
	m.HandleFunc("GET /auth/{provider}/login", h.oauthLogin)
	m.HandleFunc("GET /auth/{provider}/callback", h.oauthCallback)

	m.HandleFunc("GET /api/me", h.auth("viewer", h.me))
	m.HandleFunc("PUT /api/me/password", h.auth("viewer", h.changePassword))
	m.HandleFunc("GET /api/me/sessions", h.auth("viewer", h.listSessions))
	m.HandleFunc("DELETE /api/me/sessions/{id}", h.auth("viewer", h.revokeSession))
	m.HandleFunc("GET /api/me/session", h.auth("viewer", h.getSession))
	m.HandleFunc("POST /api/me/session", h.auth("viewer", h.keepSession))
	m.HandleFunc("POST /api/me/totp/setup", h.auth("viewer", h.totpSetup))
	m.HandleFunc("POST /api/me/totp", h.auth("viewer", h.totpEnable))
	m.HandleFunc("POST /api/me/totp/disable", h.auth("viewer", h.totpDisable))
	m.HandleFunc("POST /api/me/totp/recovery", h.auth("viewer", h.totpRecovery))
	m.HandleFunc("GET /api/me/reset-via", h.auth("viewer", h.getResetVia))
	m.HandleFunc("PUT /api/me/reset-via", h.auth("viewer", h.setResetVia))
	m.HandleFunc("POST /api/me/reset-via/test", h.auth("viewer", h.testResetVia))
	m.HandleFunc("GET /api/me/passkeys", h.auth("viewer", h.listPasskeys))
	m.HandleFunc("POST /api/me/passkeys/options", h.auth("viewer", h.passkeyOptions))
	m.HandleFunc("POST /api/me/passkeys", h.auth("viewer", h.passkeyCreate))
	m.HandleFunc("PUT /api/me/passkeys/{id}", h.auth("viewer", h.renamePasskey))
	m.HandleFunc("DELETE /api/me/passkeys/{id}", h.auth("viewer", h.deletePasskey))
	m.HandleFunc("GET /api/cron/preview", h.auth("viewer", h.cronPreview))
	m.HandleFunc("GET /api/onboarding", h.auth("admin", h.onboarding))
	m.HandleFunc("PUT /api/onboarding", h.auth("admin", h.setOnboarding))
	m.HandleFunc("POST /api/onboarding/sample", h.auth("admin", h.createSample))
	m.HandleFunc("GET /api/dashboard", h.auth("viewer", h.dashboard))
	m.HandleFunc("GET /api/servers", h.auth("viewer", h.listServers))
	m.HandleFunc("POST /api/servers", h.auth("admin", h.createServer))
	m.HandleFunc("POST /api/servers/{id}/rotate", h.auth("admin", h.rotateServer))
	m.HandleFunc("POST /api/servers/{id}/update", h.auth("admin", h.updateServer))
	m.HandleFunc("DELETE /api/servers/{id}", h.auth("admin", h.deleteServer))
	m.HandleFunc("POST /api/servers/{id}/files", h.auth("admin", h.saveServerFiles))
	m.HandleFunc("POST /api/servers/{id}/files/restore", h.auth("admin", h.restoreServerFiles))
	m.HandleFunc("POST /api/servers/{id}/redeploy", h.auth("operator", h.redeployServer))
	m.HandleFunc("GET /api/servers/{id}/stacks", h.auth("admin", h.listStacks))
	m.HandleFunc("POST /api/servers/{id}/stacks/adopt", h.auth("admin", h.adoptStack))
	m.HandleFunc("POST /api/servers/{id}/moved/dismiss", h.auth("admin", h.dismissMoved))
	m.HandleFunc("PUT /api/servers/{id}/slots", h.auth("admin", h.setServerSlots))
	m.HandleFunc("PUT /api/servers/{id}/watch", h.auth("admin", h.setServerWatch))
	m.HandleFunc("GET /api/credentials", h.authProjectAdmin(h.listCreds))
	m.HandleFunc("POST /api/credentials", h.auth("admin", h.createCred))
	m.HandleFunc("PUT /api/credentials/{id}", h.auth("admin", h.updateCred))
	m.HandleFunc("DELETE /api/credentials/{id}", h.auth("admin", h.deleteCred))
	m.HandleFunc("POST /api/credentials/test", h.auth("admin", h.testCred))
	m.HandleFunc("POST /api/credentials/probe", h.auth("admin", h.probeStorage))
	m.HandleFunc("POST /api/credentials/registry-check", h.auth("admin", h.checkRegistry))
	m.HandleFunc("GET /api/syncs", h.auth("viewer", h.listSyncs))
	m.HandleFunc("POST /api/syncs", h.auth("admin", h.saveSync))
	m.HandleFunc("POST /api/syncs/check", h.auth("admin", h.checkSync))
	m.HandleFunc("POST /api/syncs/alerts/test", h.auth("admin", h.testSyncAlert))
	m.HandleFunc("GET /api/syncs/{id}", h.auth("viewer", h.getSync))
	m.HandleFunc("PUT /api/syncs/{id}", h.auth("admin", h.saveSync))
	m.HandleFunc("DELETE /api/syncs/{id}", h.auth("admin", h.deleteSync))
	m.HandleFunc("POST /api/syncs/{id}/run", h.auth("operator", h.runSyncNow))
	m.HandleFunc("POST /api/syncs/{id}/cancel", h.auth("operator", h.cancelSync))
	m.HandleFunc("GET /api/syncs/{id}/runs/{run}/log", h.auth("viewer", h.syncLog))

	m.HandleFunc("GET /api/projects", h.auth("viewer", h.listProjects))
	m.HandleFunc("POST /api/projects", h.auth("admin", h.saveProject))
	m.HandleFunc("POST /api/projects/check", h.authProjectAdmin(h.checkProject))
	m.HandleFunc("POST /api/projects/alerts/test", h.authProjectAdmin(h.testAlert))
	m.HandleFunc("POST /api/projects/template", h.authProjectAdmin(h.projectTemplate))
	m.HandleFunc("POST /api/projects/import", h.authProjectAdmin(h.importTemplate))
	m.HandleFunc("GET /api/projects/{id}", h.authProject("viewer", h.getProject))
	m.HandleFunc("PUT /api/projects/{id}", h.authProject("admin", h.saveProject))
	m.HandleFunc("DELETE /api/projects/{id}", h.authProject("admin", h.deleteProject))
	m.HandleFunc("GET /api/projects/{id}/env", h.authProject("admin", h.getEnv))
	m.HandleFunc("GET /api/projects/{id}/template", h.authProject("admin", h.savedTemplate))
	m.HandleFunc("POST /api/projects/{id}/builds", h.authProject("operator", h.triggerBuild))
	m.HandleFunc("GET /api/projects/{id}/branches", h.authProject("admin", h.listBranches))
	m.HandleFunc("PUT /api/projects/{id}/section", h.authProject("operator", h.setProjectSection))
	m.HandleFunc("GET /api/projects/{id}/logo", h.authProject("viewer", h.getLogo))
	m.HandleFunc("PUT /api/projects/{id}/logo", h.authProject("admin", h.putLogo))
	m.HandleFunc("DELETE /api/projects/{id}/logo", h.authProject("admin", h.deleteLogo))
	m.HandleFunc("GET /api/projects/{id}/previews", h.authProject("viewer", h.listPreviews))
	m.HandleFunc("PUT /api/projects/{id}/previews", h.authProject("admin", h.savePreviews))
	m.HandleFunc("GET /api/projects/{id}/previews/env", h.authProject("admin", h.getPreviewEnv))
	m.HandleFunc("POST /api/projects/{id}/previews/{pr}/deploy", h.authProject("operator", h.redeployPreview))
	m.HandleFunc("DELETE /api/projects/{id}/previews/{pr}", h.authProject("operator", h.deletePreview))
	m.HandleFunc("GET /api/drafts", h.auth("admin", h.listDrafts))
	m.HandleFunc("GET /api/drafts/{id}", h.auth("admin", h.getDraft))
	m.HandleFunc("PUT /api/drafts/{id}", h.auth("admin", h.saveDraft))
	m.HandleFunc("DELETE /api/drafts/{id}", h.auth("admin", h.deleteDraft))
	m.HandleFunc("POST /api/sections", h.auth("operator", h.createSection))
	m.HandleFunc("PUT /api/sections/order", h.auth("operator", h.orderSections))
	m.HandleFunc("PUT /api/sections/{id}", h.auth("operator", h.updateSection))
	m.HandleFunc("DELETE /api/sections/{id}", h.auth("operator", h.deleteSection))
	m.HandleFunc("GET /api/builds", h.auth("viewer", h.listBuilds))
	m.HandleFunc("GET /api/builds/{id}", h.authBuild("viewer", h.getBuild))
	m.HandleFunc("GET /api/builds/{id}/log", h.authBuild("viewer", h.buildLog))
	m.HandleFunc("GET /api/builds/{id}/config", h.authBuild("viewer", h.buildConfig))
	m.HandleFunc("GET /api/builds/{id}/stream", h.authBuild("viewer", h.buildStream))
	m.HandleFunc("POST /api/builds/{id}/cancel", h.authBuild("operator", h.cancel))
	m.HandleFunc("POST /api/builds/{id}/approve", h.authBuild("admin", h.approveBuild))
	m.HandleFunc("POST /api/builds/{id}/reject", h.authBuild("admin", h.rejectBuild))
	m.HandleFunc("GET /api/approvals", h.auth("viewer", h.listApprovals))
	m.HandleFunc("POST /hooks/{id}", h.webhook)
	m.HandleFunc("POST /hooks/github", h.githubHook)
	m.HandleFunc("POST /hooks/sync/{id}", h.syncHook)

	m.HandleFunc("GET /api/github", h.authProjectAdmin(h.githubStatus))
	m.HandleFunc("POST /api/github/manifest", h.auth("admin", h.githubManifest))
	m.HandleFunc("DELETE /api/github", h.auth("admin", h.githubDisconnect))
	m.HandleFunc("GET /api/github/installations/{id}/repos", h.authProjectAdmin(h.githubRepos))
	m.HandleFunc("GET /github/manifest/callback", h.githubManifestCallback)
	m.HandleFunc("GET /github/setup", h.githubSetup)

	m.HandleFunc("GET /api/users", h.auth("admin", h.listUsers))
	m.HandleFunc("POST /api/users", h.auth("admin", h.createUser))
	m.HandleFunc("PUT /api/users/{id}", h.auth("admin", h.updateUser))
	m.HandleFunc("DELETE /api/users/{id}", h.auth("admin", h.deleteUser))
	m.HandleFunc("POST /api/users/{id}/security", h.auth("admin", h.resetSecurity))
	m.HandleFunc("GET /api/tokens", h.auth("viewer", h.listTokens))
	m.HandleFunc("POST /api/tokens", h.auth("viewer", h.createToken))
	m.HandleFunc("DELETE /api/tokens/{id}", h.auth("viewer", h.deleteToken))
	m.HandleFunc("GET /api/settings", h.auth("admin", h.getSettings))
	m.HandleFunc("PUT /api/settings", h.auth("admin", h.putSettings))
	m.HandleFunc("GET /api/settings/agents", h.auth("viewer", h.getAgentSettings))
	m.HandleFunc("PUT /api/settings/agents", h.auth("admin", h.putAgentSettings))
	m.HandleFunc("GET /api/audit", h.auth("admin", h.listAudit))
	m.HandleFunc("GET /api/backup", h.auth("admin", h.backupInfo))
	m.HandleFunc("POST /api/backup", h.auth("admin", h.createBackup))
	m.HandleFunc("GET /api/backup/file/{id}", h.auth("admin", h.backupFile))
	m.HandleFunc("POST /api/move/start", h.auth("admin", h.moveStart))
	m.HandleFunc("POST /api/move/cancel", h.auth("admin", h.moveCancel))
	m.HandleFunc("POST /api/move/agents", h.auth("admin", h.moveAgents))
	m.HandleFunc("GET /api/move", h.auth("admin", h.moveStatus))
	m.HandleFunc("POST /api/move/finish", h.auth("admin", h.moveFinish))
	m.HandleFunc("POST /api/move/github-hook", h.auth("admin", h.moveGitHubHook))
	m.HandleFunc("GET /api/instance/proof", h.handleProof)

	m.HandleFunc("GET /api/agent/stream", h.agentStream)
	m.HandleFunc("POST /api/agent/ping", h.agentPing)
	m.HandleFunc("POST /api/agent/log", h.agentLog)
	m.HandleFunc("POST /api/agent/done", h.agentDone)
	m.HandleFunc("POST /api/agent/update", h.agentUpdateReport)
	m.HandleFunc("POST /api/agent/files/{id}", h.agentFiles)
	m.HandleFunc("POST /api/agent/stacks/{id}", h.agentStacks)
	m.HandleFunc("GET /api/agent/serverfiles", h.agentServerFiles)
	m.HandleFunc("POST /api/agent/serverfiles/report", h.agentServerFilesReport)

	m.Handle("/", h.static())
}

func (h *Hub) static() http.Handler {
	fsrv := http.FileServerFS(h.cfg.WebFS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			fail(w, 404, "not found")
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(h.cfg.WebFS, p); err != nil {
			r.URL.Path = "/"
		}
		// fonts and brand images never change within a version; the app shell
		// is revalidated on every load so an upgrade shows up immediately
		if strings.HasPrefix(p, "fonts/") || strings.HasPrefix(p, "brand/") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fsrv.ServeHTTP(w, r)
	})
}

// ---------------- dashboard / servers ----------------

type serverView struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Local    bool      `json:"local"`
	Online   bool      `json:"online"`
	LastSeen time.Time `json:"lastSeen"`
	Hostname string    `json:"hostname"`
	OS       string    `json:"os"`
	Docker   string    `json:"docker"`
	Version  string    `json:"version"`
	Projects int       `json:"projects"`
	Running  []string  `json:"running"` // "project #N"
	Created  time.Time `json:"created"`

	Outdated   bool         `json:"outdated"`             // agent version differs from the hub's
	CanUpdate  bool         `json:"canUpdate"`            // the Update agent button works now
	UpdateNote string       `json:"updateNote,omitempty"` // why it doesn't
	UpdateCmd  string       `json:"updateCmd,omitempty"`  // manual command for agents too old to update
	Update     *agentUpdate `json:"update,omitempty"`     // latest update request and its progress
	AutoUpdate bool         `json:"autoUpdate"`           // the hub will update this agent by itself

	MovedFrom string       `json:"movedFrom,omitempty"` // hostname before the last machine change
	MovedAt   time.Time    `json:"movedAt,omitempty"`
	Files     time.Time    `json:"files,omitempty"`  // server files saved on the hub
	FilePaths int          `json:"filePaths"`        // paths of this server a backup collects
	Unpack    *unpackState `json:"unpack,omitempty"` // latest write-back of saved files

	Watch    *store.Watch  `json:"watch,omitempty"`    // offline alerts (nil = on, defaults)
	Outage   *store.Outage `json:"outage,omitempty"`   // open outage: offline past its grace period
	OldAgent bool          `json:"oldAgent,omitempty"` // its agent sends no container states (no service alerts)

	Slots    int `json:"slots"`    // builds that may run at once, 0 = no limit
	SlotWait int `json:"slotWait"` // queued builds waiting for a free slot
}

// serverViews lists the servers u may see: every server, or for a limited
// account the servers its projects run on, counting only those projects.
func (h *Hub) serverViews(u *store.User) []serverView {
	var out []serverView
	vis := visible(u)
	h.db.View(func(s *store.State) {
		for _, sv := range s.Servers {
			if vis != nil {
				mine := u.ServerRoleOn(sv.ID) != ""
				for _, p := range s.Projects {
					mine = mine || (p.ServerID == sv.ID && vis[p.ID])
				}
				if !mine {
					continue
				}
			}
			v := serverView{ID: sv.ID, Name: sv.Name, Local: sv.Local, LastSeen: sv.LastSeen, Hostname: sv.Hostname, OS: sv.OS,
				Docker: sv.Docker, Version: sv.Version, Created: sv.Created, Running: []string{}}
			v.MovedFrom, v.MovedAt, v.Files, v.FilePaths = sv.MovedFrom, sv.MovedAt, sv.Files, len(serverPaths(s, sv.ID))
			for _, p := range s.Projects {
				if p.ServerID == sv.ID && sees(vis, p.ID) {
					v.Projects++
				}
			}
			v.Slots = sv.Slots
			if sv.Watch != nil {
				c := *sv.Watch
				c.CredIDs = append([]string{}, sv.Watch.CredIDs...)
				v.Watch = &c
			}
			for _, o := range s.Outages {
				if o.Kind == "server" && o.ServerID == sv.ID && o.Until.IsZero() {
					c := *o
					v.Outage = &c
				}
			}
			for _, b := range s.Builds {
				if b.ServerID == sv.ID && b.Status == "queued" && b.Wait != "" && sees(vis, b.ProjectID) {
					v.SlotWait++
				}
				if b.ServerID == sv.ID && b.Status == "running" && b.Action != "poll" && sees(vis, b.ProjectID) {
					if p := h.projectByID(s, b.ProjectID); p != nil {
						v.Running = append(v.Running, fmt.Sprintf("%s #%d", p.Name, b.Number))
					}
				}
			}
			out = append(out, v)
		}
	})
	auto := h.autoUpdateOn()
	for i := range out {
		h.mu.Lock()
		out[i].Online = out[i].Local || h.agents[out[i].ID] != nil
		if u := h.unpacks[out[i].ID]; u != nil {
			c := *u
			out[i].Unpack = &c
		}
		h.mu.Unlock()
		h.updateView(&out[i])
		out[i].AutoUpdate = out[i].AutoUpdate && auto
		out[i].OldAgent = h.svcWatchNote(out[i].ID, out[i].Local) != ""
	}
	return out
}

type buildView struct {
	store.Build
	Project string `json:"project"`
	Server  string `json:"server"`
}

func (h *Hub) buildViews(s *store.State, bs []*store.Build) []buildView {
	pn, sn := map[string]string{}, map[string]string{}
	secret := map[string]bool{} // projectID/param
	for _, p := range s.Projects {
		pn[p.ID] = p.Name
		for _, d := range p.Params {
			if d.Secret {
				secret[p.ID+"/"+d.Name] = true
			}
		}
	}
	for _, v := range s.Servers {
		sn[v.ID] = v.Name
	}
	out := []buildView{}
	for _, b := range bs {
		if b.Action == "poll" && b.Status != "failed" {
			continue
		}
		v := buildView{publicBuild(b), pn[b.ProjectID], sn[b.ServerID]}
		v.Build.Params = maskParams(b.ProjectID, b.Params, secret)
		out = append(out, v)
	}
	return out
}

// publicBuild is a copy of b that is safe to send to any signed-in user.
func publicBuild(b *store.Build) store.Build {
	c := *b
	c.SecretEnc = ""
	if b.Approval != nil { // a copy: the stored one may change under the caller
		a := *b.Approval
		c.Approval = &a
	}
	return c
}

// secretParams returns the names of a project's secret parameters, keyed
// projectID/name as maskParams expects.
func secretParams(p *store.Project) map[string]bool {
	out := map[string]bool{}
	for _, d := range p.Params {
		if d.Secret {
			out[p.ID+"/"+d.Name] = true
		}
	}
	return out
}

func maskParams(pid string, in map[string]string, secret map[string]bool) map[string]string {
	if len(in) == 0 {
		return in
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if secret[pid+"/"+k] {
			v = "****"
		}
		out[k] = v
	}
	return out
}

// redactURL removes credentials embedded in a repository URL.
func redactURL(v string) string {
	u, err := url.Parse(v)
	if err != nil || u.User == nil {
		return v
	}
	u.User = nil
	return u.String()
}

func (h *Hub) dashboard(w http.ResponseWriter, r *http.Request, u *store.User) {
	servers := h.serverViews(u)
	vis := visible(u)
	type pv struct {
		ID, Name, Folder, ServerID, Server, Kind string
		Disabled                                 bool
		Last                                     *buildView
		Running                                  *buildView
		Cron                                     string
		Health                                   []string `json:"health"`
	}
	var projects []map[string]any
	var sections []store.Section
	var recent []buildView
	stats := map[string]int{"running": 0, "queued": 0, "awaiting": 0, "today": 0, "projects": 0, "servers": 0, "online": 0}
	var week []map[string]int
	var approvals []approvalView
	var skipped []skipView
	var outages []outageView
	// the last 7 days and each project's last deploy can be older than the
	// builds kept in memory: read them from the history first, outside the lock
	now := time.Now()
	day0 := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	lastWeek := h.db.Builds(store.BuildQuery{Visible: vis, Since: day0.AddDate(0, 0, -6), NoPolls: true})
	lastDeploy := h.db.LastDeploys()
	h.db.View(func(s *store.State) {
		for _, p := range s.Projects {
			if !sees(vis, p.ID) {
				continue
			}
			var last, run *store.Build
			var hist []string
			active := p.Created // last deploy, for the section it falls in
			if t := lastDeploy[p.ID]; t.After(active) {
				active = t
			}
			for _, b := range s.Builds {
				if b.ProjectID != p.ID || b.Action == "poll" || b.Preview != 0 {
					continue
				}
				if b.Action == "deploy" && b.Queued.After(active) {
					active = b.Queued
				}
				if b.Status == "running" || b.Status == "queued" || b.Status == "awaiting" {
					if run == nil || b.Number > run.Number {
						run = b
					}
				} else if last == nil || b.Number > last.Number {
					last = b
				}
			}
			var done []*store.Build
			for _, b := range s.Builds {
				if b.ProjectID == p.ID && b.Preview == 0 && b.Action != "poll" && (b.Status == "success" || b.Status == "failed") {
					done = append(done, b)
				}
			}
			sort.Slice(done, func(i, j int) bool { return done[i].Number > done[j].Number })
			for i := 0; i < len(done) && i < 12; i++ {
				hist = append([]string{done[i].Status}, hist...)
			}
			sv := h.serverByID(s, p.ServerID)
			src := p.Source.Path
			if p.Source.Kind == "git" {
				src = redactURL(p.Source.Repo) + " @ " + p.Source.Branch
			}
			trig := "manual"
			switch {
			case p.Cron != "" && p.PollSCM:
				trig = "scm"
			case p.Cron != "":
				trig = "cron"
			case p.Source.Kind == "git":
				trig = "hook"
			}
			m := map[string]any{"id": p.ID, "name": p.Name, "folder": p.Folder, "serverId": p.ServerID, "kind": p.Source.Kind,
				"disabled": p.Disabled, "cron": p.Cron, "history": hist, "source": src, "trigger": trig, "hasParams": len(p.Params) > 0, "noCache": p.NoCache,
				"logo": p.Logo}
			if len(p.After) > 0 {
				var after []string
				for _, a := range p.After {
					if sees(vis, a) {
						after = append(after, a)
					}
				}
				if len(after) > 0 {
					m["after"] = after // deploy chain: the projects this one deploys after
				}
			}
			if p.LiveBranch != "" && p.Source.Kind == "git" {
				m["liveBranch"] = p.LiveBranch // a one-off deploy of another branch is running
			}
			var down []string // services down past their grace period
			for _, o := range s.Outages {
				if o.Kind == "service" && o.ProjectID == p.ID && o.Until.IsZero() {
					down = append(down, o.Service)
				}
			}
			if len(down) > 0 {
				sort.Strings(down)
				m["down"] = down
			}
			m["section"], m["pinned"] = placeProject(s, p, active, time.Now())
			m["active"] = active
			if sv != nil {
				m["server"] = sv.Name
			}
			sec := secretParams(p)
			if last != nil {
				c := publicBuild(last)
				c.Params = maskParams(p.ID, c.Params, sec)
				m["last"] = c
			}
			if run != nil {
				c := publicBuild(run)
				c.Params = maskParams(p.ID, c.Params, sec)
				m["running"] = c
			}
			projects = append(projects, m)
		}
		var bs []*store.Build
		for _, b := range s.Builds {
			if sees(vis, b.ProjectID) {
				bs = append(bs, b)
			}
		}
		sort.Slice(bs, func(i, j int) bool { return bs[i].Queued.After(bs[j].Queued) })
		if len(bs) > 40 {
			bs = bs[:40]
		}
		recent = h.buildViews(s, bs)
		if len(recent) > 12 {
			recent = recent[:12]
		}
		// headline stats: deployments today, 7-day pass rate per day, queue
		days := make([]map[string]int, 7)
		for i := range days {
			days[i] = map[string]int{"success": 0, "failed": 0}
		}
		for _, b := range s.Builds { // every active build is in memory
			if b.Action == "poll" || !sees(vis, b.ProjectID) {
				continue
			}
			switch b.Status {
			case "running":
				stats["running"]++
			case "queued":
				stats["queued"]++
			case "awaiting":
				stats["awaiting"]++
			}
		}
		for _, b := range lastWeek {
			if !b.Queued.Before(day0) {
				stats["today"]++
			}
			if b.Status == "success" || b.Status == "failed" {
				f := b.Finished.In(now.Location())
				d := int(day0.Sub(time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, now.Location())).Hours()+1) / 24
				if d >= 0 && d < 7 {
					days[6-d][b.Status]++
				}
			}
		}
		stats["projects"] = len(projects)
		sections = sectionViews(s)
		week = days
		approvals = h.approvalViews(s, u)
		skipped = skipViews(s, vis, 10)
		outages = h.outageViews(s, u, 12)
	})
	if projects == nil {
		projects = []map[string]any{}
	}
	online := 0
	for _, sv := range servers {
		if sv.Online {
			online++
		}
	}
	stats["servers"], stats["online"] = len(servers), online
	writeJSON(w, 200, map[string]any{"servers": servers, "projects": projects, "sections": sections, "recent": recent, "stats": stats, "week": week, "approvals": approvals, "skipped": skipped, "outages": outages})
}

func (h *Hub) listServers(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, 200, h.serverViews(u))
}

func (h *Hub) createServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ Name string }
	if readJSON(r, &b) != nil || strings.TrimSpace(b.Name) == "" {
		fail(w, 400, "name required")
		return
	}
	tok := "dks_" + store.NewSecret(24)
	sv := &store.Server{ID: store.NewID(), Name: strings.TrimSpace(b.Name), TokenHash: store.Hash(tok), Created: time.Now()}
	h.db.Update(func(s *store.State) { s.Servers = append(s.Servers, sv) })
	h.audit(r, u.Login, "server.create", sv.Name)
	writeJSON(w, 200, map[string]any{"id": sv.ID, "name": sv.Name, "token": tok, "hub": h.baseURL(r)})
}

func (h *Hub) cronPreview(w http.ResponseWriter, r *http.Request, u *store.User) {
	sc, err := cron.Parse(r.URL.Query().Get("spec"))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"next": sc.Next(time.Now(), 3), "zone": time.Now().Format("MST -07:00")})
}

func (h *Hub) rotateServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, tok := r.PathValue("id"), "dks_"+store.NewSecret(24)
	ok := false
	h.db.Update(func(s *store.State) {
		if sv := h.serverByID(s, id); sv != nil && !sv.Local {
			sv.TokenHash, ok = store.Hash(tok), true
		}
	})
	if !ok {
		fail(w, 404, "server not found")
		return
	}
	h.mu.Lock()
	if ag := h.agents[id]; ag != nil {
		close(ag.quit)
		delete(h.agents, id)
	}
	h.mu.Unlock()
	h.audit(r, u.Login, "server.rotate", id)
	writeJSON(w, 200, map[string]any{"id": id, "token": tok, "hub": h.baseURL(r)})
}

func (h *Hub) deleteServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var err error
	h.db.Update(func(s *store.State) {
		sv := h.serverByID(s, id)
		switch {
		case sv == nil:
			err = errors.New("not found")
		case sv.Local:
			err = errors.New("the local server cannot be removed")
		default:
			for _, p := range s.Projects {
				if p.ServerID == id {
					err = errors.New("server still has projects")
					return
				}
			}
			out := s.Servers[:0]
			for _, x := range s.Servers {
				if x.ID != id {
					out = append(out, x)
				}
			}
			s.Servers = out
			dropServerAccess(s, id)
		}
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "server.delete", id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------------- credentials ----------------

func (h *Hub) listCreds(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []map[string]any{}
	h.db.View(func(s *store.State) {
		if u.Limited { // a project admin picks among what its projects use
			lr := reachOf(s, u)
			for _, c := range s.Credentials {
				if lr.creds[c.ID] {
					out = append(out, map[string]any{"id": c.ID, "name": c.Name, "kind": c.Kind, "hint": c.Hint, "notify": notifyView(c), "storage": c.Storage, "registry": c.Registry})
				}
			}
			return
		}
		for _, c := range s.Credentials {
			out = append(out, map[string]any{"id": c.ID, "name": c.Name, "kind": c.Kind, "created": c.Created, "hint": c.Hint,
				"used": c.Used, "usedBy": c.UsedBy, "projects": credUsers(s, c), "servers": regUsers(s, c), "notify": notifyView(c), "storage": c.Storage, "registry": c.Registry})
		}
	})
	writeJSON(w, 200, out)
}

// credUsers names the projects that check out with a credential or send
// alerts with it.
func credUsers(s *store.State, c *store.Credential) []string {
	var used []string
	for _, p := range s.Projects {
		hit := p.Source.CredentialID == c.ID || projectCredUse(p, c.ID)
		for _, a := range p.Alerts {
			for _, id := range a.CredIDs {
				hit = hit || id == c.ID
			}
		}
		if hit {
			used = append(used, p.Name)
		}
	}
	for _, sv := range s.Servers {
		if sv.Watch != nil {
			for _, id := range sv.Watch.CredIDs {
				if id == c.ID {
					used = append(used, "server "+sv.Name+" (offline alerts)")
					break
				}
			}
		}
	}
	return append(used, syncUsers(s, c)...)
}

var gitKinds = map[string]bool{"git-token": true, "ssh-key": true, "secret-text": true}

// fillCred checks the input and fills the kind specific part of c: the
// sealed secret, its hint and, for notification credentials, where it sends.
// For an update prev is the saved credential and an empty secret keeps it.
func (h *Hub) fillCred(b credInput, c, prev *store.Credential) error {
	c.Name = strings.TrimSpace(b.Name)
	if c.Name == "" || len(c.Name) > 60 {
		return errors.New("a name of up to 60 characters is required")
	}
	switch {
	case store.NotifyKinds[b.Kind]:
		a, sec, err := h.notifyCred(b, prev)
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(sec)
		c.Enc, c.Hint = h.db.Seal(string(raw)), alertHint(a, sec)
		c.Notify = &store.Notify{ChatIDs: a.ChatIDs, Channels: a.Channels, Email: a.Email}
	case store.StorageKinds[b.Kind]:
		return h.storageCred(b, c, prev)
	case b.Kind == "registry":
		return h.registryCred(b, c, prev)
	case b.Kind == "secret-text":
		return h.secretCred(b, c, prev)
	case b.Kind == "git-token" || b.Kind == "ssh-key":
		if b.Secret == "" && prev != nil {
			return nil
		}
		if b.Secret == "" {
			return errors.New("enter the secret")
		}
		if b.Kind == "ssh-key" && !strings.Contains(b.Secret, "PRIVATE KEY") {
			return errors.New("that does not look like a private key (expected -----BEGIN ... PRIVATE KEY-----)")
		}
		c.Enc, c.Hint = h.db.Seal(b.Secret), credHint(b.Kind, b.Secret)
	default:
		return errors.New("kind must be git-token, ssh-key, secret-text, registry, telegram, discord, slack, email, s3 or gdrive")
	}
	return nil
}

func nameTaken(s *store.State, id, kind, name string) bool {
	for _, c := range s.Credentials {
		if c.ID != id && c.Kind == kind && strings.EqualFold(c.Name, name) {
			return true
		}
	}
	return false
}

func (h *Hub) createCred(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b credInput
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	c := &store.Credential{ID: store.NewID(), Kind: b.Kind, Created: time.Now()}
	if err := h.fillCred(b, c, nil); err != nil {
		fail(w, 400, err.Error())
		return
	}
	var err error
	h.db.Update(func(s *store.State) {
		if nameTaken(s, "", c.Kind, c.Name) {
			err = fmt.Errorf("a credential named %s already exists", c.Name)
			return
		}
		s.Credentials = append(s.Credentials, c)
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "credential.create", c.Name)
	writeJSON(w, 200, map[string]string{"id": c.ID})
}

// updateCred renames a credential or replaces its secret. Notification
// credentials can change where they send too; keys nil keeps the saved ones.
func (h *Hub) updateCred(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var b credInput
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	var prev *store.Credential
	h.db.View(func(s *store.State) {
		if c := credByID(s, id); c != nil {
			cc := *c
			prev = &cc
		}
	})
	if prev == nil {
		fail(w, 404, "credential not found")
		return
	}
	b.Kind = prev.Kind // a credential keeps its kind
	next := *prev
	if err := h.fillCred(b, &next, prev); err != nil {
		fail(w, 400, err.Error())
		return
	}
	var err error
	h.db.Update(func(s *store.State) {
		c := credByID(s, id)
		if c == nil {
			err = errors.New("credential not found")
			return
		}
		if nameTaken(s, id, c.Kind, next.Name) {
			err = fmt.Errorf("a credential named %s already exists", next.Name)
			return
		}
		c.Name, c.Enc, c.Hint, c.Notify, c.Storage = next.Name, next.Enc, next.Hint, next.Notify, next.Storage
		c.Registry = next.Registry
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "credential.update", next.Name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// credHint is a non-secret identifier for a credential: a SHA-256 digest
// prefix of the secret, plus the token's well-known prefix (ghp_, glpat-).
func credHint(kind, secret string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(secret)))
	fp := "SHA256:" + hex.EncodeToString(sum[:])[:12]
	if kind == "git-token" {
		for _, p := range []string{"github_pat_", "ghp_", "gho_", "ghs_", "glpat-", "gldt-"} {
			if strings.HasPrefix(secret, p) {
				return p + "… " + fp
			}
		}
	}
	if kind == "ssh-key" {
		for _, t := range []string{"OPENSSH", "RSA", "EC", "DSA"} {
			if strings.Contains(secret, "BEGIN "+t+" PRIVATE KEY") {
				return strings.ToLower(t) + " " + fp
			}
		}
	}
	return fp
}

func (h *Hub) deleteCred(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var err error
	h.db.Update(func(s *store.State) {
		if c := credByID(s, id); c != nil {
			if used := credUsers(s, c); len(used) > 0 {
				err = errors.New("credential is used by " + strings.Join(used, ", "))
				return
			}
		}
		out := s.Credentials[:0]
		for _, c := range s.Credentials {
			if c.ID != id {
				out = append(out, c)
			}
		}
		s.Credentials = out
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "credential.delete", id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------------- projects ----------------

type projectView struct {
	store.Project
	EnvEnc     string `json:"-"`
	HasEnv     bool   `json:"hasEnv"`
	Webhook    string `json:"webhook,omitempty"`
	WebhookURL string `json:"webhookUrl,omitempty"`
	// ScaleStatus is what the autoscaler on the project's server last saw
	ScaleStatus *runner.ScaleStatus `json:"scaleStatus,omitempty"`
	// ComposeText is the compose file a Dockerfile-mode project deploys with
	ComposeText string `json:"composeText,omitempty"`
	// AfterHidden counts the projects this one deploys after that the
	// caller cannot see; they are left out of After and kept on save.
	AfterHidden int `json:"afterHidden,omitempty"`
	// Outages are the project's services that are down past their grace
	// period; WatchNote says why it gets no service alerts, if it does not.
	Outages   []store.Outage `json:"outages,omitempty"`
	WatchNote string         `json:"watchNote,omitempty"`
}

// view is what a user may see of a project. Only admins (who can edit it)
// get the hook commands, env file paths, notification webhooks (Slack URLs
// are secrets), secret parameter defaults and repository credentials.
func (h *Hub) view(p *store.Project, u *store.User, r *http.Request) projectView {
	v := projectView{Project: *p, HasEnv: p.EnvEnc != ""}
	v.Project.EnvEnc = ""
	v.Project.Webhook = ""
	v.Project.Params = append([]store.Param{}, p.Params...)
	admin := u.Can(p.ID, "admin")
	v.Project.Alerts = alertView(p.Alerts, admin)
	if u.Limited && len(p.After) > 0 {
		v.Project.After = nil
		for _, id := range p.After {
			if u.ProjectRole(id) != "" {
				v.Project.After = append(v.Project.After, id)
			} else {
				v.AfterHidden++
			}
		}
	}
	if p.Previews != nil {
		pc := *p.Previews
		pc.EnvEnc = "" // the sealed preview env never leaves the hub
		v.Project.Previews = &pc
	}
	if p.Scale != nil && p.Scale.Enabled {
		v.ScaleStatus = h.scaleStatus(p)
	}
	if dockerfileOn(p) && (admin || strings.TrimSpace(p.Dockerfile.Compose) == "") {
		v.ComposeText = dockerfileCompose(p)
	}
	if !admin && p.Dockerfile != nil && p.Dockerfile.Compose != "" {
		d := *p.Dockerfile
		d.Compose = "(hidden)"
		v.Project.Dockerfile = &d
	}
	if admin {
		v.Webhook = p.Webhook
		v.WebhookURL = h.baseURL(r) + "/hooks/" + p.ID
		return v
	}
	v.Project.Source.Repo = redactURL(p.Source.Repo)
	if p.RepoFile != nil { // dockup.yml can hold hook commands, which only admins see
		rf := *p.RepoFile
		rf.Text = ""
		v.Project.RepoFile = &rf
	}
	v.Project.PreCmd, v.Project.PostCmd, v.Project.EnvFile = redacted(p.PreCmd), redacted(p.PostCmd), redacted(p.EnvFile)
	v.Project.NotifyURLs = nil
	v.Project.Files = append([]store.File{}, p.Files...)
	for i := range v.Project.Files {
		v.Project.Files[i].Src = redacted(p.Files[i].Src)
	}
	for i := range v.Project.Params {
		if v.Project.Params[i].Secret {
			v.Project.Params[i].Default = ""
		}
	}
	return v
}

func redacted(v string) string {
	if v == "" {
		return ""
	}
	return "(hidden)"
}

func (h *Hub) listProjects(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []projectView{}
	vis := visible(u)
	h.db.View(func(s *store.State) {
		for _, p := range s.Projects {
			if sees(vis, p.ID) {
				out = append(out, h.view(p, u, r))
			}
		}
	})
	writeJSON(w, 200, out)
}

func (h *Hub) getProject(w http.ResponseWriter, r *http.Request, u *store.User) {
	var v *projectView
	local := false
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, r.PathValue("id")); p != nil {
			x := h.view(p, u, r)
			v = &x
			for _, o := range s.Outages {
				if o.Kind == "service" && o.ProjectID == p.ID && o.Until.IsZero() {
					v.Outages = append(v.Outages, *o)
				}
			}
			if sv := h.serverByID(s, p.ServerID); sv != nil {
				local = sv.Local
			}
		}
	})
	if v == nil {
		fail(w, 404, "not found")
		return
	}
	if !watchOff(v.Watch) {
		v.WatchNote = h.svcWatchNote(v.ServerID, local)
	}
	writeJSON(w, 200, v)
}

func (h *Hub) getEnv(w http.ResponseWriter, r *http.Request, u *store.User) {
	var enc string
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, r.PathValue("id")); p != nil {
			enc = p.EnvEnc
		}
	})
	v, err := h.db.Open(enc)
	if err != nil {
		fail(w, 500, "cannot decrypt")
		return
	}
	h.audit(r, u.Login, "project.env.read", r.PathValue("id"))
	writeJSON(w, 200, map[string]string{"env": v})
}

type projectInput struct {
	Name         string            `json:"name"`
	Desc         string            `json:"desc"`
	Folder       string            `json:"folder"`
	ServerID     string            `json:"serverId"`
	Source       store.Source      `json:"source"`
	EnvFile      string            `json:"envFile"`
	Files        []store.File      `json:"files"`
	Env          *string           `json:"env"`
	Params       []store.Param     `json:"params"`
	Profiles     string            `json:"profiles"`
	PreCmd       string            `json:"preCmd"`
	PostCmd      string            `json:"postCmd"`
	HealthURL    string            `json:"healthUrl"`
	HealthSecs   int               `json:"healthSecs"`
	Cron         string            `json:"cron"`
	PollSCM      bool              `json:"pollScm"`
	NotifyURLs   []string          `json:"notifyUrls"`
	NotifyOn     string            `json:"notifyOn"`
	Alerts       []alertInput      `json:"alerts"`
	Keep         int               `json:"keep"`
	NoCache      bool              `json:"noCache"`
	Pull         bool              `json:"pull"`
	Disabled     bool              `json:"disabled"`
	RegenWebhook bool              `json:"regenWebhook"`
	Scale        *store.Scale      `json:"scale"`
	Dockerfile   *store.Dockerfile `json:"dockerfile"`

	Registries  []string           `json:"registries"`
	HookSecrets []store.HookSecret `json:"hookSecrets"`

	RequireApproval bool `json:"requireApproval"`
	SelfApprove     bool `json:"selfApprove"`
	ApprovalHours   int  `json:"approvalHours"`

	AutoRollback *bool `json:"autoRollback"` // nil keeps the saved choice
	TimeoutMins  int   `json:"timeoutMins"`  // 0 = the default
	// After is the projects to deploy after (a deploy chain); nil keeps
	// the saved list.
	After *[]string `json:"after"`

	Triggers   *store.Triggers   `json:"triggers"`
	RepoConfig *store.RepoConfig `json:"repoConfig"`
	// Watch is the service offline alerts; nil keeps the saved setting.
	Watch *store.Watch `json:"watch"`
}

var serviceRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// validScale checks the autoscaling setting; nil or off is always fine.
func validScale(sc *store.Scale) error {
	if sc == nil || !sc.Enabled {
		return nil
	}
	sc.Service = strings.TrimSpace(sc.Service)
	switch {
	case !serviceRe.MatchString(sc.Service):
		return errors.New("autoscale: enter the compose service to replicate")
	case sc.Port < 1 || sc.Port > 65535:
		return errors.New("autoscale: the service's container port must be 1-65535")
	case sc.Publish < 1 || sc.Publish > 65535:
		return errors.New("autoscale: the load balancer's host port must be 1-65535")
	case sc.Max != 0 && (sc.Max < 2 || sc.Max > 3):
		return errors.New("autoscale: max copies must be 2 or 3")
	case sc.CPUUp < 0 || sc.CPUUp > 400 || sc.CPUDown < 0 || (sc.CPUDown > 0 && sc.CPUUp > 0 && sc.CPUDown >= sc.CPUUp):
		return errors.New("autoscale: the scale-down CPU % must be below the scale-up CPU %")
	}
	return nil
}

// systemDirs may not be used as, or hold directly, a checkout folder.
var systemDirs = map[string]bool{"/": true, "/bin": true, "/boot": true, "/dev": true, "/etc": true, "/lib": true,
	"/lib64": true, "/proc": true, "/root": true, "/run": true, "/sbin": true, "/sys": true, "/usr": true, "/var": true,
	"/home": true, "/opt": true, "/srv": true, "/tmp": true, "/mnt": true, "/media": true, "/Users": true}

// validCheckoutDir cleans an optional git checkout folder; empty keeps the default.
func validCheckoutDir(d *string) error {
	v := strings.TrimSpace(*d)
	if v == "" {
		*d = ""
		return nil
	}
	if !strings.HasPrefix(v, "/") || strings.Contains(v, "..") {
		return errors.New("checkout folder must be an absolute path, without ..")
	}
	v = filepath.Clean(v)
	if systemDirs[v] || strings.HasSuffix(v, "/.git") || strings.Contains(v, "/.git/") {
		return fmt.Errorf("checkout folder %s is not allowed: use a folder of its own, such as /opt/stacks/<name>", v)
	}
	*d = v
	return nil
}

const maxFiles = 50

// validFiles cleans the required files: an absolute server path each, copied
// to a distinct path inside the compose folder (its file name by default).
func validFiles(fs []store.File) error {
	if len(fs) > maxFiles {
		return fmt.Errorf("at most %d required files", maxFiles)
	}
	seen := map[string]bool{}
	for i := range fs {
		f := &fs[i]
		f.Src, f.Dest = strings.TrimSpace(f.Src), strings.TrimSpace(f.Dest)
		if !strings.HasPrefix(f.Src, "/") || strings.Contains(f.Src, "..") || strings.HasSuffix(f.Src, "/") {
			return fmt.Errorf("required file %q: the server path must be an absolute path to a file", f.Src)
		}
		f.Src = filepath.Clean(f.Src)
		if f.Dest == "" {
			f.Dest = filepath.Base(f.Src)
		}
		d := filepath.ToSlash(filepath.Clean(strings.TrimPrefix(f.Dest, "./")))
		if strings.HasPrefix(f.Dest, "/") || d == "." || d == ".." || strings.HasPrefix(d, "../") || strings.Contains(f.Dest, "..") {
			return fmt.Errorf("required file %q: the destination must be a relative path inside the compose folder, such as secrets/key.pem", f.Dest)
		}
		for _, part := range strings.Split(d, "/") {
			if part == ".git" {
				return fmt.Errorf("required file %q: the destination may not be inside .git", f.Dest)
			}
		}
		if d == ".env" {
			return errors.New("required file .env: Dockup writes .env itself; use the Server .env file setting instead")
		}
		if seen[d] {
			return fmt.Errorf("two required files go to %s", d)
		}
		seen[d] = true
		f.Dest = d
	}
	return nil
}

// nested reports whether a and b are the same folder or one is inside the other.
func nested(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

func validate(in *projectInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 80 {
		return errors.New("name required (max 80 chars)")
	}
	if in.ApprovalHours < 0 || in.ApprovalHours > maxApprovalHours {
		return fmt.Errorf("approval requests can wait 1 to %d hours", maxApprovalHours)
	}
	src := &in.Source
	switch src.Kind {
	case "path":
		if !strings.HasPrefix(src.Path, "/") {
			return errors.New("path must be an absolute path to the compose directory or file")
		}
		src.Installation, src.CheckoutDir = 0, ""
		src.ProjectDir = strings.TrimSpace(src.ProjectDir)
		if src.ProjectDir != "" && !strings.HasPrefix(src.ProjectDir, "/") {
			return errors.New("project folder must be an absolute path")
		}
		for _, f := range src.MoreCompose {
			if strings.TrimSpace(f) == "" || strings.ContainsAny(f, "\n\r\x00") {
				return errors.New("invalid extra compose file")
			}
		}
	case "git":
		src.MoreCompose, src.ProjectDir = nil, "" // only adopted stacks (path) have them
		if !reRepo.MatchString(src.Repo) {
			return errors.New("repo must be an https://, ssh:// or git@ URL")
		}
		if envx.PlaintextURL(src.Repo) && !envx.AllowInsecure() {
			return errors.New("repo must use https:// or ssh: code fetched over plain http:// or git:// can be altered on the way (set DOCKUP_ALLOW_INSECURE=1 only on a closed network)")
		}
		if src.Branch == "" {
			src.Branch = "main"
		}
		if !reBranch.MatchString(src.Branch) || strings.HasPrefix(src.Branch, "-") {
			return errors.New("invalid branch name")
		}
		if strings.Contains(src.ComposeFile, "..") || strings.HasPrefix(src.ComposeFile, "/") {
			return errors.New("compose file must be a relative path inside the repo")
		}
		if err := validCheckoutDir(&src.CheckoutDir); err != nil {
			return err
		}
	default:
		return errors.New("source kind must be path or git")
	}
	if err := validFiles(in.Files); err != nil {
		return err
	}
	if err := validDockerfile(in.Dockerfile); err != nil {
		return err
	}
	if in.Cron != "" {
		if _, err := cron.Parse(in.Cron); err != nil {
			return fmt.Errorf("cron: %w", err)
		}
	}
	seen := map[string]bool{}
	for _, p := range in.Params {
		if !reParam.MatchString(p.Name) {
			return fmt.Errorf("invalid parameter name %q", p.Name)
		}
		if envx.Reserved(p.Name) || seen[p.Name] {
			return fmt.Errorf("parameter %q is reserved (it controls the shell, git, ssh or docker) or duplicated", p.Name)
		}
		seen[p.Name] = true
	}
	for _, n := range in.NotifyURLs {
		if !strings.HasPrefix(n, "https://") && !strings.HasPrefix(n, "http://") {
			return fmt.Errorf("notification URL must be http(s): %q", n)
		}
	}
	if in.HealthURL != "" && !strings.HasPrefix(in.HealthURL, "http://") && !strings.HasPrefix(in.HealthURL, "https://") {
		return errors.New("health check URL must start with http:// or https://")
	}
	if err := validScale(in.Scale); err != nil {
		return err
	}
	if in.HealthSecs < 0 || in.HealthSecs > 3600 {
		return errors.New("health timeout must be between 0 and 3600 seconds")
	}
	if in.TimeoutMins < 0 || in.TimeoutMins > maxTimeoutMins {
		return fmt.Errorf("deploy timeout must be between 0 and %d minutes", maxTimeoutMins)
	}
	if in.Keep < 0 || in.Keep > 1000 {
		return errors.New("retention must be between 0 and 1000 builds")
	}
	if len(in.Desc) > 500 {
		return errors.New("description is limited to 500 characters")
	}
	switch in.NotifyOn {
	case "", "always", "failure", "change":
	default:
		return errors.New("notify on must be always, failure or change")
	}
	if in.NotifyOn == "" {
		in.NotifyOn = "always"
	}
	if err := validTriggers(&in.Triggers); err != nil {
		return err
	}
	if in.RepoConfig != nil && !in.RepoConfig.Enabled {
		in.RepoConfig = nil
	}
	return shapeAlerts(in.Alerts)
}

func (h *Hub) saveProject(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in projectInput
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, "bad request")
		return
	}
	if err := validate(&in); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if in.Source.Installation != 0 {
		if err := h.validateGitHubSource(&in.Source); err != nil {
			fail(w, 400, err.Error())
			return
		}
	} else if in.Source.CredentialID != "" && strings.HasPrefix(in.Source.Repo, "http://") {
		fail(w, 400, "a git token is never sent over plain http: use the https:// URL of the repository")
		return
	}
	id := r.PathValue("id")
	var err error
	var saved store.Project
	h.db.Update(func(s *store.State) {
		if h.serverByID(s, in.ServerID) == nil {
			err = errors.New("unknown server")
			return
		}
		if err = checkReach(s, u, &in); err != nil {
			return
		}
		var p *store.Project
		if id != "" {
			if p = h.projectByID(s, id); p == nil {
				err = errors.New("not found")
				return
			}
		} else {
			p = &store.Project{ID: store.NewID(), Created: time.Now(), Webhook: store.NewSecret(16)}
		}
		// The compose project name (-p) is fixed when the project is created:
		// renaming later must not orphan the running containers.
		stack := p.Stack
		if stack == "" {
			stack = p.StackName(runner.ComposeName)
			if id == "" {
				stack = runner.ComposeName(in.Name)
			}
		}
		for _, o := range s.Projects {
			if o == p {
				continue
			}
			if strings.EqualFold(o.Name, in.Name) {
				err = errors.New("a project with that name exists")
				return
			}
			// two projects with one compose name on one server would share
			// containers: a deploy of one (--remove-orphans) removes the other's
			if o.ServerID == in.ServerID && o.StackName(runner.ComposeName) == stack {
				err = fmt.Errorf("project %s on this server already uses the compose name %q: choose a more distinct name", o.Name, stack)
				return
			}
			if d := in.Source.CheckoutDir; d != "" && o != p && o.ServerID == in.ServerID && o.Source.Kind == "git" &&
				o.Source.CheckoutDir != "" && nested(d, o.Source.CheckoutDir) {
				err = fmt.Errorf("checkout folder overlaps the one of project %s (%s)", o.Name, o.Source.CheckoutDir)
				return
			}
		}
		if cid := in.Source.CredentialID; cid != "" && in.Source.Installation == 0 {
			if c := credByID(s, cid); c == nil || !gitKinds[c.Kind] {
				err = errors.New("pick a git credential: an access token or an SSH key")
				return
			}
		}
		if err = checkProjectCreds(s, &in); err != nil {
			return
		}
		if err = cleanWatch(s, in.Watch, false); err != nil {
			err = errors.New("offline alerts: " + err.Error())
			return
		}
		alerts, aerr := resolveAlerts(s, in.Alerts)
		if aerr != nil {
			err = aerr
			return
		}
		after := p.After
		if in.After != nil {
			if after, err = cleanAfter(s, u, p, p.After, *in.After); err != nil {
				return
			}
		}
		if id == "" {
			s.Projects = append(s.Projects, p)
		}
		p.After = after
		p.Stack = stack
		oldSrc := p.Source
		if p.LiveBranch != "" && (in.Source.Kind != "git" || in.Source.Repo != p.Source.Repo || in.Source.Branch == p.LiveBranch) {
			// the branch on trial became the saved one, or the source changed:
			// nothing runs off the saved branch any more
			p.LiveBranch, p.LiveBuild, p.SavedCommit = "", 0, ""
		}
		p.Name, p.Desc, p.Folder, p.ServerID, p.Source, p.EnvFile = in.Name, in.Desc, strings.TrimSpace(in.Folder), in.ServerID, in.Source, in.EnvFile
		p.Files = in.Files
		p.Params, p.Profiles, p.PreCmd, p.PostCmd = in.Params, in.Profiles, in.PreCmd, in.PostCmd
		p.HealthURL, p.HealthSecs, p.Cron, p.PollSCM = in.HealthURL, in.HealthSecs, in.Cron, in.PollSCM
		p.Alerts = alerts
		p.Scale = in.Scale
		p.Dockerfile = in.Dockerfile
		p.Registries, p.HookSecrets = in.Registries, in.HookSecrets
		p.RequireApproval, p.SelfApprove, p.ApprovalHours = in.RequireApproval, in.SelfApprove, in.ApprovalHours
		if in.AutoRollback != nil {
			p.NoAutoRollback = !*in.AutoRollback
		}
		p.TimeoutMins = in.TimeoutMins
		p.NotifyURLs, p.NotifyOn, p.Keep, p.NoCache, p.Pull, p.Disabled = in.NotifyURLs, in.NotifyOn, in.Keep, in.NoCache, in.Pull, in.Disabled
		if in.Env != nil {
			p.EnvEnc = h.db.Seal(strings.TrimSpace(*in.Env))
		}
		if in.RegenWebhook {
			p.Webhook = store.NewSecret(16)
		}
		// trigger rules and dockup.yml; what the file said is forgotten when
		// it is turned off or the source changes
		if in.RepoConfig == nil || in.Source.Kind != oldSrc.Kind || in.Source.Repo != oldSrc.Repo || in.Source.Path != oldSrc.Path {
			p.RepoFile = nil
		}
		p.Triggers, p.RepoConfig = in.Triggers, in.RepoConfig
		if in.Watch != nil {
			if !in.Watch.Off && in.Watch.Grace == 0 {
				p.Watch = nil
			} else {
				c := *in.Watch
				p.Watch = &c
			}
		}
		saved = *p
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "project.save", saved.Name)
	writeJSON(w, 200, h.view(&saved, u, r))
}

func (h *Hub) deleteProject(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var name string
	var drop []string
	h.db.Update(func(s *store.State) {
		out := s.Projects[:0]
		for _, p := range s.Projects {
			if p.ID == id {
				name = p.Name
				continue
			}
			out = append(out, p)
		}
		s.Projects = out
		if name != "" {
			dropAccess(s, id)
			dropChainLinks(s, id)
			pv := s.Previews[:0]
			for _, x := range s.Previews {
				if x.ProjectID != id {
					pv = append(pv, x)
				}
			}
			s.Previews = pv
		}
	})
	if name == "" {
		fail(w, 404, "not found")
		return
	}
	drop = h.db.DeleteProjectBuilds(id)
	os.Remove(h.db.LogoPath(id))
	for _, d := range drop {
		os.Remove(h.db.LogPath(d))
	}
	h.audit(r, u.Login, "project.delete", name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------------- builds ----------------

func (h *Hub) triggerBuild(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Action string            `json:"action"`
		Params map[string]string `json:"params"`
		Commit string            `json:"commit"`
		Cache  string            `json:"cache"`  // deploy only: "on" | "off" | "" (project setting)
		Branch string            `json:"branch"` // deploy only: a one-off branch, "" for the saved one
	}
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	if b.Action == "" {
		b.Action = "deploy"
	}
	if b.Action == "poll" {
		fail(w, 400, "unknown action")
		return
	}
	b.Commit = strings.ToLower(strings.TrimSpace(b.Commit))
	if b.Commit != "" && !reCommit.MatchString(b.Commit) {
		fail(w, 400, "commit must be a full commit hash")
		return
	}
	// A pinned deploy may only go back to code this project already ran
	// successfully: otherwise an operator could ship any commit of any branch.
	if b.Commit != "" && !h.deployedBefore(r.PathValue("id"), b.Commit) {
		fail(w, 400, "you can only roll back to a commit this project deployed successfully before")
		return
	}
	if b.Action == "rollback" && b.Commit == "" {
		fail(w, 400, "rollback needs a commit")
		return
	}
	switch b.Cache {
	case "", "on", "off":
	default:
		fail(w, 400, "cache must be on or off")
		return
	}
	pid := r.PathValue("id")
	b.Branch = strings.TrimSpace(b.Branch)
	if b.Branch != "" {
		if b.Action != "deploy" || b.Commit != "" {
			fail(w, 400, "only a deploy of the latest commit can pick another branch")
			return
		}
		if len(b.Branch) > 200 || !reBranch.MatchString(b.Branch) || strings.HasPrefix(b.Branch, "-") || strings.HasPrefix(b.Branch, "/") || strings.Contains(b.Branch, "..") ||
			strings.HasSuffix(b.Branch, "/") || strings.HasSuffix(b.Branch, ".lock") {
			fail(w, 400, "invalid branch name")
			return
		}
		// changing what code runs is a settings-level choice: operators deploy
		// the saved branch, project admins may try another one
		if code, _ := projectGate(u, pid, "admin"); code != 0 {
			fail(w, 403, "only an admin of this project can deploy another branch")
			return
		}
	}
	if b.Commit != "" {
		// going back to a commit goes back to the branch it was deployed from
		b.Branch = h.db.DeployedBranch(pid, b.Commit)
	}
	bd, err := h.enqueueBranch(pid, 0, b.Action, "manual", u.Login, b.Params, b.Commit, b.Cache, b.Branch)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	target := pid
	if b.Branch != "" {
		target += " @ " + b.Branch
	}
	h.audit(r, u.Login, "build."+b.Action, target)
	writeJSON(w, 200, bd)
}

// listBranches lists the branches of a git project's repository for a
// one-off deploy, read from the hub with the project's own credentials.
func (h *Hub) listBranches(w http.ResponseWriter, r *http.Request, u *store.User) {
	var p store.Project
	h.db.View(func(s *store.State) {
		if x := h.projectByID(s, r.PathValue("id")); x != nil {
			p = *x
		}
	})
	if p.ID == "" {
		fail(w, 404, "not found")
		return
	}
	if p.Source.Kind != "git" {
		fail(w, 400, "only a git project has branches")
		return
	}
	out := map[string]any{"saved": savedBranch(&p), "live": p.LiveBranch, "branches": []string{}}
	tok, ssh, err := h.sourceAuth(p.Source)
	if err == nil {
		var bs []string
		if bs, err = h.local.ListBranches(r.Context(), runner.Job{Repo: p.Source.Repo, GitToken: tok, SSHKey: ssh}); err == nil {
			out["branches"] = bs
		}
	}
	if err != nil {
		// the dialog still lets them type a branch name
		out["error"] = err.Error()
	}
	writeJSON(w, 200, out)
}

// deployedBefore reports whether commit is the result of an earlier
// successful deploy (or rollback) of the project.
func (h *Hub) deployedBefore(pid, commit string) bool {
	return h.db.DeployedCommit(pid, commit)
}

func (h *Hub) listBuilds(w http.ResponseWriter, r *http.Request, u *store.User) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	pid := r.URL.Query().Get("project")
	// the whole history, from memory and history.db, newest first
	bs := h.db.Builds(store.BuildQuery{Project: pid, Visible: visible(u), FailedPolls: true, Limit: limit})
	var out []buildView
	h.db.View(func(s *store.State) { out = h.buildViews(s, bs) })
	if len(out) > limit {
		out = out[:limit]
	}
	for i := range out { // lists show the cause line; the build page has the rest
		if f := out[i].Failure; f != nil {
			c := *f
			c.Lines = nil
			out[i].Failure = &c
		}
	}
	writeJSON(w, 200, out)
}

func (h *Hub) getBuild(w http.ResponseWriter, r *http.Request, u *store.User) {
	b, ok := h.db.Build(r.PathValue("id"))
	if !ok {
		fail(w, 404, "not found")
		return
	}
	pn, sn, sec := "", "", map[string]bool{}
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, b.ProjectID); p != nil {
			pn, sec = p.Name, secretParams(p)
		}
		if sv := h.serverByID(s, b.ServerID); sv != nil {
			sn = sv.Name
		}
	})
	v := buildView{publicBuild(&b), pn, sn}
	v.Build.Params = maskParams(b.ProjectID, b.Params, sec)
	writeJSON(w, 200, v)
}

func (h *Hub) buildExists(id string) (store.Build, string, bool) {
	var b store.Build
	var pname string
	ok := false
	if !store.ValidID(id) {
		return b, "", false
	}
	b, ok = h.db.Build(id)
	if !ok {
		return b, "", false
	}
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, b.ProjectID); p != nil {
			pname = p.Name
		}
	})
	return b, pname, ok
}

var reFileSafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (h *Hub) buildLog(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	b, pname, ok := h.buildExists(id)
	if !ok {
		fail(w, 404, "not found")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if r.URL.Query().Get("download") != "" {
		name := reFileSafe.ReplaceAllString(fmt.Sprintf("%s-%d.log", pname, b.Number), "_")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	}
	f, err := os.Open(h.db.LogPath(id))
	if err != nil {
		return
	}
	defer f.Close()
	io.Copy(w, f)
}

func (h *Hub) buildStream(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var lastBuild, pendingBuild []byte
	status := func() string {
		st := ""
		var js []byte
		if b, ok := h.db.Build(id); ok {
			st = b.Status
			h.db.View(func(s *store.State) {
				if bv := h.buildViews(s, []*store.Build{&b}); len(bv) > 0 {
					js, _ = json.Marshal(bv[0])
				}
			})
		}
		if js != nil && string(js) != string(lastBuild) {
			lastBuild, pendingBuild = js, js
		}
		return st
	}
	if !store.ValidID(id) || status() == "" {
		fail(w, 404, "not found")
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		fail(w, 500, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, unsub := h.logs.Sub(id)
	defer unsub()
	flushBuild := func() {
		if pendingBuild != nil {
			fmt.Fprintf(w, "event: build\ndata: %s\n\n", pendingBuild)
			pendingBuild = nil
			fl.Flush()
		}
	}
	flushBuild()
	var off int64
	buf := make([]byte, 64*1024)
	for {
		// read what is new
		for {
			f, err := os.Open(h.db.LogPath(id))
			if err != nil {
				break
			}
			n, _ := f.ReadAt(buf, off)
			f.Close()
			if n == 0 {
				break
			}
			// only ship complete lines (a write may be in progress)
			if k := strings.LastIndexByte(string(buf[:n]), '\n'); k >= 0 {
				n = k + 1
			} else if n < len(buf) {
				break
			}
			off += int64(n)
			j, _ := json.Marshal(string(buf[:n]))
			fmt.Fprintf(w, "event: log\ndata: %s\n\n", j)
			fl.Flush()
		}
		st := status()
		flushBuild()
		if st != "queued" && st != "running" && st != "awaiting" {
			// one last drain happened above; confirm no more bytes
			if fi, err := os.Stat(h.db.LogPath(id)); err != nil || fi.Size() <= off {
				fmt.Fprintf(w, "event: end\ndata: %q\n\n", st)
				fl.Flush()
				return
			}
			continue
		}
		select {
		case <-ch:
		case <-time.After(1500 * time.Millisecond):
			fmt.Fprint(w, ": ka\n\n")
			fl.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func (h *Hub) cancel(w http.ResponseWriter, r *http.Request, u *store.User) {
	if err := h.cancelBuild(r.PathValue("id")); err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "build.cancel", r.PathValue("id"))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /hooks/{id}: GitHub/Gitea (HMAC), GitLab (X-Gitlab-Token) or ?token=
func (h *Hub) webhook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var secret, kind string
	var proj store.Project
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, id); p != nil {
			secret, kind, proj = p.Webhook, p.Source.Kind, *p
		}
	})
	if secret == "" { // unknown project: answer before reading any of the body
		fail(w, 401, "invalid webhook secret")
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	okAuth := false
	if secret != "" {
		eq := func(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) }
		if sig := r.Header.Get("X-Hub-Signature-256"); sig != "" {
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write(body)
			okAuth = eq(sig, "sha256="+hex.EncodeToString(mac.Sum(nil)))
		} else if t := firstNonEmpty(r.Header.Get("X-Gitlab-Token"), r.Header.Get("X-Webhook-Token"), r.URL.Query().Get("token")); t != "" {
			okAuth = eq(t, secret)
		}
	}
	if !okAuth {
		fail(w, 401, "invalid webhook secret")
		return
	}
	if r.Header.Get("X-GitHub-Event") == "ping" {
		writeJSON(w, 200, map[string]string{"ok": "pong"})
		return
	}
	// a call without a ref (curl, CI) deploys the branch; a push goes
	// through the project's trigger rules
	ps := parsePush(body)
	d := decision{Deploy: true}
	if kind == "git" && ps.Ref != "" {
		if d = decide(&proj, ps); !d.Deploy {
			if d.Skip == "" {
				writeJSON(w, 200, map[string]string{"skipped": "other branch"})
				return
			}
			if !proj.Disabled {
				h.recordSkip(id, ps, "webhook", d.Skip)
			}
			writeJSON(w, 200, map[string]string{"skipped": d.Skip})
			return
		}
	}
	if on, why := h.paused(); on {
		fail(w, 503, pausedMsg(why))
		return
	}
	b, err := h.queuePush(id, "webhook", "", d, ps)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "build": b.Number})
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// ---------------- users / tokens / settings / audit ----------------

func (h *Hub) listUsers(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []map[string]any{}
	h.db.View(func(s *store.State) {
		for _, x := range s.Users {
			m := publicUser(x)
			m["created"] = x.CreatedAt
			m["lastLogin"] = x.LastLogin
			m["invited"] = !x.CanSignIn() && x.LastLogin.IsZero()
			m["inviteVia"] = x.InviteVia
			m["signIn"] = h.signInMethods(x)
			out = append(out, m)
		}
	})
	writeJSON(w, 200, out)
}

func (h *Hub) createUser(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Login, Name, Email, Role, Password, Provider string
		Methods                                      []string
		Limited                                      bool
		Access                                       []store.ProjectRole
		Servers                                      []store.ServerRole
	}
	if readJSON(r, &b) != nil || roleRank[b.Role] == 0 {
		fail(w, 400, "role must be admin, operator or viewer")
		return
	}
	b.Login, b.Email = strings.TrimSpace(b.Login), strings.TrimSpace(b.Email)
	if b.Email != "" {
		if a, err := mail.ParseAddress(b.Email); err != nil || a.Address != b.Email {
			fail(w, 400, "invalid email address")
			return
		}
	}
	nu := &store.User{ID: store.NewID(), Login: b.Login, Name: b.Name, Email: b.Email, Role: b.Role, CreatedAt: time.Now()}
	if b.Limited {
		nu.Limited, nu.Role = true, "viewer" // the role per project is in Access
	}
	switch {
	case b.Methods != nil:
		ms, err := h.cleanMethods(b.Methods)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		pw, sso := false, false
		for _, m := range ms {
			if m == "password" {
				pw = true
			} else {
				sso = true
			}
		}
		if pw && (len(b.Password) < 10 || len(b.Login) < 2) {
			fail(w, 400, "password sign-in needs a username (2+) and a password (10+)")
			return
		}
		if sso && b.Email == "" {
			fail(w, 400, "sign-in with a provider needs the person's email: it links on their first sign-in")
			return
		}
		if nu.Login == "" {
			nu.Login = strings.Split(b.Email, "@")[0]
		}
		nu.Methods = ms
		if pw {
			nu.Provider, nu.PassHash = "local", hashPassword(b.Password)
		}
	case b.Password != "":
		if len(b.Password) < 10 || len(b.Login) < 2 {
			fail(w, 400, "login (2+) and password (10+) required")
			return
		}
		nu.Provider, nu.PassHash = "local", hashPassword(b.Password)
	case b.Email != "":
		if nu.Login == "" {
			nu.Login = strings.Split(b.Email, "@")[0]
		}
		if b.Provider != "" {
			if h.provider(b.Provider) == nil {
				fail(w, 400, "unknown sign-in provider "+b.Provider)
				return
			}
			nu.InviteVia = b.Provider
		}
	default:
		fail(w, 400, "give a password (local user) or an email (OAuth invite)")
		return
	}
	var err error
	h.db.Update(func(s *store.State) {
		for _, x := range s.Users {
			if strings.EqualFold(x.Login, nu.Login) || (nu.Email != "" && strings.EqualFold(x.Email, nu.Email)) {
				err = errors.New("user already exists")
				return
			}
		}
		if nu.Limited {
			if nu.Access, nu.Servers, err = cleanLimited(s, b.Access, b.Servers); err != nil {
				return
			}
		}
		s.Users = append(s.Users, nu)
	})
	if err != nil {
		code := 409
		if nu.Limited {
			code = 400
		}
		fail(w, code, err.Error())
		return
	}
	h.audit(r, u.Login, "user.create", nu.Login+accessNote(nu))
	writeJSON(w, 200, map[string]string{"id": nu.ID})
}

func (h *Hub) updateUser(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Name, Role, Password string
		Methods              *[]string
		Unlink               string
		// Limited and Access change which projects the account may use;
		// Limited nil leaves them as they are
		Limited *bool
		Access  []store.ProjectRole
		Servers []store.ServerRole
	}
	if readJSON(r, &b) != nil || (b.Role != "" && roleRank[b.Role] == 0) {
		fail(w, 400, "bad request")
		return
	}
	var methods []string
	if b.Methods != nil {
		ms, err := h.cleanMethods(*b.Methods)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		methods = ms
	}
	if b.Password != "" && len(b.Password) < 10 {
		fail(w, 400, "password must be at least 10 characters")
		return
	}
	var pwHash string
	if b.Password != "" {
		pwHash = hashPassword(b.Password) // slow: outside the store lock
	}
	id := r.PathValue("id")
	if b.Limited != nil && id == u.ID {
		fail(w, 400, "you cannot change which projects your own account may use")
		return
	}
	var err error
	what := []string{}
	h.db.Update(func(s *store.State) {
		var x *store.User
		for _, y := range s.Users {
			if y.ID == id {
				x = y
			}
		}
		if x == nil {
			err = errors.New("not found")
			return
		}
		// apply to a copy, check it, then commit
		c := *x
		c.Methods = append([]string(nil), x.Methods...)
		if x.Methods == nil {
			c.Methods = nil
		}
		if x.Links != nil {
			c.Links = map[string]string{}
			for k, v := range x.Links {
				c.Links[k] = v
			}
		}
		if b.Name != "" {
			c.Name = b.Name
		}
		if b.Limited != nil {
			if *b.Limited {
				acc, srv, aerr := cleanLimited(s, b.Access, b.Servers)
				if aerr != nil {
					err = aerr
					return
				}
				c.Limited, c.Access, c.Servers, c.Role = true, acc, srv, "viewer"
			} else {
				if b.Role == "" && c.Limited {
					err = errors.New("choose the role this person has on all projects")
					return
				}
				c.Limited, c.Access, c.Servers = false, nil, nil
			}
			if c.Limited {
				what = append(what, "projects"+accessNote(&c))
			} else {
				what = append(what, "all projects")
			}
		}
		c.Access = append([]store.ProjectRole(nil), c.Access...)
		c.Servers = append([]store.ServerRole(nil), c.Servers...)
		if b.Role != "" && b.Role != c.Role && !c.Limited {
			c.Role = b.Role
			what = append(what, "role "+b.Role)
		}
		if b.Methods != nil {
			c.Methods = methods
			c.InviteVia = ""
			what = append(what, "sign-in "+strings.Join(methods, "+"))
		}
		if b.Unlink != "" {
			if c.Identity(b.Unlink) == "" {
				err = errors.New(b.Unlink + " is not linked to this account")
				return
			}
			c.Unlink(b.Unlink)
			what = append(what, "unlink "+b.Unlink)
		}
		if pwHash != "" {
			if !c.Allows("password") {
				err = errors.New("turn on password sign-in for this account first")
				return
			}
			c.PassHash = pwHash
			if c.Provider == "" {
				c.Provider = "local"
			}
			what = append(what, "password")
		}
		if b.Methods != nil && c.Allows("password") && c.PassHash == "" {
			err = errors.New("set a password to turn on password sign-in")
			return
		}
		// never leave the hub without an admin who can sign in
		if isActiveAdmin(x) && !isActiveAdmin(&c) && activeAdmins(s) <= 1 {
			err = errors.New("this would leave no admin who can sign in")
			return
		}
		*x = c
		// sessions of methods that were turned off, and every session after a
		// password reset, end now
		so := s.Sessions[:0]
		for _, se := range s.Sessions {
			drop := se.UserID == x.ID && ((se.Method != "" && !x.Allows(se.Method)) ||
				(b.Unlink != "" && se.Method == b.Unlink) ||
				(pwHash != "" && !(x.ID == u.ID && se.ID == sessionID(r))))
			if !drop {
				so = append(so, se)
			}
		}
		s.Sessions = so
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "user.update", id+" "+strings.Join(what, ", "))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// cleanMethods validates a list of sign-in methods: "password" or a
// configured provider, at least one, no repeats.
func (h *Hub) cleanMethods(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, m := range in {
		m = strings.TrimSpace(m)
		if m == "" || seen[m] {
			continue
		}
		if m != "password" && h.provider(m) == nil {
			return nil, errors.New("unknown sign-in method " + m)
		}
		seen[m] = true
		out = append(out, m)
	}
	if len(out) == 0 {
		return nil, errors.New("keep at least one way to sign in")
	}
	return out, nil
}

// signInMethods describes every way u could sign in: allowed or not, and
// whether it is ready (password set, identity linked).
func (h *Hub) signInMethods(u *store.User) []map[string]any {
	ids := []string{"password"}
	for _, p := range h.providers() {
		ids = append(ids, p.ID)
	}
	have := map[string]bool{}
	for _, id := range ids {
		have[id] = true
	}
	for _, m := range append(append([]string{}, u.Methods...), u.Linked()...) {
		if !have[m] {
			ids, have[m] = append(ids, m), true
		}
	}
	out := []map[string]any{}
	for _, id := range ids {
		label, configured := "Password", true
		if id != "password" {
			label, configured = id, false
			if p := h.provider(id); p != nil {
				label, configured = p.Label, true
			}
		}
		ready := u.Identity(id) != ""
		if id == "password" {
			ready = u.PassHash != ""
		}
		out = append(out, map[string]any{"id": id, "label": label, "allowed": u.Allows(id), "ready": ready, "configured": configured})
	}
	return out
}

func (h *Hub) deleteUser(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	if id == u.ID {
		fail(w, 400, "you cannot delete yourself")
		return
	}
	var err error
	h.db.Update(func(s *store.State) {
		admins, target := activeAdmins(s), (*store.User)(nil)
		for _, x := range s.Users {
			if x.ID == id {
				target = x
			}
		}
		if target == nil {
			err = errors.New("not found")
			return
		}
		if isActiveAdmin(target) && admins <= 1 {
			err = errors.New("cannot delete the last admin who can sign in")
			return
		}
		out := s.Users[:0]
		for _, x := range s.Users {
			if x.ID != id {
				out = append(out, x)
			}
		}
		s.Users = out
		so := s.Sessions[:0]
		for _, se := range s.Sessions {
			if se.UserID != id {
				so = append(so, se)
			}
		}
		s.Sessions = so
		dr := s.Drafts[:0]
		for _, d := range s.Drafts {
			if d.Owner != id {
				dr = append(dr, d)
			}
		}
		s.Drafts = dr
		to := s.Tokens[:0]
		for _, t := range s.Tokens {
			if t.UserID != id {
				to = append(to, t)
			}
		}
		s.Tokens = to
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "user.delete", id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// isActiveAdmin reports whether u is an admin who can actually sign in: a
// pending invite (no provider bound yet) cannot, so it does not count when
// guarding against removing the last admin.
func isActiveAdmin(u *store.User) bool {
	return !u.Limited && u.Role == "admin" && u.CanSignIn()
}

func activeAdmins(s *store.State) int {
	n := 0
	for _, x := range s.Users {
		if isActiveAdmin(x) {
			n++
		}
	}
	return n
}

func (h *Hub) listTokens(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []map[string]any{}
	h.db.View(func(s *store.State) {
		for _, t := range s.Tokens {
			if t.UserID == u.ID {
				out = append(out, map[string]any{"id": t.ID, "name": t.Name, "created": t.Created, "expires": t.Expires, "used": t.Used})
			}
		}
	})
	writeJSON(w, 200, out)
}

func (h *Hub) createToken(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Name string `json:"name"`
		Days int    `json:"days"` // 0 = never expires
	}
	if readJSON(r, &b) != nil || strings.TrimSpace(b.Name) == "" || b.Days < 0 || b.Days > 3650 {
		fail(w, 400, "name required; expiry 0-3650 days")
		return
	}
	tok := "dk_" + store.NewSecret(24)
	t := &store.APIToken{ID: store.NewID(), Name: strings.TrimSpace(b.Name), Hash: store.Hash(tok), UserID: u.ID, Created: time.Now()}
	if b.Days > 0 {
		t.Expires = t.Created.Add(time.Duration(b.Days) * 24 * time.Hour)
	}
	h.db.Update(func(s *store.State) { s.Tokens = append(s.Tokens, t) })
	h.audit(r, u.Login, "token.create", b.Name)
	writeJSON(w, 200, map[string]string{"token": tok})
}

func (h *Hub) deleteToken(w http.ResponseWriter, r *http.Request, u *store.User) {
	h.db.Update(func(s *store.State) {
		out := s.Tokens[:0]
		for _, t := range s.Tokens {
			if !(t.ID == r.PathValue("id") && t.UserID == u.ID) {
				out = append(out, t)
			}
		}
		s.Tokens = out
	})
	h.audit(r, u.Login, "token.delete", r.PathValue("id"))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (h *Hub) getSettings(w http.ResponseWriter, r *http.Request, u *store.User) {
	var st store.Settings
	h.db.View(func(s *store.State) { st = s.Settings })
	provs := []string{}
	for _, p := range h.providers() {
		provs = append(provs, p.ID)
	}
	cb := map[string]string{}
	for _, p := range provs {
		cb[p] = h.baseURL(r) + "/auth/" + p + "/callback"
	}
	writeJSON(w, 200, map[string]any{"settings": st, "providers": provs, "publicUrl": h.cfg.PublicURL, "callbacks": cb,
		"trustProxy": h.cfg.TrustProxy, "version": h.cfg.Version, "host": runner.GetHostAccess()})
}

func (h *Hub) putSettings(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in store.Settings
	if readJSON(r, &in) != nil || (in.DefaultRole != "viewer" && in.DefaultRole != "operator") {
		fail(w, 400, "default role must be viewer or operator")
		return
	}
	clean := []string{}
	for _, a := range in.AllowedEmail {
		if a = strings.ToLower(strings.TrimSpace(a)); a != "" {
			if strings.Count(a, "@") != 1 {
				fail(w, 400, "allow-list entries must be an email or @domain: "+a)
				return
			}
			clean = append(clean, a)
		}
	}
	in.AllowedEmail = clean
	if in.AllowSignup && len(clean) == 0 {
		// otherwise any GitHub/Google account in the world could sign in
		fail(w, 400, "auto sign-up needs at least one allowed email or @domain")
		return
	}
	h.db.Update(func(s *store.State) {
		in.NoAgentAutoUpdate = s.Settings.NoAgentAutoUpdate // set on the Servers page
		s.Settings = in
	})
	h.audit(r, u.Login, "settings.update", "")
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (h *Hub) listAudit(w http.ResponseWriter, r *http.Request, u *store.User) {
	csvOut := r.URL.Query().Get("format") == "csv"
	limit := 300
	if csvOut {
		limit = 1 << 30
	}
	q := strings.ToLower(r.URL.Query().Get("q"))
	out := h.db.ListAudit(func(a store.Audit) bool {
		return q == "" || strings.Contains(strings.ToLower(a.User+" "+a.Action+" "+a.Target+" "+a.IP), q)
	}, limit)
	if csvOut {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="dockup-audit-`+time.Now().Format("20060102")+`.csv"`)
		cw := csv.NewWriter(w)
		cw.Write([]string{"time", "user", "action", "target", "ip"})
		for _, a := range out {
			cw.Write([]string{a.Time.UTC().Format(time.RFC3339), csvSafe(a.User), csvSafe(a.Action), csvSafe(a.Target), csvSafe(a.IP)})
		}
		cw.Flush()
		return
	}
	writeJSON(w, 200, out)
}

// csvSafe neutralises spreadsheet formula injection in exported cells.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
