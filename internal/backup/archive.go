package backup

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// FormatVersion is the layout of the files inside a backup. A hub refuses
// backups with a newer format than it knows.
const FormatVersion = 1

// Options are what a backup holds beyond the configuration.
type Options struct {
	History     bool `json:"history"`     // build records and the audit log
	Logs        bool `json:"logs"`        // console logs of builds
	ServerFiles bool `json:"serverFiles"` // env files, extra files and path-mode folders on each server
}

// ServerReport is what was collected from one server.
type ServerReport struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Local   bool     `json:"local,omitempty"`
	Count   int      `json:"count"`
	Bytes   int64    `json:"bytes"`
	Skipped []string `json:"skipped,omitempty"` // path: why
	Missing []string `json:"missing,omitempty"`
	Error   string   `json:"error,omitempty"` // offline, or the collection failed
}

// Manifest describes a backup. It is the last entry of the archive.
type Manifest struct {
	Format   int               `json:"format"`
	Version  string            `json:"version"` // Dockup version that made it
	Created  time.Time         `json:"created"`
	Instance string            `json:"instance"`
	Host     string            `json:"host"`
	DataDir  string            `json:"dataDir"`
	URL      string            `json:"url,omitempty"`
	Options  Options           `json:"options"`
	Servers  []ServerReport    `json:"servers,omitempty"`
	Files    map[string]string `json:"files"` // name -> sha256
}

// Names inside the archive.
const (
	NameManifest = "manifest.json"
	NameState    = "state.json"
	NameKey      = "instance.key"
	NameEnv      = "env.json"
	DirLogos     = "logos/"
	DirLogs      = "logs/"
	DirScale     = "scale/"
	DirFiles     = "files/" // files/<server id>/<absolute path without the leading />
)

// Writer builds a backup archive.
type Writer struct {
	enc io.WriteCloser
	gz  *gzip.Writer
	tw  *tar.Writer
	m   Manifest
}

// NewArchive starts a backup written to w, encrypted with pass.
func NewArchive(w io.Writer, pass string, m Manifest) (*Writer, error) {
	enc, err := NewWriter(w, pass)
	if err != nil {
		return nil, err
	}
	gz, _ := gzip.NewWriterLevel(enc, gzip.DefaultCompression)
	m.Format, m.Files = FormatVersion, map[string]string{}
	if m.Created.IsZero() {
		m.Created = time.Now().UTC()
	}
	return &Writer{enc: enc, gz: gz, tw: tar.NewWriter(gz), m: m}, nil
}

// Manifest is the manifest being built; callers fill in server reports.
func (a *Writer) Manifest() *Manifest { return &a.m }

// Add writes one file of size bytes read from r.
func (a *Writer) Add(name string, mode int64, mtime time.Time, size int64, r io.Reader) error {
	if !validName(name) {
		return fmt.Errorf("bad name in backup: %q", name)
	}
	if err := a.tw.WriteHeader(&tar.Header{Name: name, Mode: mode & 0o7777, Size: size, ModTime: mtime, Typeflag: tar.TypeReg, Format: tar.FormatPAX}); err != nil {
		return err
	}
	hs := sha256.New()
	n, err := io.Copy(a.tw, io.TeeReader(io.LimitReader(r, size), hs))
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("%s changed while it was being saved", name)
	}
	a.m.Files[name] = hex.EncodeToString(hs.Sum(nil))
	return nil
}

// AddBytes writes one file from memory.
func (a *Writer) AddBytes(name string, b []byte) error {
	return a.Add(name, 0o600, time.Now(), int64(len(b)), strings.NewReader(string(b)))
}

// AddFile copies a file from disk.
func (a *Writer) AddFile(name, p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	return a.Add(name, int64(fi.Mode().Perm()), fi.ModTime(), fi.Size(), f)
}

// AddDir copies the regular files under dir, keeping their relative paths
// under prefix. A missing dir adds nothing.
func (a *Writer) AddDir(prefix, dir string) error {
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		return a.AddFile(prefix+filepath.ToSlash(rel), p)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// AddTar copies the regular files of an uncompressed tar under prefix.
func (a *Writer) AddTar(prefix string, r io.Reader) error {
	tr := tar.NewReader(r)
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if hd.Typeflag != tar.TypeReg {
			continue
		}
		if err := a.Add(prefix+strings.TrimPrefix(hd.Name, "/"), hd.Mode, hd.ModTime, hd.Size, tr); err != nil {
			return err
		}
	}
}

// Close writes the manifest and finishes the file.
func (a *Writer) Close() error {
	b, err := json.MarshalIndent(&a.m, "", " ")
	if err != nil {
		return err
	}
	err = a.tw.WriteHeader(&tar.Header{Name: NameManifest, Mode: 0o600, Size: int64(len(b)), ModTime: time.Now(), Typeflag: tar.TypeReg, Format: tar.FormatPAX})
	if err == nil {
		_, err = a.tw.Write(b)
	}
	for _, c := range []io.Closer{a.tw, a.gz, a.enc} {
		if cerr := c.Close(); err == nil {
			err = cerr
		}
	}
	return err
}

func validName(n string) bool {
	if n == "" || strings.HasPrefix(n, "/") || strings.Contains(n, "\\") || strings.Contains(n, "\x00") {
		return false
	}
	c := path.Clean(n)
	return c == n && c != "." && !strings.HasPrefix(c, "../") && c != ".."
}

// Extract decrypts a backup into dir (which must be empty or not exist),
// checks every file against the manifest and returns the manifest. limit
// caps the unpacked size.
func Extract(r io.Reader, pass, dir string, limit int64) (*Manifest, error) {
	dec, err := NewReader(r, pass)
	if err != nil {
		return nil, err
	}
	gz, err := gzip.NewReader(dec)
	if err != nil {
		return nil, ErrDamaged
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	got := map[string]string{}
	var m *Manifest
	var total int64
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			if errors.Is(err, ErrPassphrase) || errors.Is(err, ErrDamaged) {
				return nil, err
			}
			return nil, ErrDamaged
		}
		if hd.Typeflag != tar.TypeReg || !validName(hd.Name) {
			return nil, fmt.Errorf("%w: unexpected entry %q", ErrDamaged, hd.Name)
		}
		if total += hd.Size; total > limit {
			return nil, fmt.Errorf("the backup unpacks to more than %d MB", limit>>20)
		}
		if hd.Name == NameManifest {
			b, err := io.ReadAll(io.LimitReader(tr, 64<<20))
			if err != nil {
				return nil, ErrDamaged
			}
			m = &Manifest{}
			if err := json.Unmarshal(b, m); err != nil {
				return nil, ErrDamaged
			}
			continue
		}
		dst := filepath.Join(dir, filepath.FromSlash(hd.Name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		hs := sha256.New()
		_, cerr := io.Copy(io.MultiWriter(f, hs), tr)
		f.Close()
		if cerr != nil {
			if errors.Is(cerr, ErrPassphrase) {
				return nil, cerr
			}
			return nil, ErrDamaged
		}
		os.Chtimes(dst, hd.ModTime, hd.ModTime)
		if strings.HasPrefix(hd.Name, DirFiles) {
			os.Chmod(dst, os.FileMode(hd.Mode).Perm()&0o777)
		}
		got[hd.Name] = hex.EncodeToString(hs.Sum(nil))
	}
	if m == nil {
		return nil, fmt.Errorf("%w: no manifest", ErrDamaged)
	}
	if m.Format > FormatVersion || m.Format < 1 {
		return nil, fmt.Errorf("this backup uses format %d; this Dockup reads format %d and older: update Dockup first", m.Format, FormatVersion)
	}
	for n, sum := range m.Files {
		if got[n] != sum {
			return nil, fmt.Errorf("%w: %s does not match", ErrDamaged, n)
		}
	}
	for n := range got {
		if _, ok := m.Files[n]; !ok {
			return nil, fmt.Errorf("%w: %s is not in the manifest", ErrDamaged, n)
		}
	}
	return m, nil
}
