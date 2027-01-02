package hub

// Syncs copy a git branch somewhere else, on the hub:
//
//   - git: keep a branch of one repository the same as a branch of another
//     (one way, source to target). Fast-forward only by default; Mirror
//     overwrites commits that only the target has.
//   - archive: pack a branch into a zip or tar.gz and upload it to S3 (or an
//     S3-compatible service) and Google Drive, keeping the newest N.
//
// A sync runs by hand, on a push to the source branch (GitHub App push
// events, or the sync's own webhook), or on a schedule (only when the source
// moved). Syncs belong to the hub as a whole, like credentials: admins set
// them up, operators run them, viewers see them, and accounts limited to
// some projects do not see them at all. See docs/sync.md.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/cron"
	"github.com/RamizMohammad/dockup/internal/gitsync"
	"github.com/RamizMohammad/dockup/internal/store"
)

const syncTimeout = 60 * time.Minute

// syncSem allows two runs at a time across all syncs.
var syncSem = make(chan struct{}, 2)

// syncLive tracks running syncs: cancel funcs, and a run asked for while
// one was already going (it starts when that one ends).
type syncLive struct {
	mu     sync.Mutex
	cancel map[string]context.CancelFunc // liveKey(sync, source) -> running run
	again  map[string]string             // liveKey(sync, source) -> trigger of the run to start next
	seen   string                        // last minute the schedule was checked
}

var syncs = &syncLive{cancel: map[string]context.CancelFunc{}, again: map[string]string{}}

func (h *Hub) syncCache(id string) string { return filepath.Join(h.cfg.DataDir, "sync", id) }
func (h *Hub) syncTmp() string            { return filepath.Join(h.cfg.DataDir, "work", "sync-tmp") }

// syncCacheFor is the fetch cache of one source of a sync: the first source
// keeps the sync's own (so syncs made before there were several sources keep
// theirs), every other source has one of its own.
func (h *Hub) syncCacheFor(id, sid string) string {
	if sid == "" {
		return h.syncCache(id)
	}
	return h.syncCache(id) + "-" + sid
}

// liveKey names one source of a sync in syncs.cancel and syncs.again.
func liveKey(id, sid string) string { return id + "/" + sid }

// liveKeys lists the keys of a sync in m (every source, or one).
func liveKeys[V any](m map[string]V, id string) []string {
	var out []string
	for k := range m {
		if strings.HasPrefix(k, id+"/") {
			out = append(out, k)
		}
	}
	return out
}

// lastOf is the newest run of one source of a sync, or nil.
func lastOf(x *store.Sync, sid string) *store.SyncRun {
	for _, r := range x.Runs {
		if r.Src == sid {
			return r
		}
	}
	return nil
}

func runBusy(r *store.SyncRun) bool {
	return r != nil && (r.Status == "running" || r.Status == "queued")
}

func syncByID(s *store.State, id string) *store.Sync {
	for _, x := range s.Syncs {
		if x.ID == id {
			return x
		}
	}
	return nil
}

// ---------------- views ----------------

type syncView struct {
	store.Sync
	Webhook    string            `json:"-"`
	WebhookURL string            `json:"webhookUrl,omitempty"`
	Last       *store.SyncRun    `json:"last,omitempty"`
	Running    bool              `json:"running"`
	Creds      map[string]string `json:"creds,omitempty"` // credential ID -> name
	// SrcLast is, on a sync with more than one source, the newest run of
	// each source (key "" is the first source).
	SrcLast map[string]*store.SyncRun `json:"srcLast,omitempty"`
}

func (h *Hub) syncView(s *store.State, x *store.Sync, u *store.User, r *http.Request, full bool) syncView {
	v := syncView{Sync: *x}
	v.Sync.Webhook = ""
	if u.HubRole() == "admin" && x.Webhook != "" {
		v.WebhookURL = h.baseURL(r) + "/hooks/sync/" + x.ID + "?token=" + x.Webhook
	}
	// the last run is the one going now, if any, else the newest
	for _, r := range x.Runs {
		if runBusy(r) {
			last := *r
			v.Last, v.Running = &last, true
			break
		}
	}
	if v.Last == nil && len(x.Runs) > 0 {
		last := *x.Runs[0]
		v.Last = &last
	}
	if len(x.More) > 0 {
		v.SrcLast = map[string]*store.SyncRun{}
		for _, sid := range x.SourceIDs() {
			if r := lastOf(x, sid); r != nil {
				cp := *r
				v.SrcLast[sid] = &cp
			}
		}
	}
	if !full {
		v.Sync.Runs, v.Sync.Uploads = nil, nil
	} else {
		v.Sync.Runs = append([]*store.SyncRun{}, x.Runs...)
		v.Sync.Uploads = append([]store.SyncUpload{}, x.Uploads...)
	}
	v.Sync.Dests = append([]store.SyncDest{}, x.Dests...)
	v.Sync.More = append([]store.SyncSource{}, x.More...)
	v.Creds = map[string]string{}
	for _, id := range syncCredIDs(x) {
		if c := credByID(s, id); c != nil {
			v.Creds[id] = c.Name
		}
	}
	return v
}

func syncCredIDs(x *store.Sync) []string {
	var out []string
	for _, id := range []string{x.Source.CredentialID, x.Target.CredentialID} {
		if id != "" {
			out = append(out, id)
		}
	}
	for _, m := range x.More {
		if m.Repo.CredentialID != "" {
			out = append(out, m.Repo.CredentialID)
		}
	}
	for _, d := range x.Dests {
		if d.CredentialID != "" {
			out = append(out, d.CredentialID)
		}
	}
	if x.Alerts != nil {
		out = append(out, x.Alerts.CredIDs...)
	}
	return out
}

// syncUsers names the syncs that use credential c.
func syncUsers(s *store.State, c *store.Credential) []string {
	var out []string
	for _, x := range s.Syncs {
		for _, id := range syncCredIDs(x) {
			if id == c.ID {
				out = append(out, "Sync: "+x.Name)
				break
			}
		}
	}
	return out
}

// GET /api/syncs
func (h *Hub) listSyncs(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []syncView{}
	if u.Limited { // syncs are hub-wide: an account limited to projects has none
		writeJSON(w, 200, out)
		return
	}
	h.db.View(func(s *store.State) {
		for _, x := range s.Syncs {
			out = append(out, h.syncView(s, x, u, r, false))
		}
	})
	writeJSON(w, 200, out)
}

// GET /api/syncs/{id}
func (h *Hub) getSync(w http.ResponseWriter, r *http.Request, u *store.User) {
	var v *syncView
	if !u.Limited {
		h.db.View(func(s *store.State) {
			if x := syncByID(s, r.PathValue("id")); x != nil {
				sv := h.syncView(s, x, u, r, true)
				v = &sv
			}
		})
	}
	if v == nil {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, v)
}

// GET /api/syncs/{id}/runs/{run}/log
func (h *Hub) syncLog(w http.ResponseWriter, r *http.Request, u *store.User) {
	ok := false
	if !u.Limited {
		h.db.View(func(s *store.State) {
			if x := syncByID(s, r.PathValue("id")); x != nil {
				for _, run := range x.Runs {
					ok = ok || run.ID == r.PathValue("run")
				}
			}
		})
	}
	if !ok || !store.ValidID(r.PathValue("run")) {
		fail(w, 404, "not found")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	f, err := os.Open(h.db.LogPath(r.PathValue("run")))
	if err != nil {
		return
	}
	defer f.Close()
	io.Copy(w, f)
}

// ---------------- create, edit, delete ----------------

type syncInput struct {
	Name      string              `json:"name"`
	Kind      string              `json:"kind"`
	Source    store.SyncRepo      `json:"source"`
	Target    store.SyncRepo      `json:"target"`
	Force     bool                `json:"force"`
	Format    string              `json:"format"`
	Dests     []store.SyncDest    `json:"dests"`
	Keep      int                 `json:"keep"`
	OnPush    bool                `json:"onPush"`
	Cron      string              `json:"cron"`
	Disabled  bool                `json:"disabled"`
	RegenHook bool                `json:"regenWebhook"`
	Alerts    *store.SyncAlerts   `json:"alerts"`
	CommitAs  *store.SyncCommitAs `json:"commitAs"`
	Folder    string              `json:"folder"` // archive: the first source's folder under every destination
	More      []store.SyncSource  `json:"more"`   // the sources after the first
}

var (
	reSyncPrefix = regexp.MustCompile(`^[A-Za-z0-9._/-]{0,200}$`)
	reSlug       = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
)

// cleanRepo trims and checks one end of a git sync. GitHub App installations
// are checked against GitHub after the state lock is released (checkInstall).
func cleanRepo(s *store.State, r *store.SyncRepo, what string) error {
	r.Repo, r.Branch = strings.TrimSpace(r.Repo), strings.TrimSpace(r.Branch)
	if r.Branch == "" {
		r.Branch = "main"
	}
	if r.Installation != 0 && r.CredentialID != "" {
		return fmt.Errorf("%s: pick a credential or the GitHub App, not both", what)
	}
	if r.CredentialID != "" {
		c := credByID(s, r.CredentialID)
		if c == nil || (c.Kind != "git-token" && c.Kind != "ssh-key") {
			return fmt.Errorf("%s: the credential no longer exists or is not for git", what)
		}
	}
	probe := gitsync.Repo{URL: r.Repo, Branch: r.Branch}
	if err := gitsync.Check(probe); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

func (h *Hub) cleanSync(s *store.State, id string, in *syncInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 60 {
		return errors.New("a name of up to 60 characters is required")
	}
	for _, x := range s.Syncs {
		if x.ID != id && strings.EqualFold(x.Name, in.Name) {
			return fmt.Errorf("a sync named %s already exists", in.Name)
		}
	}
	if err := cleanRepo(s, &in.Source, "Source"); err != nil {
		return err
	}
	switch in.Kind {
	case "git":
		if err := cleanRepo(s, &in.Target, "Target"); err != nil {
			return err
		}
		same := strings.TrimSuffix(strings.ToLower(in.Source.Repo), ".git") == strings.TrimSuffix(strings.ToLower(in.Target.Repo), ".git")
		if same && in.Source.Branch == in.Target.Branch {
			return errors.New("the source and the target are the same branch")
		}
		in.Format, in.Dests, in.Keep = "", nil, 0
		if err := cleanCommitAs(&in.CommitAs); err != nil {
			return err
		}
	case "archive":
		in.Target, in.Force, in.CommitAs = store.SyncRepo{}, false, nil
		if in.Format == "" {
			in.Format = "zip"
		}
		if in.Format != "zip" && in.Format != "tar.gz" {
			return errors.New("the archive format must be zip or tar.gz")
		}
		if len(in.Dests) == 0 || len(in.Dests) > 6 {
			return errors.New("add one to six destinations")
		}
		if in.Keep < 0 || in.Keep > 1000 {
			return errors.New("keep between 0 (all) and 1000 archives")
		}
		for i := range in.Dests {
			d := &in.Dests[i]
			if d.ID == "" || !store.ValidID(d.ID) {
				d.ID = store.NewID()
			}
			c := credByID(s, d.CredentialID)
			if c == nil || c.Kind != d.Kind {
				return fmt.Errorf("destination %d: pick a saved %s credential", i+1, kindLabel[d.Kind])
			}
			switch d.Kind {
			case "s3":
				d.Bucket, d.Folder = strings.TrimSpace(d.Bucket), ""
				d.Prefix = strings.Trim(strings.TrimSpace(d.Prefix), "/")
				if err := gitsync.CheckS3(gitsync.S3{Bucket: d.Bucket}); err != nil {
					return fmt.Errorf("destination %d: %w", i+1, err)
				}
				if !reSyncPrefix.MatchString(d.Prefix) || strings.Contains(d.Prefix, "..") {
					return fmt.Errorf("destination %d: the folder may only hold letters, digits, . _ - and /", i+1)
				}
			case "gdrive":
				d.Folder, d.Bucket, d.Prefix = driveFolderID(d.Folder), "", ""
				if err := gitsync.CheckFolder(d.Folder); err != nil {
					return fmt.Errorf("destination %d: %w", i+1, err)
				}
			default:
				return fmt.Errorf("destination %d: kind must be s3 or gdrive", i+1)
			}
		}
	default:
		return errors.New("kind must be git or archive")
	}
	if err := cleanSources(s, in); err != nil {
		return err
	}
	in.Cron = strings.TrimSpace(in.Cron)
	if in.Cron != "" {
		if _, err := cron.Parse(in.Cron); err != nil {
			return fmt.Errorf("schedule: %w", err)
		}
	}
	a, err := cleanSyncAlerts(s, in.Alerts)
	if err != nil {
		return err
	}
	in.Alerts = a
	return nil
}

// cleanFolder trims and checks a folder under a destination ("" is the
// destination itself).
func cleanFolder(v, what string) (string, error) {
	v = strings.Trim(strings.TrimSpace(v), "/")
	if !reSyncPrefix.MatchString(v) || strings.Contains(v, "..") || strings.Contains(v, "//") {
		return "", fmt.Errorf("%s: the folder may only hold letters, digits, . _ - and /", what)
	}
	return v, nil
}

// cleanSources checks the sources after the first: each one is read like the
// first and lands in its own target branch (git) or folder (archive), and no
// two sources may land in the same one.
func cleanSources(s *store.State, in *syncInput) error {
	if len(in.More)+1 > store.SyncMaxSources {
		return fmt.Errorf("a sync can have up to %d sources", store.SyncMaxSources)
	}
	in.Folder = strings.TrimSpace(in.Folder)
	if in.Kind == "archive" {
		f, err := cleanFolder(in.Folder, "Source 1")
		if err != nil {
			return err
		}
		in.Folder = f
	} else {
		in.Folder = ""
	}
	first := in.Target.Branch
	if in.Kind == "archive" {
		first = in.Folder
	}
	taken := map[string]int{strings.ToLower(first): 1}
	ids := map[string]bool{}
	tgt := strings.TrimSuffix(strings.ToLower(in.Target.Repo), ".git")
	for i := range in.More {
		m := &in.More[i]
		what := fmt.Sprintf("Source %d", i+2)
		if m.ID == "" || !store.ValidID(m.ID) || ids[m.ID] {
			m.ID = store.NewID()
		}
		ids[m.ID] = true
		m.LastCommit, m.LastMade = "", "" // kept by saveSync, never taken from the form
		if err := cleanRepo(s, &m.Repo, what); err != nil {
			return err
		}
		var into string
		if in.Kind == "git" {
			m.Folder = ""
			m.Branch = strings.TrimSpace(m.Branch)
			if m.Branch == "" {
				return fmt.Errorf("%s: pick the target branch it goes to", what)
			}
			if err := gitsync.Check(gitsync.Repo{URL: in.Target.Repo, Branch: m.Branch}); err != nil {
				return fmt.Errorf("%s: target branch: %w", what, err)
			}
			if strings.TrimSuffix(strings.ToLower(m.Repo.Repo), ".git") == tgt && m.Repo.Branch == m.Branch {
				return fmt.Errorf("%s: the source and the target are the same branch", what)
			}
			into = m.Branch
		} else {
			m.Branch = ""
			f, err := cleanFolder(m.Folder, what)
			if err != nil {
				return err
			}
			m.Folder = f
			into = f
		}
		if n := taken[strings.ToLower(into)]; n > 0 {
			if in.Kind == "git" {
				return fmt.Errorf("%s goes to target branch %s, like source %d: give each source its own branch", what, into, n)
			}
			where := "folder " + into
			if into == "" {
				where = "the destination itself (no folder)"
			}
			return fmt.Errorf("%s goes to %s, like source %d: give each source its own folder", what, where, n)
		}
		taken[strings.ToLower(into)] = i + 2
	}
	return nil
}

// cleanCommitAs trims and checks a sync's Commit as. No name and no email
// turns it off; a committer is optional but needs both its name and email.
func cleanCommitAs(p **store.SyncCommitAs) error {
	c := *p
	if c == nil {
		return nil
	}
	c.Name, c.Email = strings.TrimSpace(c.Name), strings.TrimSpace(c.Email)
	c.CommitterName, c.CommitterEmail = strings.TrimSpace(c.CommitterName), strings.TrimSpace(c.CommitterEmail)
	c.Message = strings.TrimSpace(strings.ReplaceAll(c.Message, "\r", ""))
	if c.Name == "" && c.Email == "" {
		*p = nil
		return nil
	}
	if err := gitsync.CheckIdentity(c.Name, c.Email, "Commit as"); err != nil {
		return err
	}
	if c.CommitterName != "" || c.CommitterEmail != "" {
		if err := gitsync.CheckIdentity(c.CommitterName, c.CommitterEmail, "Committer"); err != nil {
			return err
		}
		if c.CommitterName == c.Name && c.CommitterEmail == c.Email {
			c.CommitterName, c.CommitterEmail = "", ""
		}
	}
	if len(c.Message) > 500 {
		return errors.New("Commit as: the commit message can be up to 500 characters")
	}
	if c.Message == gitsync.DefaultMessage {
		c.Message = ""
	}
	return nil
}

// driveFolderID takes a folder ID or the folder's address.
func driveFolderID(v string) string {
	v = strings.TrimSpace(v)
	if i := strings.Index(v, "/folders/"); i >= 0 {
		v = v[i+len("/folders/"):]
	}
	if i := strings.IndexAny(v, "?#/"); i >= 0 {
		v = v[:i]
	}
	return v
}

// checkInstall checks a GitHub App installation against the repository and
// normalises the repository URL.
func (h *Hub) checkInstall(r *store.SyncRepo, what string) error {
	if r.Installation == 0 {
		return nil
	}
	src := store.Source{Kind: "git", Repo: r.Repo, Installation: r.Installation}
	if err := h.validateGitHubSource(&src); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	r.Repo, r.CredentialID = src.Repo, ""
	return nil
}

// POST /api/syncs and PUT /api/syncs/{id}
func (h *Hub) saveSync(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var in syncInput
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad request")
		return
	}
	if err := h.checkInstall(&in.Source, "Source"); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if in.Kind == "git" {
		if err := h.checkInstall(&in.Target, "Target"); err != nil {
			fail(w, 400, err.Error())
			return
		}
	}
	for i := range in.More {
		if err := h.checkInstall(&in.More[i].Repo, fmt.Sprintf("Source %d", i+2)); err != nil {
			fail(w, 400, err.Error())
			return
		}
	}
	var err error
	var saved store.Sync
	h.db.Update(func(s *store.State) {
		if err = h.cleanSync(s, id, &in); err != nil {
			return
		}
		x := &store.Sync{ID: store.NewID(), Created: time.Now(), CreatedBy: u.Login, Webhook: store.NewSecret(20)}
		if id != "" {
			if x = syncByID(s, id); x == nil {
				err = errors.New("not found")
				return
			}
		}
		// a different source or folder starts the archive count afresh
		if x.Source.Repo != in.Source.Repo || x.Source.Branch != in.Source.Branch || x.Folder != in.Folder {
			x.LastCommit = ""
		}
		// Commit as starts afresh on another target, or when it is turned on or off
		freshMade := x.Target.Repo != in.Target.Repo || (x.CommitAs == nil) != (in.CommitAs == nil) || in.CommitAs == nil
		if freshMade || x.Target.Branch != in.Target.Branch {
			x.LastMade = ""
		}
		// more sources keep what they had, under the same rules
		prev := map[string]store.SyncSource{}
		for _, m := range x.More {
			prev[m.ID] = m
		}
		for i := range in.More {
			m := &in.More[i]
			o, ok := prev[m.ID]
			if !ok {
				continue
			}
			if o.Repo.Repo == m.Repo.Repo && o.Repo.Branch == m.Repo.Branch && o.Folder == m.Folder {
				m.LastCommit = o.LastCommit
			}
			if !freshMade && o.Branch == m.Branch {
				m.LastMade = o.LastMade
			}
		}
		x.Folder, x.More = in.Folder, in.More
		x.CommitAs = in.CommitAs
		x.Name, x.Kind, x.Source, x.Target, x.Force = in.Name, in.Kind, in.Source, in.Target, in.Force
		x.Format, x.Dests, x.Keep, x.OnPush, x.Cron, x.Disabled = in.Format, in.Dests, in.Keep, in.OnPush, in.Cron, in.Disabled
		x.Alerts = in.Alerts
		prevKind := map[string]string{}
		for _, d := range x.Dests {
			prevKind[d.ID] = d.Kind
		}
		for i := range in.Dests { // a destination that changed kind is a new one
			if k, ok := prevKind[in.Dests[i].ID]; ok && k != in.Dests[i].Kind {
				in.Dests[i].ID = store.NewID()
			}
		}
		keep := map[string]bool{}
		for _, d := range in.Dests {
			keep[d.ID] = true
		}
		srcs := map[string]bool{"": true}
		for _, m := range in.More {
			srcs[m.ID] = true
		}
		ups := x.Uploads[:0]
		for _, u := range x.Uploads {
			if keep[u.Dest] && srcs[u.Src] { // archives of a removed destination or source are no longer tracked (nor removed)
				ups = append(ups, u)
			}
		}
		x.Uploads = ups
		if in.RegenHook || x.Webhook == "" {
			x.Webhook = store.NewSecret(20)
		}
		if id == "" {
			s.Syncs = append(s.Syncs, x)
		}
		saved = *x
	})
	if err != nil {
		code := 400
		if err.Error() == "not found" {
			code = 404
		}
		fail(w, code, err.Error())
		return
	}
	act := "sync.update"
	if id == "" {
		act = "sync.create"
	}
	h.audit(r, u.Login, act, saved.Name)
	writeJSON(w, 200, map[string]string{"id": saved.ID})
}

// DELETE /api/syncs/{id}
func (h *Hub) deleteSync(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var name string
	var runs, sids []string
	h.db.Update(func(s *store.State) {
		out := s.Syncs[:0]
		for _, x := range s.Syncs {
			if x.ID == id {
				name, sids = x.Name, x.SourceIDs()
				for _, run := range x.Runs {
					runs = append(runs, run.ID)
				}
				continue
			}
			out = append(out, x)
		}
		s.Syncs = out
	})
	if name == "" {
		fail(w, 404, "not found")
		return
	}
	syncs.mu.Lock()
	for _, k := range liveKeys(syncs.cancel, id) {
		syncs.cancel[k]()
	}
	for _, k := range liveKeys(syncs.again, id) {
		delete(syncs.again, k)
	}
	syncs.mu.Unlock()
	go func() {
		time.Sleep(3 * time.Second) // let a cancelled run let go of its files
		for _, sid := range sids {
			os.RemoveAll(h.syncCacheFor(id, sid))
		}
		for _, rid := range runs {
			os.Remove(h.db.LogPath(rid))
		}
	}()
	h.audit(r, u.Login, "sync.delete", name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// srcPick is the optional body of run and cancel: one source, or every
// source when Src is nil.
type srcPick struct {
	Src *string `json:"src"`
}

func readSrcPick(r *http.Request) *string {
	var in srcPick
	if r.ContentLength != 0 {
		readJSON(r, &in)
	}
	return in.Src
}

// POST /api/syncs/{id}/run: every source, or {"src": "<id>"} for one ("" is
// the first source). A source that is running already is left alone.
func (h *Hub) runSyncNow(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, pick := r.PathValue("id"), readSrcPick(r)
	var sids []string
	h.db.View(func(s *store.State) {
		if x := syncByID(s, id); x != nil {
			sids = x.SourceIDs()
		}
	})
	if len(sids) == 0 {
		fail(w, 400, "sync not found")
		return
	}
	if pick != nil {
		sids = []string{*pick}
	}
	var started []*store.SyncRun
	var err error
	for _, sid := range sids {
		run, e := h.startSync(id, sid, "manual", u.Login)
		if e != nil {
			err = e
			continue
		}
		started = append(started, run)
	}
	if len(started) == 0 {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "sync.run", id)
	out := *started[0]
	writeJSON(w, 200, map[string]any{"id": out.ID, "number": out.Number, "src": out.Src, "status": out.Status, "count": len(started)})
}

// POST /api/syncs/{id}/cancel: every running source, or {"src": "<id>"}.
func (h *Hub) cancelSync(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, pick := r.PathValue("id"), readSrcPick(r)
	syncs.mu.Lock()
	var cs []context.CancelFunc
	for _, k := range liveKeys(syncs.cancel, id) {
		if pick == nil || k == liveKey(id, *pick) {
			cs = append(cs, syncs.cancel[k])
		}
	}
	for _, k := range liveKeys(syncs.again, id) {
		if pick == nil || k == liveKey(id, *pick) {
			delete(syncs.again, k)
		}
	}
	syncs.mu.Unlock()
	if len(cs) == 0 {
		fail(w, 400, "the sync is not running")
		return
	}
	for _, c := range cs {
		c()
	}
	h.audit(r, u.Login, "sync.cancel", id)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /api/syncs/check: reach every end of a sync before saving it.
func (h *Hub) checkSync(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in syncInput
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad request")
		return
	}
	type row struct {
		What string `json:"what"`
		OK   bool   `json:"ok"`
		Note string `json:"note"`
	}
	var rows []row
	add := func(what string, err error, note string) {
		if err != nil {
			rows = append(rows, row{what, false, err.Error()})
		} else {
			rows = append(rows, row{what, true, note})
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	l := gitsync.NewLog(nil)
	repo := func(what string, sr store.SyncRepo, write bool) {
		if err := h.checkInstall(&sr, what); err != nil {
			add(what, err, "")
			return
		}
		var err error
		h.db.View(func(s *store.State) { err = cleanRepo(s, &sr, what) })
		if err != nil {
			add(what, err, "")
			return
		}
		gr, err := h.syncRepo(sr, write)
		if err != nil {
			add(what, err, "")
			return
		}
		l.Mask(gr.Token)
		head, err := gitsync.Head(ctx, "", gr, l)
		switch {
		case err != nil:
			add(what, errors.New(l.Clean(err.Error())), "")
		case head == "" && strings.HasPrefix(what, "Source"):
			add(what, fmt.Errorf("branch %s was not found", sr.Branch), "")
		case head == "":
			add(what, nil, "reached; branch "+sr.Branch+" does not exist yet and will be created")
		default:
			add(what, nil, "reached; "+sr.Branch+" is at "+head[:7])
		}
	}
	many := len(in.More) > 0
	if many {
		repo("Source 1", in.Source, false)
		for i, m := range in.More {
			repo(fmt.Sprintf("Source %d", i+2), m.Repo, false)
		}
		cp := in
		cp.More = append([]store.SyncSource{}, in.More...)
		if cp.Kind == "git" {
			cp.Target.Branch = strings.TrimSpace(cp.Target.Branch)
			if cp.Target.Branch == "" {
				cp.Target.Branch = "main"
			}
		}
		var err error
		h.db.View(func(s *store.State) { err = cleanSources(s, &cp) })
		add("Where each source goes", err, fmt.Sprintf("%d sources, each into its own %s", len(in.More)+1, map[bool]string{true: "branch", false: "folder"}[in.Kind == "git"]))
	} else {
		repo("Source", in.Source, false)
	}
	if in.Kind == "git" {
		repo("Target", in.Target, true)
		for i, m := range in.More {
			t := in.Target
			t.Branch = m.Branch
			if strings.TrimSpace(t.Branch) != "" {
				repo(fmt.Sprintf("Target for source %d", i+2), t, true)
			}
		}
		if in.Target.Installation == 0 {
			rows = append(rows, row{"Write access", true, "checked on the first run: reading works with any token, pushing needs write access"})
		}
		if in.CommitAs != nil {
			ca := *in.CommitAs
			p := &ca
			if err := cleanCommitAs(&p); err != nil {
				add("Commit as", err, "")
			} else if p != nil {
				add("Commit as", nil, "commits will be by "+p.Who()+"; GitHub links them to an account only if that email is on one")
			}
		}
	}
	if in.Kind == "archive" {
		for i, d := range in.Dests {
			what := fmt.Sprintf("Destination %d", i+1)
			d.Bucket, d.Folder = strings.TrimSpace(d.Bucket), driveFolderID(d.Folder)
			var err error
			if d.Kind == "s3" {
				err = gitsync.CheckS3(gitsync.S3{Bucket: d.Bucket})
			} else {
				err = gitsync.CheckFolder(d.Folder)
			}
			if err == nil {
				err = h.withDest(d, func(up uploader) error { return up.probe(ctx) })
			}
			add(what, err, "reached and can upload")
		}
	}
	writeJSON(w, 200, map[string]any{"rows": rows})
}

// ---------------- credentials and destinations ----------------

// syncRepo turns one end of a sync into what git needs, with its secret.
func (h *Hub) syncRepo(r store.SyncRepo, write bool) (gitsync.Repo, error) {
	out := gitsync.Repo{URL: r.Repo, Branch: r.Branch}
	if r.Installation != 0 {
		tok, err := h.installationTokenFor(r.Installation, r.Repo, write)
		if err != nil {
			return out, fmt.Errorf("GitHub App: %w", err)
		}
		out.Token = tok
		return out, nil
	}
	if r.CredentialID == "" {
		return out, nil
	}
	var enc, kind string
	h.db.Update(func(s *store.State) {
		if c := credByID(s, r.CredentialID); c != nil {
			enc, kind = c.Enc, c.Kind
			c.Used, c.UsedBy = time.Now(), "sync"
		}
	})
	if enc == "" {
		return out, errors.New("the credential no longer exists")
	}
	v, err := h.db.Open(enc)
	if err != nil {
		return out, errors.New("cannot decrypt the credential (secret key changed?)")
	}
	if kind == "ssh-key" {
		out.SSHKey = v
	} else {
		out.Token = strings.TrimSpace(v)
	}
	return out, nil
}

// uploader is one destination with its keys opened.
type uploader struct {
	kind  string
	s3    gitsync.S3
	drive *gitsync.Drive
	dest  store.SyncDest
}

func (u uploader) probe(ctx context.Context) error {
	if u.kind == "s3" {
		return u.s3.Probe(ctx)
	}
	return u.drive.Probe(ctx)
}

// put uploads into the destination, under the source's folder (dest.Sub)
// when it has one. On Drive, that folder is found or made first.
func (u uploader) put(ctx context.Context, name, path, ctype string) (string, error) {
	if u.kind == "s3" {
		key := name
		for _, p := range []string{u.dest.Sub, u.dest.Prefix} {
			if p != "" {
				key = p + "/" + key
			}
		}
		return key, u.s3.Put(ctx, key, path, ctype)
	}
	dr := u.drive
	if u.dest.Sub != "" {
		id, err := u.drive.Sub(ctx, u.dest.Sub)
		if err != nil {
			return "", fmt.Errorf("folder %s: %w", u.dest.Sub, err)
		}
		cp := *u.drive
		cp.Folder = id
		dr = &cp
	}
	return dr.Put(ctx, name, path, ctype)
}

func (u uploader) remove(ctx context.Context, ref string) error {
	if u.kind == "s3" {
		return u.s3.Delete(ctx, ref)
	}
	return u.drive.Delete(ctx, ref)
}

// withDest opens the destination's credential and runs fn with it.
func (h *Hub) withDest(d store.SyncDest, fn func(uploader) error) error {
	var c store.Credential
	h.db.Update(func(s *store.State) {
		if x := credByID(s, d.CredentialID); x != nil {
			c = *x
			x.Used, x.UsedBy = time.Now(), "sync"
		}
	})
	if c.ID == "" || c.Kind != d.Kind {
		return errors.New("the destination's credential no longer exists")
	}
	raw, err := h.db.Open(c.Enc)
	if err != nil {
		return errors.New("cannot decrypt the credential (secret key changed?)")
	}
	up := uploader{kind: d.Kind, dest: d}
	switch d.Kind {
	case "s3":
		var k storageKeys
		if err := json.Unmarshal([]byte(raw), &k); err != nil {
			return errors.New("the credential is damaged: save its keys again")
		}
		st := c.Storage
		if st == nil {
			st = &store.Storage{}
		}
		up.s3 = gitsync.S3{Endpoint: st.Endpoint, Region: st.Region, Bucket: d.Bucket, AccessKey: k.AccessKey, SecretKey: k.SecretKey}
	case "gdrive":
		key, err := gitsync.ParseDriveKey(raw)
		if err != nil {
			return err
		}
		up.drive = &gitsync.Drive{Key: key, Folder: d.Folder}
	default:
		return errors.New("unknown destination kind")
	}
	return fn(up)
}

// destName says where a destination puts archives, for logs and the UI.
func destName(d store.SyncDest) string {
	if d.Kind == "s3" {
		p := d.Bucket
		if d.Prefix != "" {
			p += "/" + d.Prefix
		}
		if d.Sub != "" {
			p += "/" + d.Sub
		}
		return "S3 " + p
	}
	if d.Sub != "" {
		return "Drive folder " + d.Folder + " › " + d.Sub
	}
	return "Drive folder " + d.Folder
}

// ---------------- running ----------------

// startSync records a new run of one source of a sync (sid "" is the first)
// and starts it. While a run of the same source is going, a push or schedule
// asks for one more run after it; a manual run is refused. Sources of one
// sync run side by side, each with its own cache.
func (h *Hub) startSync(id, sid, trigger, by string) (*store.SyncRun, error) {
	var run *store.SyncRun
	var err error
	var dropped []string
	busy := false
	h.db.Update(func(s *store.State) {
		x := syncByID(s, id)
		if x == nil {
			err = errors.New("sync not found")
			return
		}
		if _, ok := x.Part(sid); !ok {
			err = errors.New("the sync has no such source")
			return
		}
		if x.Disabled && trigger != "manual" {
			err = errors.New("the sync is turned off")
			return
		}
		if l := lastOf(x, sid); runBusy(l) {
			busy = true
			cp := *l
			run = &cp
			return
		}
		x.Next++
		r := &store.SyncRun{ID: store.NewID(), Number: x.Next, Src: sid, Status: "queued", Trigger: trigger, By: by, Queued: time.Now()}
		x.Runs = append([]*store.SyncRun{r}, x.Runs...)
		if len(x.Runs) > store.SyncRunsKept {
			for _, old := range x.Runs[store.SyncRunsKept:] {
				dropped = append(dropped, old.ID)
			}
			x.Runs = x.Runs[:store.SyncRunsKept]
		}
		cp := *r
		run = &cp
	})
	if err != nil {
		return nil, err
	}
	if busy {
		if trigger == "manual" {
			return nil, errors.New("the sync is already running")
		}
		syncs.mu.Lock()
		syncs.again[liveKey(id, sid)] = trigger
		syncs.mu.Unlock()
		return run, nil
	}
	for _, rid := range dropped {
		os.Remove(h.db.LogPath(rid))
	}
	go h.runSync(id, sid, run.ID)
	return run, nil
}

// setRun changes the run under the state lock.
func (h *Hub) setRun(id, runID string, fn func(x *store.Sync, r *store.SyncRun)) {
	h.db.Update(func(s *store.State) {
		if x := syncByID(s, id); x != nil {
			for _, r := range x.Runs {
				if r.ID == runID {
					fn(x, r)
					return
				}
			}
		}
	})
}

func (h *Hub) runSync(id, sid, runID string) {
	ctx, cancel := context.WithTimeout(context.Background(), syncTimeout)
	defer cancel()
	key := liveKey(id, sid)
	syncs.mu.Lock()
	syncs.cancel[key] = cancel
	syncs.mu.Unlock()
	defer func() {
		syncs.mu.Lock()
		delete(syncs.cancel, key)
		next := syncs.again[key]
		delete(syncs.again, key)
		syncs.mu.Unlock()
		if next != "" {
			h.startSync(id, sid, next, "")
		}
	}()
	logf := func(line string) { h.logs.Append(runID, line) }
	l := gitsync.NewLog(logf)
	defer h.logs.Close(runID)

	select {
	case syncSem <- struct{}{}:
	case <-ctx.Done():
		h.endRun(id, runID, l, nil, ctx.Err())
		return
	default:
		l.Printf("Waiting for another sync to finish")
		select {
		case syncSem <- struct{}{}:
		case <-ctx.Done():
			h.endRun(id, runID, l, nil, ctx.Err())
			return
		}
	}
	defer func() { <-syncSem }()

	// x is the sync as this source sees it: its repository as Source, its
	// target branch and folder, its own last commits
	var x store.Sync
	many := false
	h.setRun(id, runID, func(s *store.Sync, r *store.SyncRun) {
		p, ok := s.Part(sid)
		if !ok {
			return // the source was removed meanwhile
		}
		r.Status, r.Started = "running", time.Now()
		if s.Kind == "git" && s.CommitAs != nil {
			r.As = s.CommitAs.Who()
		}
		x, many = p, len(s.More) > 0
	})
	if x.ID == "" {
		h.endRun(id, runID, l, nil, errors.New("the sync or this source was removed"))
		return
	}
	h.syncAlert(id, runID, true)
	if many {
		l.Printf("Run of %s started on the hub, for source %s · %s", x.Name, repoName(x.Source.Repo), x.Source.Branch)
	} else {
		l.Printf("Run of %s started on the hub", x.Name)
	}
	var res gitsync.Result
	var err error
	if x.Kind == "git" {
		res, err = h.runGitSync(ctx, x, sid, l)
	} else {
		res, err = h.runArchive(ctx, x, sid, runID, l)
	}
	h.endRun(id, runID, l, &res, err)
}

func (h *Hub) runGitSync(ctx context.Context, x store.Sync, sid string, l *gitsync.Log) (gitsync.Result, error) {
	src, err := h.syncRepo(x.Source, false)
	if err != nil {
		return gitsync.Result{}, fmt.Errorf("source: %w", err)
	}
	dst, err := h.syncRepo(x.Target, true)
	if err != nil {
		return gitsync.Result{}, fmt.Errorf("target: %w", err)
	}
	l.Mask(src.Token)
	l.Mask(dst.Token)
	if ca := x.CommitAs; ca != nil {
		mode := "stops when the target was changed outside Dockup"
		if x.Force {
			mode = "commits on top even when the target was changed outside Dockup"
		}
		l.Printf("%s %s → %s %s, one commit as %s, %s", x.Source.Repo, x.Source.Branch, x.Target.Repo, x.Target.Branch, ca.Who(), mode)
		id := gitsync.Identity{Name: ca.Name, Email: ca.Email, CommitterName: ca.CommitterName, CommitterEmail: ca.CommitterEmail,
			Message: ca.Message, Repo: repoName(x.Source.Repo)}
		return gitsync.Commit(ctx, h.syncCacheFor(x.ID, sid), src, dst, id, x.LastMade, x.Force, l)
	}
	mode := "fast-forward only"
	if x.Force {
		mode = "mirror (overwrites the target)"
	}
	l.Printf("%s %s → %s %s, %s", x.Source.Repo, x.Source.Branch, x.Target.Repo, x.Target.Branch, mode)
	return gitsync.Branch(ctx, h.syncCacheFor(x.ID, sid), src, dst, x.Force, l)
}

func (h *Hub) runArchive(ctx context.Context, x store.Sync, sid, runID string, l *gitsync.Log) (gitsync.Result, error) {
	src, err := h.syncRepo(x.Source, false)
	if err != nil {
		return gitsync.Result{}, fmt.Errorf("source: %w", err)
	}
	l.Mask(src.Token)
	if err := os.MkdirAll(h.syncTmp(), 0o750); err != nil {
		return gitsync.Result{}, err
	}
	tmp := filepath.Join(h.syncTmp(), runID+"."+x.Format)
	defer os.Remove(tmp)
	repoName := strings.TrimSuffix(filepath.Base(strings.TrimSuffix(x.Source.Repo, "/")), ".git")
	if i := strings.LastIndex(repoName, ":"); i >= 0 {
		repoName = repoName[i+1:]
	}
	slug := func(v string) string { return strings.Trim(reSlug.ReplaceAllString(v, "-"), "-.") }
	prefix := slug(repoName) + "-" + slug(x.Source.Branch)
	res, err := gitsync.Archive(ctx, h.syncCacheFor(x.ID, sid), src, x.Format, prefix, tmp, l)
	if err != nil {
		return res, err
	}
	fi, err := os.Stat(tmp)
	if err != nil {
		return res, err
	}
	if len(res.Commit) < 7 {
		return res, errors.New("git gave no commit for the source branch")
	}
	name := prefix + "-" + time.Now().UTC().Format("20060102-150405") + "-" + res.Commit[:7] + "." + x.Format
	ctype := "application/zip"
	if x.Format == "tar.gz" {
		ctype = "application/gzip"
	}
	h.setRun(x.ID, runID, func(_ *store.Sync, r *store.SyncRun) { r.File, r.Size = name, fi.Size() })
	var sent []store.SyncSent
	failed := 0
	for _, d := range x.Dests {
		var ref string
		err := h.withDest(d, func(up uploader) error {
			l.Printf("Uploading %s to %s", name, destName(d))
			var err error
			ref, err = up.put(ctx, name, tmp, ctype)
			return err
		})
		if err != nil {
			failed++
			msg := l.Clean(err.Error())
			l.Printf("Upload to %s failed: %s", destName(d), msg)
			sent = append(sent, store.SyncSent{Dest: d.ID, Err: msg})
			continue
		}
		l.Printf("Uploaded to %s", destName(d))
		sent = append(sent, store.SyncSent{Dest: d.ID, OK: true, Ref: ref})
		var number int
		h.setRun(x.ID, runID, func(s *store.Sync, r *store.SyncRun) {
			number = r.Number
			s.Uploads = append(s.Uploads, store.SyncUpload{Dest: d.ID, Src: sid, Ref: ref, Name: name, Size: fi.Size(), Run: number, Time: time.Now()})
		})
		h.prune(ctx, x.ID, sid, d, l)
	}
	h.setRun(x.ID, runID, func(_ *store.Sync, r *store.SyncRun) { r.Sent = sent })
	if failed == len(x.Dests) {
		return res, errors.New("no destination took the archive")
	}
	if failed > 0 {
		return res, fmt.Errorf("%d of %d destinations failed", failed, len(x.Dests))
	}
	return res, nil
}

// prune removes the oldest archives of one source at destination d beyond
// the sync's Keep. Only archives Dockup uploaded itself are ever removed.
func (h *Hub) prune(ctx context.Context, id, sid string, d store.SyncDest, l *gitsync.Log) {
	var old []store.SyncUpload
	h.db.View(func(s *store.State) {
		x := syncByID(s, id)
		if x == nil || x.Keep <= 0 {
			return
		}
		var mine []store.SyncUpload
		for _, u := range x.Uploads {
			if u.Dest == d.ID && u.Src == sid {
				mine = append(mine, u)
			}
		}
		if len(mine) > x.Keep {
			old = append(old, mine[:len(mine)-x.Keep]...)
		}
	})
	if len(old) == 0 {
		return
	}
	gone := map[string]bool{}
	h.withDest(d, func(up uploader) error {
		for _, u := range old {
			if err := up.remove(ctx, u.Ref); err != nil {
				l.Printf("Could not remove the old archive %s: %s", u.Name, l.Clean(err.Error()))
				continue
			}
			gone[u.Ref] = true
			l.Printf("Removed the old archive %s", u.Name)
		}
		return nil
	})
	h.db.Update(func(s *store.State) {
		if x := syncByID(s, id); x != nil {
			out := x.Uploads[:0]
			for _, u := range x.Uploads {
				if !(u.Dest == d.ID && u.Src == sid && gone[u.Ref]) {
					out = append(out, u)
				}
			}
			x.Uploads = out
		}
	})
}

func (h *Hub) endRun(id, runID string, l *gitsync.Log, res *gitsync.Result, err error) {
	status, reason := "success", ""
	if err != nil {
		status, reason = "failed", l.Clean(err.Error())
		if errors.Is(err, context.Canceled) {
			status, reason = "cancelled", "cancelled"
		} else if errors.Is(err, context.DeadlineExceeded) {
			reason = "took longer than an hour"
		}
		l.Printf("Failed: %s", reason)
	} else {
		l.Printf("Done")
	}
	h.setRun(id, runID, func(x *store.Sync, r *store.SyncRun) {
		r.Status, r.Reason, r.Finished = status, reason, time.Now()
		if r.Started.IsZero() {
			r.Started = r.Finished
		}
		if res != nil {
			r.Commit, r.Subject, r.Before, r.Result = res.Commit, res.Subject, res.Before, res.Kind
			r.Ahead, r.Dropped, r.Saved, r.Made = res.Ahead, res.Dropped, res.Saved, res.Made
		}
		if status == "success" && res != nil {
			var made *string
			if r.As != "" && x.CommitAs != nil && x.CommitAs.Who() == r.As {
				m := res.Made
				if m == "" {
					m = res.Before // already the same files
				}
				made = &m
			}
			x.SetLast(r.Src, res.Commit, made)
		}
	})
	h.syncAlert(id, runID, false)
}

// syncBoot fails the runs a restart cut short.
func (h *Hub) syncBoot() {
	var ended [][2]string
	h.db.Update(func(s *store.State) {
		for _, x := range s.Syncs {
			for _, r := range x.Runs {
				if r.Status == "running" || r.Status == "queued" {
					r.Status, r.Finished, r.Reason = "failed", time.Now(), "hub restarted while the sync was running"
					ended = append(ended, [2]string{x.ID, r.ID})
				}
			}
		}
	})
	os.RemoveAll(h.syncTmp())
	for _, c := range ended {
		h.syncAlert(c[0], c[1], false)
	}
}

// syncLoop runs scheduled syncs. A scheduled run only starts when the source
// branch moved since the last run that worked.
func (h *Hub) syncLoop(ctx context.Context) {
	cache := map[string]*cron.Schedule{}
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			key := now.Format("200601021504")
			if key == syncs.seen {
				continue
			}
			syncs.seen = key
			if on, _ := h.paused(); on {
				continue
			}
			var due []store.Sync
			h.db.View(func(s *store.State) {
				for _, x := range s.Syncs {
					if x.Cron == "" || x.Disabled {
						continue
					}
					sc := cache[x.Cron]
					if sc == nil {
						var err error
						if sc, err = cron.Parse(x.Cron); err != nil {
							continue
						}
						cache[x.Cron] = sc
					}
					if sc.Match(now) {
						due = append(due, *x)
					}
				}
			})
			for _, x := range due {
				go h.scheduledSync(x)
			}
		}
	}
}

// scheduledSync starts a run of each source of x that has new commits.
func (h *Hub) scheduledSync(x store.Sync) {
	for _, sid := range x.SourceIDs() {
		p, ok := x.Part(sid)
		if !ok {
			continue
		}
		go func(sid string, p store.Sync) {
			if p.LastCommit != "" {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				src, err := h.syncRepo(p.Source, false)
				if err == nil {
					l := gitsync.NewLog(nil)
					l.Mask(src.Token)
					if head, err := gitsync.Head(ctx, "", src, l); err == nil && head == p.LastCommit {
						return // nothing new on this source
					}
				}
			}
			h.startSync(x.ID, sid, "schedule", "")
		}(sid, p)
	}
}

// pushedSyncs starts the sync sources whose repository is full name
// (owner/name on GitHub) at branch, after a GitHub App push event.
func (h *Hub) pushedSyncs(fullName, branch string) int {
	n := 0
	for _, t := range h.syncsFor(fullName, branch) {
		if _, err := h.startSync(t[0], t[1], "push", "github"); err == nil {
			n++
		}
	}
	return n
}

// syncsFor lists the sync sources a push to fullName at branch starts, as
// {sync ID, source ID}.
func (h *Hub) syncsFor(fullName, branch string) [][2]string {
	var out [][2]string
	h.db.View(func(s *store.State) {
		for _, x := range s.Syncs {
			if !x.OnPush || x.Disabled {
				continue
			}
			for _, sid := range x.SourceIDs() {
				p, _ := x.Part(sid)
				if p.Source.Branch != branch {
					continue
				}
				if owner, name, ok := h.ghRepo(p.Source.Repo); ok && strings.EqualFold(owner+"/"+name, fullName) {
					out = append(out, [2]string{x.ID, sid})
				}
			}
		}
	})
	return out
}

// sameRepo says whether two repository addresses name the same repository,
// whatever their form (https, ssh, scp-like, with or without .git).
func sameRepo(a, b string) bool {
	a, b = strings.ToLower(repoName(a)), strings.ToLower(repoName(b))
	return a != "" && a == b
}

// POST /hooks/sync/{id}: the sync's own webhook, for any git host. Signed
// like a project webhook: a GitHub-style HMAC, or the token in a header or
// ?token=.
//
// On a sync with several sources, ?src=<id> picks one ("" or "1" the first).
// Without it, the push's repository and branch pick the sources it matches;
// a push that names no repository starts every source on that branch.
func (h *Hub) syncHook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var secret string
	var parts []store.Sync
	var sids []string
	h.db.View(func(s *store.State) {
		if x := syncByID(s, id); x != nil {
			secret = x.Webhook
			for _, sid := range x.SourceIDs() {
				p, _ := x.Part(sid)
				parts, sids = append(parts, p), append(sids, sid)
			}
		}
	})
	if secret == "" {
		fail(w, 401, "invalid webhook secret")
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	eq := func(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) }
	okAuth := false
	if sig := r.Header.Get("X-Hub-Signature-256"); sig != "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		okAuth = eq(sig, "sha256="+hex.EncodeToString(mac.Sum(nil)))
	} else if t := firstNonEmpty(r.Header.Get("X-Gitlab-Token"), r.Header.Get("X-Webhook-Token"), r.URL.Query().Get("token")); t != "" {
		okAuth = eq(t, secret)
	}
	if !okAuth {
		fail(w, 401, "invalid webhook secret")
		return
	}
	if r.Header.Get("X-GitHub-Event") == "ping" {
		writeJSON(w, 200, map[string]string{"ok": "pong"})
		return
	}
	var payload struct {
		Ref  string `json:"ref"`
		Repo struct {
			FullName string `json:"full_name"`
			Clone    string `json:"clone_url"`
			SSH      string `json:"ssh_url"`
			HTML     string `json:"html_url"`
			HTTP     string `json:"git_http_url"` // GitLab
			SSH2     string `json:"git_ssh_url"`  // GitLab
		} `json:"repository"`
		Project struct { // GitLab
			HTTP string `json:"git_http_url"`
			SSH  string `json:"git_ssh_url"`
			Web  string `json:"web_url"`
		} `json:"project"`
	}
	json.Unmarshal(body, &payload)
	var urls []string
	for _, u := range []string{payload.Repo.Clone, payload.Repo.SSH, payload.Repo.HTML, payload.Repo.HTTP, payload.Repo.SSH2, payload.Project.HTTP, payload.Project.SSH, payload.Project.Web} {
		if u != "" {
			urls = append(urls, u)
		}
	}
	pick, picked := r.URL.Query()["src"]
	var hit []string
	for i, p := range parts {
		if picked {
			want := pick[0]
			if want == "1" {
				want = ""
			}
			if sids[i] != want {
				continue
			}
		}
		if payload.Ref != "" && payload.Ref != "refs/heads/"+p.Source.Branch {
			continue
		}
		if !picked && len(urls) > 0 {
			match := false
			for _, u := range urls {
				match = match || sameRepo(u, p.Source.Repo)
			}
			if payload.Repo.FullName != "" && strings.HasSuffix(strings.ToLower(repoName(p.Source.Repo)), "/"+strings.ToLower(payload.Repo.FullName)) {
				match = true
			}
			// a sync with one source keeps working when the host names its
			// repository another way
			if !match && len(parts) > 1 {
				continue
			}
		}
		hit = append(hit, sids[i])
	}
	if len(hit) == 0 {
		writeJSON(w, 200, map[string]string{"skipped": "no source of this sync is that repository and branch"})
		return
	}
	if on, why := h.paused(); on {
		fail(w, 503, pausedMsg(why))
		return
	}
	var nums []int
	var err error
	for _, sid := range hit {
		run, e := h.startSync(id, sid, "webhook", "")
		if e != nil {
			err = e
			continue
		}
		nums = append(nums, run.Number)
	}
	if len(nums) == 0 {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "run": nums[0], "runs": nums})
}
