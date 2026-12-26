package hub

// The Backup & move section of System Settings, and its API.

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/backup"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// packWait is a request for an agent's server files, waiting for its upload.
type packWait struct {
	serverID string
	w        io.Writer
	done     chan packResult
}

type packResult struct {
	rep runner.PackReport
	err error
}

func (h *Hub) backupTmp() string { return filepath.Join(h.cfg.DataDir, "backups-tmp") }

// cleanBackupTmp removes downloads older than 15 minutes.
func (h *Hub) cleanBackupTmp() {
	ents, _ := os.ReadDir(h.backupTmp())
	for _, e := range ents {
		if fi, err := e.Info(); err == nil && time.Since(fi.ModTime()) > 15*time.Minute {
			os.Remove(filepath.Join(h.backupTmp(), e.Name()))
		}
	}
}

// confirmWho asks a person who signed in with a cookie to prove it is them
// again: their authenticator code if they use one, else their password.
// Accounts with neither (single sign-on only) need nothing more.
func (h *Hub) confirmWho(r *http.Request, u *store.User, confirm string) error {
	if sessionID(r) == "" {
		return nil // an API token
	}
	if h.limited("confirm|"+u.ID, 10) {
		return fmt.Errorf("too many attempts, try again in 15 minutes")
	}
	ok := true
	switch {
	case u.HasTOTP():
		ok, _, _ = h.useSecondFactor(u.ID, confirm)
	case u.Allows("password") && u.PassHash != "":
		ok = checkPassword(confirm, u.PassHash)
	}
	if !ok {
		h.hit("confirm|"+u.ID, 10, 15*time.Minute)
		if u.HasTOTP() {
			return fmt.Errorf("that authenticator code does not match")
		}
		return fmt.Errorf("that password does not match")
	}
	h.clearHits("confirm|" + u.ID)
	return nil
}

func confirmKind(u *store.User) string {
	switch {
	case u.HasTOTP():
		return "code"
	case u.Allows("password") && u.PassHash != "":
		return "password"
	}
	return ""
}

func dirSize(p string) int64 {
	var n int64
	filepath.Walk(p, func(_ string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() {
			n += fi.Size()
		}
		return nil
	})
	return n
}

// GET /api/backup
func (h *Hub) backupInfo(w http.ResponseWriter, r *http.Request, u *store.User) {
	type srv struct {
		ID     string    `json:"id"`
		Name   string    `json:"name"`
		Local  bool      `json:"local"`
		Online bool      `json:"online"`
		Paths  int       `json:"paths"`
		Files  time.Time `json:"files"`
	}
	var servers []srv
	var in store.Instance
	var recs []*store.BackupRecord
	h.db.View(func(s *store.State) {
		if s.Instance != nil {
			in = *s.Instance
		}
		for _, sv := range s.Servers {
			servers = append(servers, srv{ID: sv.ID, Name: sv.Name, Local: sv.Local, Paths: len(serverPaths(s, sv.ID)), Files: sv.Files})
		}
		for i := len(s.Backups) - 1; i >= 0 && len(recs) < 10; i-- {
			c := *s.Backups[i]
			recs = append(recs, &c)
		}
	})
	h.mu.Lock()
	for i := range servers {
		servers[i].Online = servers[i].Local || h.agents[servers[i].ID] != nil
	}
	h.mu.Unlock()
	st, _ := os.Stat(filepath.Join(h.cfg.DataDir, "state.json"))
	var stSize int64
	if st != nil {
		stSize = st.Size()
	}
	writeJSON(w, 200, map[string]any{"instance": in, "servers": servers, "backups": recs, "confirm": confirmKind(u),
		"sizes":   map[string]int64{"state": stSize, "history": h.db.HistorySize(), "logs": dirSize(filepath.Join(h.cfg.DataDir, "logs")), "logos": dirSize(filepath.Join(h.cfg.DataDir, "logos"))},
		"version": h.cfg.Version, "minPassphrase": backup.MinPassphrase})
}

// source is a running hub as a backup source.
func (h *Hub) source() backupSource {
	key := h.db.Key()
	return backupSource{db: h.db, dataDir: h.cfg.DataDir, version: h.cfg.Version, url: h.cfg.PublicURL,
		collect: h.collectAgent,
		keep: func(sv store.Server, tarFile string) {
			if sealServerFiles(h.cfg.DataDir, key, sv.ID, tarFile) == nil {
				h.db.Update(func(s *store.State) {
					if x := h.serverByID(s, sv.ID); x != nil {
						x.Files = time.Now()
					}
				})
			}
		}}
}

// POST /api/backup: makes a backup. With a session it is kept for a short
// while and downloaded from /api/backup/file/{id}; with an API token
// (?download=1) the file is the answer itself.
func (h *Hub) createBackup(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Passphrase  string `json:"passphrase"`
		History     bool   `json:"history"`
		Logs        bool   `json:"logs"`
		ServerFiles bool   `json:"serverFiles"`
		Confirm     string `json:"confirm"`
	}
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	if len(b.Passphrase) < backup.MinPassphrase {
		fail(w, 400, fmt.Sprintf("use a passphrase of at least %d characters", backup.MinPassphrase))
		return
	}
	if err := h.confirmWho(r, u, b.Confirm); err != nil {
		fail(w, 403, err.Error())
		return
	}
	if !h.backupMu.TryLock() {
		fail(w, 409, "a backup or restore is already running")
		return
	}
	defer h.backupMu.Unlock()
	o := backup.Options{History: b.History, Logs: b.Logs, ServerFiles: b.ServerFiles}
	name := fmt.Sprintf("dockup-%s-%s.dockup", safeFileName(h.instanceHost()), time.Now().Format("2006-01-02-1504"))
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	record := func(size int64) {
		h.db.Update(func(s *store.State) {
			s.Backups = append(s.Backups, &store.BackupRecord{Time: time.Now(), By: u.Login, Name: name, Size: size, History: o.History, Logs: o.Logs, Files: o.ServerFiles})
			if len(s.Backups) > 50 {
				s.Backups = s.Backups[len(s.Backups)-50:]
			}
		})
		h.audit(r, u.Login, "settings.backup", fmt.Sprintf("%s (%d KB)", name, size>>10))
	}
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		cw := &countWriter{w: w}
		if _, err := makeBackup(ctx, h.source(), cw, b.Passphrase, o); err != nil {
			if cw.n == 0 {
				fail(w, 500, err.Error())
			}
			return
		}
		record(cw.n)
		return
	}
	h.cleanBackupTmp()
	if err := os.MkdirAll(h.backupTmp(), 0o700); err != nil {
		fail(w, 500, err.Error())
		return
	}
	id := store.NewID()
	p := filepath.Join(h.backupTmp(), id)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	m, err := makeBackup(ctx, h.source(), f, b.Passphrase, o)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(p)
		fail(w, 500, "backup failed: "+err.Error())
		return
	}
	fi, _ := os.Stat(p)
	record(fi.Size())
	os.WriteFile(p+".name", []byte(name), 0o600)
	writeJSON(w, 200, map[string]any{"id": id, "name": name, "size": fi.Size(), "servers": m.Servers, "files": len(m.Files)})
}

type countWriter struct {
	w io.Writer
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// GET /api/backup/file/{id}
func (h *Hub) backupFile(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	if !store.ValidID(id) {
		fail(w, 404, "not found")
		return
	}
	p := filepath.Join(h.backupTmp(), id)
	f, err := os.Open(p)
	if err != nil {
		fail(w, 404, "this download has expired: make the backup again")
		return
	}
	defer f.Close()
	name, _ := os.ReadFile(p + ".name")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeFileName(strings.TrimSuffix(string(name), ".dockup"))+`.dockup"`)
	fi, _ := f.Stat()
	http.ServeContent(w, r, "", fi.ModTime(), f)
}

func (h *Hub) instanceHost() string {
	host := ""
	h.db.View(func(s *store.State) {
		if s.Instance != nil {
			host = s.Instance.Host
		}
	})
	return host
}

func safeFileName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "hub"
	}
	return b.String()
}

// collectAgent asks an agent to pack its server files and waits for the
// upload, which lands in w.
func (h *Hub) collectAgent(ctx context.Context, sv store.Server, paths []runner.PackPath, w io.Writer) (runner.PackReport, error) {
	h.mu.Lock()
	ac := h.agents[sv.ID]
	h.mu.Unlock()
	if ac == nil {
		return runner.PackReport{}, errors.New("offline, so its files were not collected")
	}
	if sv.Version != "" && !sameVersion(sv.Version, h.cfg.Version) {
		return runner.PackReport{}, fmt.Errorf("runs Dockup %s: update it to %s to collect its files", sv.Version, h.cfg.Version)
	}
	id := store.NewID()
	pw := &packWait{serverID: sv.ID, w: w, done: make(chan packResult, 1)}
	h.mu.Lock()
	h.packs[id] = pw
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.packs, id)
		h.mu.Unlock()
	}()
	if !ac.send("pack", map[string]any{"id": id, "paths": paths}) {
		return runner.PackReport{}, errors.New("the agent did not take the request")
	}
	t := time.NewTimer(5 * time.Minute)
	defer t.Stop()
	select {
	case res := <-pw.done:
		return res.rep, res.err
	case <-t.C:
		return runner.PackReport{}, errors.New("the agent did not send its files within 5 minutes")
	case <-ctx.Done():
		return runner.PackReport{}, ctx.Err()
	}
}

// POST /api/agent/files/{id}: an agent's packed server files (a tar), with
// its report in X-Pack-Report or its error in X-Pack-Error.
func (h *Hub) agentFiles(w http.ResponseWriter, r *http.Request) {
	sv := h.agentAuth(r)
	if sv == nil {
		fail(w, 401, "bad agent token")
		return
	}
	id := r.PathValue("id")
	h.mu.Lock()
	pw := h.packs[id]
	h.mu.Unlock()
	if pw == nil || pw.serverID != sv.ID {
		fail(w, 404, "no such request")
		return
	}
	var res packResult
	if e := r.Header.Get("X-Pack-Error"); e != "" {
		res.err = errors.New(e)
	} else {
		if b, err := base64.StdEncoding.DecodeString(r.Header.Get("X-Pack-Report")); err == nil {
			json.Unmarshal(b, &res.rep)
		}
		if _, err := io.Copy(pw.w, io.LimitReader(r.Body, 8<<30)); err != nil {
			res.err = fmt.Errorf("upload broke off: %v", err)
		}
	}
	select {
	case pw.done <- res:
	default:
	}
	writeJSON(w, 200, map[string]bool{"ok": res.err == nil})
}

// POST /api/restore: restores a backup into a fresh hub. The body is the
// backup file; the setup code and the passphrase (base64) come in headers.
func (h *Hub) handleRestore(w http.ResponseWriter, r *http.Request) {
	if h.hit("restore|"+h.clientIP(r), 10, 10*time.Minute) {
		fail(w, 429, "too many attempts, try later")
		return
	}
	h.mu.Lock()
	code := h.setupCode
	h.mu.Unlock()
	norm := func(v string) string { return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(v), "-", "")) }
	if code == "" {
		fail(w, 409, "this hub is already set up: a backup can only be restored into a fresh hub")
		return
	}
	if subtle.ConstantTimeCompare([]byte(norm(r.Header.Get("X-Setup-Code"))), []byte(norm(code))) != 1 {
		fail(w, 403, "invalid setup code: see the hub log (docker logs dockup) or <data dir>/setup-code")
		return
	}
	pb, err := base64.StdEncoding.DecodeString(r.Header.Get("X-Passphrase"))
	if err != nil || len(pb) == 0 {
		fail(w, 400, "enter the backup's passphrase")
		return
	}
	if !h.backupMu.TryLock() {
		fail(w, 409, "a restore is already running")
		return
	}
	defer h.backupMu.Unlock()
	stage, err := os.MkdirTemp(h.cfg.DataDir, ".restore-*")
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer os.RemoveAll(stage)
	m, err := backup.Extract(r.Body, string(pb), stage, restoreLimit)
	if err != nil {
		switch {
		case errors.Is(err, backup.ErrPassphrase):
			fail(w, 403, err.Error())
		default:
			fail(w, 400, err.Error())
		}
		return
	}
	rep, err := installBackup(r.Context(), stage, m, h.cfg.DataDir, h.cfg.Version, false)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if err := h.db.Reload(); err != nil {
		fail(w, 500, "the backup was written but could not be loaded: restart the hub. "+err.Error())
		return
	}
	h.checkMoved()
	h.initSetupCode()
	h.local.ResumeScalers()
	h.audit(r, "", "settings.restore", fmt.Sprintf("backup of %s from %s (%s)", m.Host, m.Created.Format(time.RFC3339), m.Version))
	log.Printf("restored the backup of %s made %s by Dockup %s", m.Host, m.Created.Format(time.RFC3339), m.Version)
	writeJSON(w, 200, rep)
}
