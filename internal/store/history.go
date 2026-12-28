package store

// Build history and the audit log live in history.db (SQLite, pure Go, no
// CGO) instead of state.json. The state keeps only a live set of builds in
// memory: every active build (awaiting approval, queued or running) plus
// the newest LiveFinished finished builds of each project. Flush saves changed live builds to the
// database and then lets older finished ones go; reads that need more go to
// the database.

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

// HistoryFile is the build history database in the data folder.
const HistoryFile = "history.db"

// LiveFinished is how many finished builds of each project stay in memory.
const LiveFinished = 25

// AuditKeep is how many audit entries are kept.
const AuditKeep = 5000

// PreSQLiteFile is the state.json from before the move to SQLite, kept once
// as it was, so the history can be brought back by hand.
const PreSQLiteFile = "state.json.pre-sqlite"

const historySchema = `
CREATE TABLE IF NOT EXISTS builds (
	id         TEXT PRIMARY KEY,
	project_id TEXT NOT NULL,
	number     INTEGER NOT NULL,
	action     TEXT NOT NULL,
	status     TEXT NOT NULL,
	trigger_by TEXT NOT NULL DEFAULT '',
	commit_sha TEXT NOT NULL DEFAULT '',
	server_id  TEXT NOT NULL DEFAULT '',
	queued     INTEGER NOT NULL DEFAULT 0,
	finished   INTEGER NOT NULL DEFAULT 0,
	data       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS builds_project ON builds(project_id, number);
CREATE INDEX IF NOT EXISTS builds_queued ON builds(queued);
CREATE INDEX IF NOT EXISTS builds_deploys ON builds(project_id, action, queued);
CREATE TABLE IF NOT EXISTS audit (
	id     INTEGER PRIMARY KEY AUTOINCREMENT,
	time   INTEGER NOT NULL,
	user   TEXT NOT NULL DEFAULT '',
	action TEXT NOT NULL DEFAULT '',
	target TEXT NOT NULL DEFAULT '',
	ip     TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS snapshots (
	hash    TEXT PRIMARY KEY,
	data    BLOB NOT NULL,
	created INTEGER NOT NULL
);
`

type history struct {
	db     *sql.DB
	audits int          // inserts since the last trim of the audit log
	pruned atomic.Int64 // when unused snapshots were last removed (unix seconds)
}

func openHistory(dir string) (*history, error) {
	p := filepath.Join(dir, HistoryFile)
	u := url.URL{Path: p} // a URI file name: escape what SQLite would read as a query
	db, err := sql.Open("sqlite", "file:"+u.EscapedPath()+"?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err := db.Exec(historySchema); err != nil {
		db.Close()
		return nil, err
	}
	for _, f := range []string{p, p + "-wal", p + "-shm"} {
		os.Chmod(f, 0o600)
	}
	return &history{db: db}, nil
}

func (h *history) close() {
	if h != nil && h.db != nil {
		h.db.Close()
	}
}

func nanos(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}

func buildHash(js []byte) [32]byte { return sha256.Sum256(js) }

// savedBuild is a build ready to write: its columns and its JSON.
type savedBuild struct {
	b  Build
	js []byte
}

func (h *history) put(bs []savedBuild) error {
	if len(bs) == 0 {
		return nil
	}
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	st, err := tx.Prepare(`INSERT INTO builds(id, project_id, number, action, status, trigger_by, commit_sha, server_id, queued, finished, data)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET project_id=excluded.project_id, number=excluded.number, action=excluded.action,
		status=excluded.status, trigger_by=excluded.trigger_by, commit_sha=excluded.commit_sha, server_id=excluded.server_id,
		queued=excluded.queued, finished=excluded.finished, data=excluded.data`)
	if err != nil {
		return err
	}
	defer st.Close()
	for _, x := range bs {
		b := x.b
		if _, err := st.Exec(b.ID, b.ProjectID, b.Number, b.Action, b.Status, b.Trigger, strings.ToLower(b.Commit), b.ServerID,
			nanos(b.Queued), nanos(b.Finished), string(x.js)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (h *history) del(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM builds WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (h *history) ids(query string, args ...any) []string {
	rows, err := h.db.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

// builds runs a query whose columns are id and data, skipping the IDs in
// skip (builds whose live copy wins).
func (h *history) builds(skip map[string]bool, query string, args ...any) ([]*Build, error) {
	rows, err := h.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Build
	for rows.Next() {
		var id string
		var data sql.RawBytes
		if err := rows.Scan(&id, &data); err != nil {
			return out, err
		}
		if skip[id] {
			continue
		}
		b := &Build{}
		if json.Unmarshal(data, b) == nil {
			out = append(out, b)
		}
	}
	return out, rows.Err()
}

// ActiveStatus reports whether a build with this status is not finished:
// waiting for approval, queued or running. Active builds always stay in
// memory.
func ActiveStatus(status string) bool {
	return status == "awaiting" || status == "queued" || status == "running"
}

// live loads what stays in memory: every active build and the newest
// LiveFinished other builds of each project.
func (h *history) live() ([]*Build, error) {
	bs, err := h.builds(nil, `SELECT id, data FROM (
		SELECT id, data, status, number, ROW_NUMBER() OVER (PARTITION BY project_id ORDER BY number DESC) AS n
		FROM builds WHERE status NOT IN ('awaiting', 'queued', 'running')
	) WHERE n <= ? ORDER BY number`, LiveFinished)
	if err != nil {
		return nil, err
	}
	active, err := h.builds(nil, `SELECT id, data FROM builds WHERE status IN ('awaiting', 'queued', 'running') ORDER BY queued`)
	if err != nil {
		return nil, err
	}
	all := append(bs, active...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Queued.Before(all[j].Queued) })
	return all, nil
}

func (h *history) addAudit(a Audit) error {
	_, err := h.db.Exec(`INSERT INTO audit(time, user, action, target, ip) VALUES(?,?,?,?,?)`, nanos(a.Time), a.User, a.Action, a.Target, a.IP)
	if err != nil {
		return err
	}
	if h.audits++; h.audits >= 100 {
		h.audits = 0
		h.db.Exec(`DELETE FROM audit WHERE id <= (SELECT MAX(id) FROM audit) - ?`, AuditKeep)
	}
	return nil
}

// audit calls fn for each entry, newest first, until fn returns false.
func (h *history) audit(fn func(Audit) bool) error {
	rows, err := h.db.Query(`SELECT time, user, action, target, ip FROM audit ORDER BY id DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a Audit
		var t int64
		if err := rows.Scan(&t, &a.User, &a.Action, &a.Target, &a.IP); err != nil {
			return err
		}
		if t != 0 {
			a.Time = time.Unix(0, t)
		}
		if !fn(a) {
			break
		}
	}
	return rows.Err()
}

// importState moves the builds and audit log that an older state.json held
// into the database. Builds are keyed by ID, so a second import is
// harmless; audit entries older than the newest one already here are left
// out for the same reason.
func (h *history) importState(builds []*Build, audit []*Audit) error {
	var bs []savedBuild
	for _, b := range builds {
		if b == nil || b.ID == "" {
			continue
		}
		js, err := json.Marshal(b)
		if err != nil {
			return err
		}
		bs = append(bs, savedBuild{*b, js})
	}
	if err := h.put(bs); err != nil {
		return err
	}
	if len(audit) == 0 {
		return nil
	}
	var newest int64
	h.db.QueryRow(`SELECT COALESCE(MAX(time), 0) FROM audit`).Scan(&newest)
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if len(audit) > AuditKeep {
		audit = audit[len(audit)-AuditKeep:]
	}
	for _, a := range audit {
		if a == nil || (newest != 0 && nanos(a.Time) <= newest) {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO audit(time, user, action, target, ip) VALUES(?,?,?,?,?)`, nanos(a.Time), a.User, a.Action, a.Target, a.IP); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---------------- Store API ----------------

// BuildQuery picks builds from the whole history, newest queued first.
type BuildQuery struct {
	Project string          // one project ("" = any)
	Visible map[string]bool // only these projects (nil = all)
	Since   time.Time       // queued or finished at or after Since (zero = any time)
	NoPolls bool            // leave out SCM polls
	// FailedPolls leaves out SCM polls that did not fail, as the build
	// lists show them.
	FailedPolls bool
	Limit       int // 0 = no limit
}

func (q *BuildQuery) match(b *Build) bool {
	if q.Project != "" && b.ProjectID != q.Project {
		return false
	}
	if q.Visible != nil && !q.Visible[b.ProjectID] {
		return false
	}
	if !q.Since.IsZero() && b.Queued.Before(q.Since) && b.Finished.Before(q.Since) {
		return false
	}
	if b.Action == "poll" && (q.NoPolls || (q.FailedPolls && b.Status != "failed")) {
		return false
	}
	return true
}

func newestFirst(bs []*Build) {
	sort.SliceStable(bs, func(i, j int) bool {
		if !bs[i].Queued.Equal(bs[j].Queued) {
			return bs[i].Queued.After(bs[j].Queued)
		}
		return bs[i].Number > bs[j].Number
	})
}

// Builds returns copies of the builds that match q, from memory and the
// database, newest queued first.
func (s *Store) Builds(q BuildQuery) []*Build {
	if q.Visible != nil && len(q.Visible) == 0 {
		return []*Build{}
	}
	var out []*Build
	liveIDs := map[string]bool{}
	s.mu.RLock()
	for _, b := range s.st.Builds {
		liveIDs[b.ID] = true
		if q.match(b) {
			c := *b
			out = append(out, &c)
		}
	}
	hist := s.hist
	s.mu.RUnlock()

	var where []string
	var args []any
	if q.Project != "" {
		where, args = append(where, "project_id = ?"), append(args, q.Project)
	}
	if q.Visible != nil {
		ph := make([]string, 0, len(q.Visible))
		for id, ok := range q.Visible {
			if ok {
				ph, args = append(ph, "?"), append(args, id)
			}
		}
		if len(ph) == 0 {
			return []*Build{}
		}
		where = append(where, "project_id IN ("+strings.Join(ph, ",")+")")
	}
	if !q.Since.IsZero() {
		where, args = append(where, "(queued >= ? OR finished >= ?)"), append(args, q.Since.UnixNano(), q.Since.UnixNano())
	}
	if q.NoPolls {
		where = append(where, "action != 'poll'")
	} else if q.FailedPolls {
		where = append(where, "(action != 'poll' OR status = 'failed')")
	}
	query := "SELECT id, data FROM builds"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY queued DESC, number DESC"
	if q.Limit > 0 {
		// live builds are skipped below, so ask for that many more
		query += " LIMIT ?"
		args = append(args, q.Limit+len(liveIDs))
	}
	if hist != nil {
		if bs, err := hist.builds(liveIDs, query, args...); err == nil {
			out = append(out, bs...)
		}
	}
	newestFirst(out)
	if q.Limit > 0 && len(out) > q.Limit {
		out = out[:q.Limit]
	}
	if out == nil {
		out = []*Build{}
	}
	return out
}

// Build returns a copy of the build with id, from memory or the database.
func (s *Store) Build(id string) (Build, bool) {
	if id == "" {
		return Build{}, false
	}
	s.mu.RLock()
	for _, b := range s.st.Builds {
		if b.ID == id {
			c := *b
			s.mu.RUnlock()
			return c, true
		}
	}
	hist := s.hist
	s.mu.RUnlock()
	if hist == nil {
		return Build{}, false
	}
	bs, err := hist.builds(nil, `SELECT id, data FROM builds WHERE id = ?`, id)
	if err != nil || len(bs) == 0 {
		return Build{}, false
	}
	return *bs[0], true
}

// DeployedCommit reports whether a successful deploy or rollback of project
// pid ran commit.
func (s *Store) DeployedCommit(pid, commit string) bool {
	commit = strings.ToLower(commit)
	found := false
	s.View(func(st *State) {
		for _, b := range st.Builds {
			if b.ProjectID == pid && b.Preview == 0 && b.Status == "success" && (b.Action == "deploy" || b.Action == "rollback") && strings.EqualFold(b.Commit, commit) {
				found = true
			}
		}
	})
	if found || s.history() == nil || commit == "" {
		return found
	}
	var n int
	s.history().db.QueryRow(`SELECT COUNT(*) FROM builds WHERE project_id = ? AND status = 'success' AND action IN ('deploy', 'rollback') AND commit_sha = ? AND `+notPreview,
		pid, commit).Scan(&n)
	return n > 0
}

// DeployedBranch is the one-off branch of the newest successful deploy or
// rollback of project pid that ran commit, or "" when that deploy used the
// project's saved branch.
func (s *Store) DeployedBranch(pid, commit string) string {
	commit = strings.ToLower(commit)
	if commit == "" {
		return ""
	}
	var best *Build
	s.View(func(st *State) {
		for _, b := range st.Builds {
			if b.ProjectID == pid && b.Preview == 0 && b.Status == "success" && (b.Action == "deploy" || b.Action == "rollback") && strings.EqualFold(b.Commit, commit) &&
				(best == nil || b.Number > best.Number) {
				c := *b
				best = &c
			}
		}
	})
	if best != nil || s.history() == nil {
		if best == nil {
			return ""
		}
		return best.Branch
	}
	bs, err := s.history().builds(nil, `SELECT id, data FROM builds WHERE project_id = ? AND status = 'success' AND action IN ('deploy', 'rollback') AND commit_sha = ? AND `+notPreview+` ORDER BY number DESC LIMIT 1`, pid, commit)
	if err != nil || len(bs) == 0 {
		return ""
	}
	return bs[0].Branch
}

// LastDeployNumber is the number of the newest successful deploy or rollback
// of project pid before build number before whose commit starts with
// prefix, or 0.
func (s *Store) LastDeployNumber(pid string, before int, prefix string) int {
	prefix = strings.ToLower(prefix)
	if s.history() == nil || prefix == "" || strings.ContainsAny(prefix, "%_") {
		return 0
	}
	var n int
	s.history().db.QueryRow(`SELECT COALESCE(MAX(number), 0) FROM builds WHERE project_id = ? AND status = 'success' AND action IN ('deploy', 'rollback')
		AND number < ? AND commit_sha LIKE ? AND `+notPreview, pid, before, prefix+"%").Scan(&n)
	return n
}

// LastDeploys is when each project's newest deploy was queued.
func (s *Store) LastDeploys() map[string]time.Time {
	out := map[string]time.Time{}
	if h := s.history(); h != nil {
		rows, err := h.db.Query(`SELECT project_id, MAX(queued) FROM builds WHERE action = 'deploy' AND ` + notPreview + ` GROUP BY project_id`)
		if err == nil {
			for rows.Next() {
				var pid string
				var t int64
				if rows.Scan(&pid, &t) == nil && t != 0 {
					out[pid] = time.Unix(0, t)
				}
			}
			rows.Close()
		}
	}
	s.View(func(st *State) {
		for _, b := range st.Builds {
			if b.Action == "deploy" && b.Queued.After(out[b.ProjectID]) {
				out[b.ProjectID] = b.Queued
			}
		}
	})
	return out
}

func (s *Store) history() *history {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.hist
}

// DeleteBuilds removes builds from memory and the database. Their logs are
// the caller's to remove.
func (s *Store) DeleteBuilds(ids []string) {
	if len(ids) == 0 {
		return
	}
	kill := map[string]bool{}
	for _, id := range ids {
		kill[id] = true
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.mu.Lock()
	out := s.st.Builds[:0]
	for _, b := range s.st.Builds {
		if !kill[b.ID] {
			out = append(out, b)
		}
	}
	for i := len(out); i < len(s.st.Builds); i++ {
		s.st.Builds[i] = nil
	}
	s.st.Builds = out
	hist := s.hist
	s.mu.Unlock()
	for id := range kill {
		delete(s.written, id)
	}
	if hist != nil {
		hist.del(ids)
	}
}

// DeleteProjectBuilds removes every build of project pid and returns their
// IDs, for their logs.
func (s *Store) DeleteProjectBuilds(pid string) []string {
	set := map[string]bool{}
	s.View(func(st *State) {
		for _, b := range st.Builds {
			if b.ProjectID == pid {
				set[b.ID] = true
			}
		}
	})
	if h := s.history(); h != nil {
		for _, id := range h.ids(`SELECT id FROM builds WHERE project_id = ?`, pid) {
			set[id] = true
		}
	}
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	s.DeleteBuilds(ids)
	return ids
}

// Retain keeps the newest keep finished builds of project pid (SCM polls
// aside), removes the rest and returns their IDs, for their logs.
func (s *Store) Retain(pid string, keep int) []string {
	s.Flush() // a build that just finished counts
	h := s.history()
	if h == nil {
		return nil
	}
	ids := h.ids(`SELECT id FROM builds WHERE project_id = ? AND action != 'poll' AND status IN ('success', 'failed', 'cancelled') AND `+notPreview+`
		ORDER BY number DESC LIMIT -1 OFFSET ?`, pid, keep)
	s.DeleteBuilds(ids)
	if len(ids) > 0 {
		h.pruneSnapshots(false)
	}
	return ids
}

// notPreview is the SQL condition for builds of a project's own stack:
// pull request preview builds keep their number in the JSON only.
const notPreview = "COALESCE(json_extract(data, '$.preview'), 0) = 0"

// RetainPreviews keeps the newest keep finished builds of each pull request
// preview of project pid, and the newest gone of a pull request that live
// does not hold, removes the rest and returns their IDs, for their logs.
func (s *Store) RetainPreviews(pid string, live map[int]bool, keep, gone int) []string {
	s.Flush()
	h := s.history()
	if h == nil {
		return nil
	}
	rows, err := h.db.Query(`SELECT id, json_extract(data, '$.preview') FROM builds WHERE project_id = ? AND status IN ('success', 'failed', 'cancelled')
		AND COALESCE(json_extract(data, '$.preview'), 0) > 0 ORDER BY number DESC`, pid)
	if err != nil {
		return nil
	}
	seen := map[int]int{}
	var ids []string
	for rows.Next() {
		var id string
		var pr int
		if rows.Scan(&id, &pr) != nil {
			continue
		}
		seen[pr]++
		n := keep
		if !live[pr] {
			n = gone
		}
		if seen[pr] > n {
			ids = append(ids, id)
		}
	}
	rows.Close()
	s.DeleteBuilds(ids)
	return ids
}

// PruneFailedPolls removes the failed or cancelled SCM polls of project pid
// other than keep and returns their IDs, for their logs.
func (s *Store) PruneFailedPolls(pid, keep string) []string {
	s.Flush()
	h := s.history()
	if h == nil {
		return nil
	}
	ids := h.ids(`SELECT id FROM builds WHERE project_id = ? AND action = 'poll' AND status IN ('failed', 'cancelled') AND id != ?`, pid, keep)
	s.DeleteBuilds(ids)
	return ids
}

// AddAudit records an audit entry. The newest AuditKeep are kept.
func (s *Store) AddAudit(a Audit) {
	s.wmu.Lock() // the audit trim counter
	defer s.wmu.Unlock()
	if h := s.history(); h != nil {
		h.addAudit(a)
	}
}

// ListAudit returns up to limit audit entries that keep accepts (nil: all),
// newest first.
func (s *Store) ListAudit(keep func(Audit) bool, limit int) []Audit {
	out := []Audit{}
	if h := s.history(); h != nil {
		h.audit(func(a Audit) bool {
			if keep == nil || keep(a) {
				out = append(out, a)
			}
			return len(out) < limit
		})
	}
	return out
}

// HistorySize is the size of the history database on disk.
func (s *Store) HistorySize() int64 {
	var n int64
	for _, f := range []string{HistoryFile, HistoryFile + "-wal"} {
		if fi, err := os.Stat(filepath.Join(s.dir, f)); err == nil {
			n += fi.Size()
		}
	}
	return n
}

// Close closes the history database. It does not save the state: call
// Flush first where this process owns the data folder (the command line
// backup only reads it, maybe while a hub runs on it).
func (s *Store) Close() {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.mu.Lock()
	h := s.hist
	s.hist = nil
	s.mu.Unlock()
	h.close()
}

// allHistory is every build (oldest queued first) and audit entry (oldest
// first), for a backup.
func (s *Store) allHistory() ([]*Build, []*Audit) {
	bs := s.Builds(BuildQuery{})
	for i, j := 0, len(bs)-1; i < j; i, j = i+1, j-1 {
		bs[i], bs[j] = bs[j], bs[i]
	}
	var au []*Audit
	if h := s.history(); h != nil {
		h.audit(func(a Audit) bool {
			c := a
			au = append(au, &c)
			return true
		})
	}
	for i, j := 0, len(au)-1; i < j; i, j = i+1, j-1 {
		au[i], au[j] = au[j], au[i]
	}
	return bs, au
}

// CopyHistory writes a consistent copy of dir's history database to dst,
// also while a hub uses it. A folder without one copies nothing.
func CopyHistory(dir, dst string) error {
	if _, err := os.Stat(filepath.Join(dir, HistoryFile)); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	h, err := openHistory(dir)
	if err != nil {
		return err
	}
	defer h.close()
	os.Remove(dst)
	if _, err := h.db.Exec(`VACUUM INTO ?`, dst); err != nil {
		return err
	}
	return os.Chmod(dst, 0o600)
}

// RemoveHistory deletes dir's history database (and the kept pre-SQLite
// state.json), before a restore puts a state.json with its own history in
// place. The next open imports it.
func RemoveHistory(dir string) error {
	for _, f := range []string{HistoryFile, HistoryFile + "-wal", HistoryFile + "-shm", PreSQLiteFile} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// keepPreSQLite keeps the old state.json once, as a hard link where the
// file system allows it (no extra space) and a copy where it does not.
func keepPreSQLite(dir string) {
	src, dst := filepath.Join(dir, "state.json"), filepath.Join(dir, PreSQLiteFile)
	if _, err := os.Stat(dst); err == nil {
		return
	}
	if os.Link(src, dst) == nil {
		return
	}
	in, err := os.Open(src)
	if err != nil {
		return
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return
	}
	out.Close()
}
