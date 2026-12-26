package store

// Config snapshots: the compose file and env each deploy ran with, kept in
// history.db so two deploys can be compared. A snapshot is stored once under
// the hash of its content and gzipped; builds name theirs in ConfigRef.

import (
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"time"
)

// snapshotKeep is how long an unused snapshot stays, so one that a build
// still in memory names is never removed before that build is saved.
const snapshotKeep = 24 * time.Hour

// PutSnapshot stores data (once) and returns its hash.
func (s *Store) PutSnapshot(data []byte) (string, error) {
	h := s.history()
	if h == nil {
		return "", errors.New("no history database")
	}
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:16])
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	zw.Write(data)
	zw.Close()
	// a repeated snapshot refreshes its time, so pruning sees it as recent
	_, err := h.db.Exec(`INSERT INTO snapshots(hash, data, created) VALUES(?,?,?)
		ON CONFLICT(hash) DO UPDATE SET created = excluded.created`, key, buf.Bytes(), time.Now().Unix())
	return key, err
}

// Snapshot returns the content stored under hash.
func (s *Store) Snapshot(hash string) ([]byte, bool) {
	h := s.history()
	if h == nil || hash == "" {
		return nil, false
	}
	var z []byte
	if err := h.db.QueryRow(`SELECT data FROM snapshots WHERE hash = ?`, hash).Scan(&z); err != nil {
		return nil, false
	}
	zr, err := gzip.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, false
	}
	out, err := io.ReadAll(io.LimitReader(zr, 8<<20))
	if err != nil {
		return nil, false
	}
	return out, true
}

// pruneSnapshots removes snapshots no saved build names, at most every six
// hours unless now is set.
func (h *history) pruneSnapshots(now bool) {
	last := h.pruned.Load()
	t := time.Now().Unix()
	if !now && t-last < 6*3600 {
		return
	}
	if !h.pruned.CompareAndSwap(last, t) {
		return
	}
	h.db.Exec(`DELETE FROM snapshots WHERE created < ? AND hash NOT IN (
		SELECT v FROM (
			SELECT json_extract(data, '$.config.compose') AS v FROM builds
			UNION SELECT json_extract(data, '$.config.env') FROM builds
		) WHERE v IS NOT NULL)`, time.Now().Add(-snapshotKeep).Unix())
}

// ConfigKey is the key the runner uses for fingerprints of secret env
// values in project pid's snapshots: derived from the hub's secret key, so
// a fingerprint cannot be checked against guesses without it.
func (s *Store) ConfigKey(pid string) string {
	s.mu.RLock()
	k := s.key
	s.mu.RUnlock()
	m := hmac.New(sha256.New, k)
	m.Write([]byte("config-fingerprint:" + pid))
	return hex.EncodeToString(m.Sum(nil))
}

// PrevConfigBuild is the newest successful deploy or rollback of b's
// project (and the same pull request preview) before b that has a config
// snapshot.
func (s *Store) PrevConfigBuild(b Build) (Build, bool) {
	var best Build
	found := false
	ok := func(x *Build) bool {
		return x.ID != b.ID && x.ProjectID == b.ProjectID && x.Preview == b.Preview && x.Number < b.Number && x.Status == "success" &&
			(x.Action == "deploy" || x.Action == "rollback") && x.Config != nil
	}
	s.View(func(st *State) {
		for _, x := range st.Builds {
			if ok(x) && (!found || x.Number > best.Number) {
				best, found = *x, true
			}
		}
	})
	h := s.history()
	if h == nil {
		return best, found
	}
	bs, err := h.builds(nil, `SELECT id, data FROM builds WHERE project_id = ? AND number < ? AND status = 'success' AND action IN ('deploy', 'rollback')
		AND COALESCE(json_extract(data, '$.preview'), 0) = ? AND json_extract(data, '$.config') IS NOT NULL
		AND number > ? ORDER BY number DESC LIMIT 1`, b.ProjectID, b.Number, b.Preview, best.Number)
	if err == nil && len(bs) > 0 && ok(bs[0]) {
		return *bs[0], true
	}
	return best, found
}

// snapshotCount is the number of stored snapshots, for tests.
func (h *history) snapshotCount() int {
	var n int
	h.db.QueryRow(`SELECT COUNT(*) FROM snapshots`).Scan(&n)
	return n
}
