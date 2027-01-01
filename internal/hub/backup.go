package hub

// Backups: one encrypted file with everything a hub needs to carry on
// somewhere else. See docs/moving.md.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/backup"
	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// restoreLimit caps how large a backup may unpack to.
const restoreLimit = 20 << 30

// serverPaths lists the paths on server id that its projects use outside
// Dockup's own folders: env files, required files and path-mode folders.
func serverPaths(s *store.State, id string) []runner.PackPath {
	var dirs, files []string
	for _, p := range s.Projects {
		if p.ServerID != id {
			continue
		}
		if p.Source.Kind == "path" && filepath.IsAbs(p.Source.Path) {
			d := filepath.Clean(p.Source.Path)
			if e := strings.ToLower(filepath.Ext(d)); e == ".yml" || e == ".yaml" {
				d = filepath.Dir(d)
			}
			dirs = append(dirs, d)
		}
		if filepath.IsAbs(p.EnvFile) {
			files = append(files, filepath.Clean(p.EnvFile))
		}
		for _, f := range p.Files {
			if filepath.IsAbs(f.Src) {
				files = append(files, filepath.Clean(f.Src))
			}
		}
	}
	in := func(p string) bool {
		for _, d := range dirs {
			if p == d || strings.HasPrefix(p, d+"/") {
				return true
			}
		}
		return false
	}
	seen := map[string]bool{}
	var out []runner.PackPath
	sort.Strings(dirs)
	for _, d := range dirs {
		if !seen[d] {
			seen[d] = true
			out = append(out, runner.PackPath{Path: d, Dir: true})
		}
	}
	sort.Strings(files)
	for _, f := range files {
		if !seen[f] && !in(f) {
			seen[f] = true
			out = append(out, runner.PackPath{Path: f})
		}
	}
	return out
}

// envJSON is the hub's own DOCKUP_* settings, so a restore can hand back a
// ready env file. Values the image sets itself, and one-off switches, are
// left out.
func envJSON() []byte {
	skip := map[string]bool{"RESET_2FA": true, "DEV_MODE": true, "HELPER_OF": true, "CHECKOUT_OWNER": true, "HOST_ROOT": true}
	out := map[string]string{}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		for _, p := range envx.Prefixes {
			if name, ok := strings.CutPrefix(k, p); ok && v != "" && !skip[name] {
				out["DOCKUP_"+name] = v
			}
		}
	}
	b, _ := json.MarshalIndent(out, "", " ")
	return b
}

// envText turns env.json into the lines of an env file.
func envText(b []byte) string {
	var m map[string]string
	if json.Unmarshal(b, &m) != nil || len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	sb.WriteString("# Dockup hub settings from the backup. Review DOCKUP_URL before you start the hub with them.\n")
	for _, k := range keys {
		sb.WriteString(k + "=" + strings.ReplaceAll(m[k], "\n", "") + "\n")
	}
	return sb.String()
}

// backupSource is what a backup is made from: a running hub, or a data
// folder read from the command line.
type backupSource struct {
	db      *store.Store
	dataDir string
	version string
	url     string
	// collect packs one server's files to w; nil collects only the local
	// server, directly.
	collect func(ctx context.Context, sv store.Server, paths []runner.PackPath, w io.Writer) (runner.PackReport, error)
	// keep stores a server's collected files on the hub, sealed (may be nil).
	keep func(sv store.Server, tarFile string)
}

// makeBackup writes a backup of src to w.
func makeBackup(ctx context.Context, src backupSource, w io.Writer, pass string, o backup.Options) (*backup.Manifest, error) {
	var in store.Instance
	var servers []store.Server
	var paths = map[string][]runner.PackPath{}
	src.db.View(func(s *store.State) {
		if s.Instance != nil {
			in = *s.Instance
		}
		for _, sv := range s.Servers {
			servers = append(servers, *sv)
			paths[sv.ID] = serverPaths(s, sv.ID)
		}
	})
	host := in.Host
	if host == "" {
		host = runner.HostName()
	}
	aw, err := backup.NewArchive(w, pass, backup.Manifest{Version: src.version, Instance: in.ID, Host: host, DataDir: src.dataDir, URL: src.url, Options: o})
	if err != nil {
		return nil, err
	}
	st, err := src.db.Export(o.History)
	if err != nil {
		return nil, err
	}
	steps := []func() error{
		func() error { return aw.AddBytes(backup.NameState, st) },
		func() error { return aw.AddBytes(backup.NameKey, src.db.Key()) },
		func() error { return aw.AddBytes(backup.NameEnv, envJSON()) },
		func() error { return aw.AddDir(backup.DirLogos, filepath.Join(src.dataDir, "logos")) },
		func() error { return aw.AddDir(backup.DirScale, filepath.Join(src.dataDir, "work", "scale")) },
	}
	if o.Logs {
		steps = append(steps, func() error { return aw.AddDir(backup.DirLogs, filepath.Join(src.dataDir, "logs")) })
	}
	for _, f := range steps {
		if err := f(); err != nil {
			aw.Close()
			return nil, err
		}
	}
	if o.ServerFiles {
		for _, sv := range servers {
			rep := backup.ServerReport{ID: sv.ID, Name: sv.Name, Local: sv.Local}
			if len(paths[sv.ID]) == 0 {
				aw.Manifest().Servers = append(aw.Manifest().Servers, rep)
				continue
			}
			if src.collect == nil && !sv.Local {
				rep.Error = "not collected from the command line: use Settings > Backup & move for agents' files"
				aw.Manifest().Servers = append(aw.Manifest().Servers, rep)
				continue
			}
			tmp, err := os.CreateTemp("", "dockup-pack-*.tar")
			if err != nil {
				aw.Close()
				return nil, err
			}
			var pr runner.PackReport
			if src.collect == nil || sv.Local {
				pr, err = runner.PackFiles(tmp, paths[sv.ID])
			} else {
				pr, err = src.collect(ctx, sv, paths[sv.ID], tmp)
			}
			rep.Count, rep.Bytes, rep.Skipped, rep.Missing = pr.Count, pr.Bytes, pr.Skipped, pr.Missing
			if err != nil {
				rep.Error = err.Error()
			} else {
				tmp.Seek(0, 0)
				if err := aw.AddTar(backup.DirFiles+sv.ID+"/", tmp); err != nil {
					tmp.Close()
					os.Remove(tmp.Name())
					aw.Close()
					return nil, err
				}
				if src.keep != nil {
					src.keep(sv, tmp.Name())
				}
			}
			tmp.Close()
			os.Remove(tmp.Name())
			aw.Manifest().Servers = append(aw.Manifest().Servers, rep)
		}
	}
	m := *aw.Manifest()
	if err := aw.Close(); err != nil {
		return nil, err
	}
	return &m, nil
}

// BackupDir writes a backup of the data folder dir from the command line.
// It reads state.json as the hub last saved it, so it works with the hub
// running or stopped. Agents' files need the running hub.
func BackupDir(ctx context.Context, dir string, w io.Writer, pass string, o backup.Options, version string) (*backup.Manifest, error) {
	if _, err := os.Stat(filepath.Join(dir, "state.json")); err != nil {
		return nil, fmt.Errorf("no Dockup data in %s (set DOCKUP_DATA)", dir)
	}
	db, err := store.Open(dir)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return makeBackup(ctx, backupSource{db: db, dataDir: dir, version: version, url: envx.Get("URL")}, w, pass, o)
}

// CopyDir copies the data folder dir to dst as it is, unencrypted, for a
// move by hand: state.json, the build history database, the key, logos,
// logs and load balancer state.
func CopyDir(dir, dst string) error {
	if _, err := os.Stat(filepath.Join(dir, "state.json")); err != nil {
		return fmt.Errorf("no Dockup data in %s (set DOCKUP_DATA)", dir)
	}
	if ents, err := os.ReadDir(dst); err == nil && len(ents) > 0 {
		return fmt.Errorf("%s is not empty", dst)
	}
	cp := func(rel string) error {
		src := filepath.Join(dir, rel)
		return filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			r, _ := filepath.Rel(dir, p)
			t := filepath.Join(dst, r)
			if fi.IsDir() {
				return os.MkdirAll(t, 0o750)
			}
			if !fi.Mode().IsRegular() {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(t), 0o750); err != nil {
				return err
			}
			return os.WriteFile(t, b, fi.Mode().Perm())
		})
	}
	for _, rel := range []string{"state.json", "secret.key", "logos", "logs", filepath.Join("work", "scale")} {
		if err := cp(rel); err != nil {
			return err
		}
	}
	// a consistent copy of the history, also while the hub writes to it
	return store.CopyHistory(dir, filepath.Join(dst, store.HistoryFile))
}

// RestoreReport is what a restore did.
type RestoreReport struct {
	Version  string                `json:"version"`
	Host     string                `json:"host"`
	Created  time.Time             `json:"created"`
	URL      string                `json:"url,omitempty"`
	Env      string                `json:"env,omitempty"` // ready env file with the old hub's settings
	Options  backup.Options        `json:"options"`
	Servers  []backup.ServerReport `json:"servers,omitempty"`
	Local    *runner.WriteReport   `json:"local,omitempty"` // the hub's own server files, written back
	Warnings []string              `json:"warnings,omitempty"`
}

// checkBackupVersion refuses a backup made by a newer Dockup.
func checkBackupVersion(backupVer, hubVer string) error {
	if older, ok := olderVersion(hubVer, backupVer); ok && older {
		return fmt.Errorf("this backup was made by Dockup %s and this hub runs %s: update the hub to %s or newer, then restore", backupVer, hubVer, backupVer)
	}
	return nil
}

// hasUsers reports whether dir already holds a hub that was set up.
func hasUsers(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		return false
	}
	var st struct {
		Users []json.RawMessage `json:"users"`
	}
	return json.Unmarshal(b, &st) == nil && len(st.Users) > 0
}

// installBackup moves an extracted backup in stage into the data folder dir.
// The hub must not be running on dir, or must reload its store afterwards.
func installBackup(ctx context.Context, stage string, m *backup.Manifest, dir, hubVer string, force bool) (*RestoreReport, error) {
	if err := checkBackupVersion(m.Version, hubVer); err != nil {
		return nil, err
	}
	if hasUsers(dir) && !force {
		return nil, errors.New("this hub is already set up: restore only goes into a fresh hub (from the command line, --force replaces it)")
	}
	key, err := os.ReadFile(filepath.Join(stage, backup.NameKey))
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("%w: no instance key", backup.ErrDamaged)
	}
	if v := envx.Get("SECRET_KEY"); v != "" {
		if sum := sha256.Sum256([]byte(v)); !bytes.Equal(sum[:], key) {
			return nil, errors.New("DOCKUP_SECRET_KEY is set on this hub to another key than the backup's: remove it (the backup's key is saved in the data folder) or set it to the old hub's value, then restore again")
		}
	}
	b, err := os.ReadFile(filepath.Join(stage, backup.NameState))
	if err != nil {
		return nil, fmt.Errorf("%w: no state", backup.ErrDamaged)
	}
	var st store.State
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, fmt.Errorf("%w: state does not read", backup.ErrDamaged)
	}
	st.Sessions = nil
	if st.Instance == nil {
		st.Instance = &store.Instance{ID: m.Instance}
	}
	in := st.Instance
	in.Paused, in.PausedWhy, in.MovedTo = true, "restored", ""
	in.MovedFrom, in.OldURL, in.MovedAt = m.Host, m.URL, time.Now()
	var local string
	for _, sv := range st.Servers {
		if sv.Local {
			local = sv.ID
		}
		if _, err := os.Stat(filepath.Join(stage, "files", sv.ID)); err == nil {
			sv.Files = m.Created
		} else {
			sv.Files = time.Time{}
		}
	}
	out, err := json.MarshalIndent(&st, "", " ")
	if err != nil {
		return nil, err
	}

	rep := &RestoreReport{Version: m.Version, Host: m.Host, Created: m.Created, URL: m.URL, Options: m.Options, Servers: m.Servers}
	if env, err := os.ReadFile(filepath.Join(stage, backup.NameEnv)); err == nil {
		rep.Env = envText(env)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	// files first, state.json last: a hub started on a half-restored folder
	// still finds no state and stays fresh
	replace := func(from, to string) error {
		if _, err := os.Stat(from); err != nil {
			return nil
		}
		os.RemoveAll(to)
		if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
			return err
		}
		return copyTree(from, to)
	}
	if err := writeAtomic(filepath.Join(dir, "secret.key"), key, 0o600); err != nil {
		return nil, err
	}
	if err := replace(filepath.Join(stage, "logos"), filepath.Join(dir, "logos")); err != nil {
		return nil, err
	}
	if err := replace(filepath.Join(stage, "scale"), filepath.Join(dir, "work", "scale")); err != nil {
		return nil, err
	}
	if err := replace(filepath.Join(stage, "logs"), filepath.Join(dir, "logs")); err != nil {
		return nil, err
	}
	// server files: kept sealed on the hub for a later agent move; the hub's
	// own server gets its files back now
	for _, sv := range st.Servers {
		fdir := filepath.Join(stage, "files", sv.ID)
		if _, err := os.Stat(fdir); err != nil {
			continue
		}
		tf, err := tarOfDir(fdir)
		if err != nil {
			rep.Warnings = append(rep.Warnings, "server files of "+sv.Name+": "+err.Error())
			continue
		}
		if err := sealServerFiles(dir, key, sv.ID, tf); err != nil {
			rep.Warnings = append(rep.Warnings, "server files of "+sv.Name+": "+err.Error())
		}
		if sv.ID == local {
			f, err := os.Open(tf)
			if err == nil {
				wr, werr := runner.WriteFiles(ctx, f)
				f.Close()
				if werr != nil {
					rep.Warnings = append(rep.Warnings, "the hub's own server files were not written back: "+werr.Error())
				} else {
					rep.Local = &wr
				}
			}
		}
		os.Remove(tf)
	}
	os.Remove(filepath.Join(dir, "setup-code"))
	// the backup's history is in its state: the next open moves it into a
	// new history database
	if err := store.RemoveHistory(dir); err != nil {
		return nil, err
	}
	if err := writeAtomic(filepath.Join(dir, "state.json"), out, 0o600); err != nil {
		return nil, err
	}
	return rep, nil
}

// RestoreFile restores a backup file into the data folder dir from the
// command line, with the hub stopped.
func RestoreFile(ctx context.Context, r io.Reader, pass, dir, hubVer string, force bool) (*RestoreReport, error) {
	stage, err := os.MkdirTemp(filepath.Dir(filepath.Clean(dir)), ".dockup-restore-*")
	if err != nil {
		stage, err = os.MkdirTemp("", "dockup-restore-*")
		if err != nil {
			return nil, err
		}
	}
	defer os.RemoveAll(stage)
	m, err := backup.Extract(r, pass, stage, restoreLimit)
	if err != nil {
		return nil, err
	}
	return installBackup(ctx, stage, m, dir, hubVer, force)
}

func writeAtomic(p string, b []byte, mode os.FileMode) error {
	tmp := p + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, werr := f.Write(b)
	serr := f.Sync()
	if cerr := f.Close(); werr == nil && serr == nil {
		werr = cerr
	} else if werr == nil {
		werr = serr
	}
	if werr != nil {
		os.Remove(tmp)
		return werr
	}
	return os.Rename(tmp, p)
}

func copyTree(from, to string) error {
	return filepath.Walk(from, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		t := filepath.Join(to, rel)
		if fi.IsDir() {
			return os.MkdirAll(t, 0o750)
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(t, b, 0o640)
	})
}

// tarOfDir packs a folder of extracted server files (named by their server
// path below dir) back into a tar file, keeping their modes.
func tarOfDir(dir string) (string, error) {
	f, err := os.CreateTemp("", "dockup-files-*.tar")
	if err != nil {
		return "", err
	}
	defer f.Close()
	var paths []runner.PackPath
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() {
			paths = append(paths, runner.PackPath{Path: p})
		}
		return nil
	})
	if err := runner.PackFilesAs(f, paths, dir); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// serverFilesPath is where the hub keeps a server's files, sealed.
func serverFilesPath(dir, id string) string {
	return filepath.Join(dir, "serverfiles", store.Hash("files:" + id)[:32])
}

// sealServerFiles keeps a tar of a server's files on the hub, encrypted with
// the instance key, for writing back after the server moves.
func sealServerFiles(dir string, key []byte, id, tarFile string) error {
	in, err := os.Open(tarFile)
	if err != nil {
		return err
	}
	defer in.Close()
	p := serverFilesPath(dir, id)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(p+".tmp", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w, err := backup.NewKeyWriter(out, key)
	if err == nil {
		_, err = io.Copy(w, in)
		if cerr := w.Close(); err == nil {
			err = cerr
		}
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(p + ".tmp")
		return err
	}
	return os.Rename(p+".tmp", p)
}

// openServerFiles opens the files kept for server id as a tar stream.
func openServerFiles(dir string, key []byte, id string) (io.ReadCloser, error) {
	f, err := os.Open(serverFilesPath(dir, id))
	if err != nil {
		return nil, err
	}
	r, err := backup.NewKeyReader(f, key)
	if err != nil {
		f.Close()
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{r, f}, nil
}
