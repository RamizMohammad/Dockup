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
	cancel map[string]context.CancelFunc // sync ID -> running run
	again  map[string]string             // sync ID -> trigger of the run to start next
	seen   string                        // last minute the schedule was checked
}

var syncs = &syncLive{cancel: map[string]context.CancelFunc{}, again: map[string]string{}}

func (h *Hub) syncCache(id string) string { return filepath.Join(h.cfg.DataDir, "sync", id) }
func (h *Hub) syncTmp() string            { return filepath.Join(h.cfg.DataDir, "work", "sync-tmp") }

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
}

func (h *Hub) syncView(s *store.State, x *store.Sync, u *store.User, r *http.Request, full bool) syncView {
	v := syncView{Sync: *x}
	v.Sync.Webhook = ""
	if u.HubRole() == "admin" && x.Webhook != "" {
		v.WebhookURL = h.baseURL(r) + "/hooks/sync/" + x.ID + "?token=" + x.Webhook
	}
	if len(x.Runs) > 0 {
		last := *x.Runs[0]
		v.Last = &last
		v.Running = last.Status == "running" || last.Status == "queued"
	}
	if !full {
		v.Sync.Runs, v.Sync.Uploads = nil, nil
	} else {
		v.Sync.Runs = append([]*store.SyncRun{}, x.Runs...)
		v.Sync.Uploads = append([]store.SyncUpload{}, x.Uploads...)
	}
	v.Sync.Dests = append([]store.SyncDest{}, x.Dests...)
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
		// a different source or destination starts the archive count afresh
		if x.Source.Repo != in.Source.Repo || x.Source.Branch != in.Source.Branch {
			x.LastCommit = ""
		}
		// Commit as starts afresh on another target, or when it is turned on or off
		if x.Target.Repo != in.Target.Repo || x.Target.Branch != in.Target.Branch || (x.CommitAs == nil) != (in.CommitAs == nil) {
			x.LastMade = ""
		}
		if in.CommitAs == nil {
			x.LastMade = ""
		}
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
		ups := x.Uploads[:0]
		for _, u := range x.Uploads {
			if keep[u.Dest] { // archives of a removed destination are no longer tracked (nor removed)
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
	var runs []string
	h.db.Update(func(s *store.State) {
		out := s.Syncs[:0]
		for _, x := range s.Syncs {
			if x.ID == id {
				name = x.Name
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
	if c := syncs.cancel[id]; c != nil {
		c()
	}
	delete(syncs.again, id)
	syncs.mu.Unlock()
	go func() {
		time.Sleep(3 * time.Second) // let a cancelled run let go of its files
		os.RemoveAll(h.syncCache(id))
		for _, rid := range runs {
			os.Remove(h.db.LogPath(rid))
		}
	}()
	h.audit(r, u.Login, "sync.delete", name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /api/syncs/{id}/run
func (h *Hub) runSyncNow(w http.ResponseWriter, r *http.Request, u *store.User) {
	run, err := h.startSync(r.PathValue("id"), "manual", u.Login)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.audit(r, u.Login, "sync.run", r.PathValue("id"))
	writeJSON(w, 200, run)
}

// POST /api/syncs/{id}/cancel
func (h *Hub) cancelSync(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	syncs.mu.Lock()
	c := syncs.cancel[id]
	delete(syncs.again, id)
	syncs.mu.Unlock()
	if c == nil {
		fail(w, 400, "the sync is not running")
		return
	}
	c()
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
		case head == "" && what == "Source":
			add(what, fmt.Errorf("branch %s was not found", sr.Branch), "")
		case head == "":
			add(what, nil, "reached; branch "+sr.Branch+" does not exist yet and will be created")
		default:
			add(what, nil, "reached; "+sr.Branch+" is at "+head[:7])
		}
	}
	repo("Source", in.Source, false)
	if in.Kind == "git" {
		repo("Target", in.Target, true)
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

func (u uploader) put(ctx context.Context, name, path, ctype string) (string, error) {
	if u.kind == "s3" {
		key := name
		if u.dest.Prefix != "" {
			key = u.dest.Prefix + "/" + name
		}
		return key, u.s3.Put(ctx, key, path, ctype)
	}
	return u.drive.Put(ctx, name, path, ctype)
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
		return "S3 " + p
	}
	return "Drive folder " + d.Folder
}

// ---------------- running ----------------

// startSync records a new run and starts it. While a run of the same sync
// is going, a push or schedule asks for one more run after it; a manual run
// is refused.
func (h *Hub) startSync(id, trigger, by string) (*store.SyncRun, error) {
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
		if x.Disabled && trigger != "manual" {
			err = errors.New("the sync is turned off")
			return
		}
		if len(x.Runs) > 0 && (x.Runs[0].Status == "running" || x.Runs[0].Status == "queued") {
			busy = true
			cp := *x.Runs[0]
			run = &cp
			return
		}
		x.Next++
		r := &store.SyncRun{ID: store.NewID(), Number: x.Next, Status: "queued", Trigger: trigger, By: by, Queued: time.Now()}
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
		syncs.again[id] = trigger
		syncs.mu.Unlock()
		return run, nil
	}
	for _, rid := range dropped {
		os.Remove(h.db.LogPath(rid))
	}
	go h.runSync(id, run.ID)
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

func (h *Hub) runSync(id, runID string) {
	ctx, cancel := context.WithTimeout(context.Background(), syncTimeout)
	defer cancel()
	syncs.mu.Lock()
	syncs.cancel[id] = cancel
	syncs.mu.Unlock()
	defer func() {
		syncs.mu.Lock()
		delete(syncs.cancel, id)
		next := syncs.again[id]
		delete(syncs.again, id)
		syncs.mu.Unlock()
		if next != "" {
			h.startSync(id, next, "")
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

	var x store.Sync
	h.setRun(id, runID, func(s *store.Sync, r *store.SyncRun) {
		r.Status, r.Started = "running", time.Now()
		if s.Kind == "git" && s.CommitAs != nil {
			r.As = s.CommitAs.Who()
		}
		x = *s
		if s.CommitAs != nil {
			ca := *s.CommitAs
			x.CommitAs = &ca
		}
		x.Dests = append([]store.SyncDest{}, s.Dests...)
	})
	if x.ID == "" {
		return // deleted meanwhile
	}
	h.syncAlert(id, runID, true)
	l.Printf("Run of %s started on the hub", x.Name)
	var res gitsync.Result
	var err error
	if x.Kind == "git" {
		res, err = h.runGitSync(ctx, x, l)
	} else {
		res, err = h.runArchive(ctx, x, runID, l)
	}
	h.endRun(id, runID, l, &res, err)
}

func (h *Hub) runGitSync(ctx context.Context, x store.Sync, l *gitsync.Log) (gitsync.Result, error) {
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
		return gitsync.Commit(ctx, h.syncCache(x.ID), src, dst, id, x.LastMade, x.Force, l)
	}
	mode := "fast-forward only"
	if x.Force {
		mode = "mirror (overwrites the target)"
	}
	l.Printf("%s %s → %s %s, %s", x.Source.Repo, x.Source.Branch, x.Target.Repo, x.Target.Branch, mode)
	return gitsync.Branch(ctx, h.syncCache(x.ID), src, dst, x.Force, l)
}

func (h *Hub) runArchive(ctx context.Context, x store.Sync, runID string, l *gitsync.Log) (gitsync.Result, error) {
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
	res, err := gitsync.Archive(ctx, h.syncCache(x.ID), src, x.Format, prefix, tmp, l)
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
			s.Uploads = append(s.Uploads, store.SyncUpload{Dest: d.ID, Ref: ref, Name: name, Size: fi.Size(), Run: number, Time: time.Now()})
		})
		h.prune(ctx, x.ID, d, l)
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

// prune removes the oldest archives of destination d beyond the sync's Keep.
// Only archives Dockup uploaded itself are ever removed.
func (h *Hub) prune(ctx context.Context, id string, d store.SyncDest, l *gitsync.Log) {
	var old []store.SyncUpload
	h.db.View(func(s *store.State) {
		x := syncByID(s, id)
		if x == nil || x.Keep <= 0 {
			return
		}
		var mine []store.SyncUpload
		for _, u := range x.Uploads {
			if u.Dest == d.ID {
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
				if !(u.Dest == d.ID && gone[u.Ref]) {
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
			x.LastCommit = res.Commit
			if r.As != "" && x.CommitAs != nil && x.CommitAs.Who() == r.As {
				x.LastMade = res.Made
				if x.LastMade == "" {
					x.LastMade = res.Before // already the same files
				}
			}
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

func (h *Hub) scheduledSync(x store.Sync) {
	if x.LastCommit != "" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		src, err := h.syncRepo(x.Source, false)
		if err == nil {
			l := gitsync.NewLog(nil)
			l.Mask(src.Token)
			if head, err := gitsync.Head(ctx, "", src, l); err == nil && head == x.LastCommit {
				return // nothing new on the source
			}
		}
	}
	h.startSync(x.ID, "schedule", "")
}

// pushedSyncs starts the syncs whose source is repo full name (owner/name on
// GitHub) at branch, after a GitHub App push event.
func (h *Hub) pushedSyncs(fullName, branch string) int {
	n := 0
	for _, id := range h.syncsFor(fullName, branch) {
		if _, err := h.startSync(id, "push", "github"); err == nil {
			n++
		}
	}
	return n
}

// syncsFor lists the syncs a push to fullName at branch starts.
func (h *Hub) syncsFor(fullName, branch string) []string {
	var ids []string
	h.db.View(func(s *store.State) {
		for _, x := range s.Syncs {
			if !x.OnPush || x.Disabled || x.Source.Branch != branch {
				continue
			}
			if owner, name, ok := h.ghRepo(x.Source.Repo); ok && strings.EqualFold(owner+"/"+name, fullName) {
				ids = append(ids, x.ID)
			}
		}
	})
	return ids
}

// POST /hooks/sync/{id}: the sync's own webhook, for any git host. Signed
// like a project webhook: a GitHub-style HMAC, or the token in a header or
// ?token=.
func (h *Hub) syncHook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var secret, branch string
	h.db.View(func(s *store.State) {
		if x := syncByID(s, id); x != nil {
			secret, branch = x.Webhook, x.Source.Branch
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
		Ref string `json:"ref"`
	}
	json.Unmarshal(body, &payload)
	if payload.Ref != "" && payload.Ref != "refs/heads/"+branch {
		writeJSON(w, 200, map[string]string{"skipped": "other branch"})
		return
	}
	if on, why := h.paused(); on {
		fail(w, 503, pausedMsg(why))
		return
	}
	run, err := h.startSync(id, "webhook", "")
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "run": run.Number})
}
