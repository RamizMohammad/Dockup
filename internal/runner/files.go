package runner

// Server files: the files outside Dockup's data folder that projects use on
// a server (env files, required files and path-mode compose folders). A
// backup packs them so a moved server gets them back.

import (
	"archive/tar"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// FolderLimit is the largest path-mode folder a backup takes.
const FolderLimit = 200 << 20

// PackPath is one server path to save: a file, or a whole folder.
type PackPath struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir,omitempty"`
}

// PackReport says what PackFiles saved.
type PackReport struct {
	Count   int      `json:"count"`
	Bytes   int64    `json:"bytes"`
	Skipped []string `json:"skipped,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

// onServer finds where server path p can be read from here: itself, or
// through the read-only host mount when Dockup runs in a container.
func onServer(p string) (string, bool) {
	if _, err := os.Lstat(p); err == nil {
		return p, true
	}
	if root := envx.Get("HOST_ROOT"); root != "" && isDir(root) {
		alt := filepath.Join(root, p)
		if _, err := os.Lstat(alt); err == nil {
			return alt, true
		}
	}
	return "", false
}

// PackFilesAs packs files that sit below root, named by their path below it:
// a server's files as a backup holds them, back into PackFiles' form.
func PackFilesAs(w io.Writer, paths []PackPath, root string) error {
	tw := tar.NewWriter(w)
	for _, pp := range paths {
		fi, err := os.Stat(pp.Path)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		rel, err := filepath.Rel(root, pp.Path)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		f, err := os.Open(pp.Path)
		if err != nil {
			return err
		}
		err = tw.WriteHeader(&tar.Header{Name: filepath.ToSlash(rel), Mode: int64(fi.Mode().Perm()), Size: fi.Size(), ModTime: fi.ModTime(), Typeflag: tar.TypeReg, Format: tar.FormatPAX})
		if err == nil {
			_, err = io.Copy(tw, io.LimitReader(f, fi.Size()))
		}
		f.Close()
		if err != nil {
			return err
		}
	}
	return tw.Close()
}

// OnServer reports whether path p exists on this server.
func OnServer(p string) bool {
	_, ok := onServer(p)
	return ok
}

// PackFiles writes the given server paths to w as an uncompressed tar, named
// by their path on the server without the leading slash. Folders skip .git
// and anything that is not a regular file; a folder over FolderLimit is
// skipped whole.
func PackFiles(w io.Writer, paths []PackPath) (PackReport, error) {
	var rep PackReport
	tw := tar.NewWriter(w)
	add := func(name, src string, fi fs.FileInfo) error {
		f, err := os.Open(src)
		if err != nil {
			rep.Skipped = append(rep.Skipped, name+": "+err.Error())
			return nil
		}
		defer f.Close()
		hd := &tar.Header{Name: strings.TrimPrefix(filepath.ToSlash(name), "/"), Mode: int64(fi.Mode().Perm()), Size: fi.Size(), ModTime: fi.ModTime(), Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if err := tw.WriteHeader(hd); err != nil {
			return err
		}
		n, err := io.Copy(tw, io.LimitReader(f, fi.Size()))
		if err != nil {
			return err
		}
		if n < fi.Size() { // shrank while being read: pad so the tar stays valid
			if _, err := io.CopyN(tw, zeros{}, fi.Size()-n); err != nil {
				return err
			}
		}
		rep.Count++
		rep.Bytes += fi.Size()
		return nil
	}
	for _, pp := range paths {
		src, ok := onServer(pp.Path)
		if !ok {
			rep.Missing = append(rep.Missing, pp.Path)
			continue
		}
		fi, err := os.Stat(src)
		if err != nil {
			rep.Missing = append(rep.Missing, pp.Path)
			continue
		}
		if !fi.IsDir() {
			if !fi.Mode().IsRegular() {
				rep.Skipped = append(rep.Skipped, pp.Path+": not a regular file")
				continue
			}
			if err := add(pp.Path, src, fi); err != nil {
				return rep, err
			}
			continue
		}
		type item struct {
			name, src string
			fi        fs.FileInfo
		}
		var items []item
		var size int64
		werr := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() && d.Name() == ".git" {
				return filepath.SkipDir
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(src, p)
			items = append(items, item{filepath.Join(pp.Path, rel), p, info})
			if size += info.Size(); size > FolderLimit {
				return errTooBig
			}
			return nil
		})
		if errors.Is(werr, errTooBig) {
			rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s: folder is over %d MB", pp.Path, FolderLimit>>20))
			continue
		}
		for _, it := range items {
			if err := add(it.name, it.src, it.fi); err != nil {
				return rep, err
			}
		}
	}
	return rep, tw.Close()
}

var errTooBig = errors.New("too big")

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

// WriteReport says what WriteFiles did. A file already on the server is
// never overwritten.
type WriteReport struct {
	Written []string `json:"written,omitempty"`
	Same    int      `json:"same,omitempty"` // already there with the same content
	Kept    []string `json:"kept,omitempty"` // already there with other content: left alone
	Failed  []string `json:"failed,omitempty"`
}

// WriteFiles writes a tar made by PackFiles back to the same paths on this
// server. When Dockup runs in a container and a folder is not mounted into
// it, a short-lived helper container that mounts the folders does the work.
func WriteFiles(ctx context.Context, r io.Reader) (WriteReport, error) {
	tmp, err := os.CreateTemp("", "dockup-files-*.tar")
	if err != nil {
		return WriteReport{}, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := io.Copy(tmp, r); err != nil {
		return WriteReport{}, err
	}
	// the folders the files go to
	tmp.Seek(0, 0)
	dirs := map[string]bool{}
	tr := tar.NewReader(tmp)
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return WriteReport{}, err
		}
		if p, ok := serverPath(hd.Name); ok && hd.Typeflag == tar.TypeReg {
			dirs[filepath.Dir(p)] = true
		}
	}
	tmp.Seek(0, 0)
	var mounts []string
	for d := range dirs {
		if NeedsHelper(d) {
			mounts = append(mounts, d)
		}
	}
	if len(mounts) == 0 {
		return writeTar(tmp)
	}
	return writeInHelper(ctx, tmp, topDirs(mounts))
}

// serverPath turns a tar name back into an absolute path, refusing anything
// that would leave it.
func serverPath(name string) (string, bool) {
	p := filepath.Clean("/" + strings.TrimPrefix(name, "/"))
	if p == "/" || strings.Contains(name, "..") {
		return "", false
	}
	return p, true
}

// topDirs drops folders that sit inside another one of the list.
func topDirs(ds []string) []string {
	sort.Strings(ds)
	var out []string
	for _, d := range ds {
		if len(out) > 0 && (d == out[len(out)-1] || strings.HasPrefix(d, out[len(out)-1]+"/")) {
			continue
		}
		out = append(out, d)
	}
	return out
}

func writeTar(r io.Reader) (WriteReport, error) {
	var rep WriteReport
	tr := tar.NewReader(r)
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			return rep, nil
		}
		if err != nil {
			return rep, err
		}
		p, ok := serverPath(hd.Name)
		if !ok || hd.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return rep, err
		}
		if cur, err := os.ReadFile(p); err == nil {
			if sha256.Sum256(cur) == sha256.Sum256(b) {
				rep.Same++
			} else {
				rep.Kept = append(rep.Kept, p)
			}
			continue
		} else if _, serr := os.Lstat(p); serr == nil {
			rep.Kept = append(rep.Kept, p) // something that is not a readable file
			continue
		}
		if err := writeOne(p, b, os.FileMode(hd.Mode).Perm()); err != nil {
			rep.Failed = append(rep.Failed, p+": "+err.Error())
			continue
		}
		rep.Written = append(rep.Written, p)
	}
}

// writeOne creates p, and the folders above it, owned like the closest
// folder that already exists.
func writeOne(p string, b []byte, mode os.FileMode) error {
	base := filepath.Dir(p)
	for !isDir(base) && base != "/" {
		base = filepath.Dir(base)
	}
	uid, gid := -1, -1
	if fi, err := os.Stat(base); err == nil {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			uid, gid = int(st.Uid), int(st.Gid)
		}
	}
	var made []string
	for d := filepath.Dir(p); !isDir(d); d = filepath.Dir(d) {
		made = append([]string{d}, made...)
	}
	for _, d := range made {
		if err := os.Mkdir(d, 0o755); err != nil && !os.IsExist(err) {
			return err
		}
		if os.Geteuid() == 0 && uid >= 0 {
			os.Lchown(d, uid, gid)
		}
	}
	if mode == 0 {
		mode = 0o600
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, werr := f.Write(b)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(p)
		return werr
	}
	os.Chmod(p, mode)
	if os.Geteuid() == 0 && uid >= 0 {
		os.Lchown(p, uid, gid)
	}
	return nil
}

// writeInHelper runs `dockup put-files` in a helper container that mounts
// dirs at the same paths, with the tar on its input.
func writeInHelper(ctx context.Context, tarFile io.Reader, dirs []string) (WriteReport, error) {
	r := &Runner{}
	me := r.self(ctx, os.Environ())
	if me == nil || me.Image == "" {
		return WriteReport{}, fmt.Errorf("%s is not mounted into Dockup's container, and Dockup could not find its own container to start a helper", strings.Join(dirs, ", "))
	}
	args := []string{"run", "--rm", "-i", "--label", "dockup.role=files", "--volumes-from", me.ID}
	for _, d := range dirs {
		args = append(args, "-v", d+":"+d)
	}
	args = append(args, "-e", helperEnv+"="+me.ID, "--entrypoint", "dockup")
	if me.Config.User != "" {
		args = append(args, "--user", me.Config.User)
	}
	args = append(args, me.Image, "put-files")
	c := exec.CommandContext(ctx, "docker", args...)
	c.Stdin = tarFile
	var out, stderr bytes.Buffer
	c.Stdout, c.Stderr = &out, &limited{w: &stderr, n: 16 << 10}
	if err := c.Run(); err != nil {
		return WriteReport{}, fmt.Errorf("the helper container that writes the files failed: %v %s", err, strings.TrimSpace(stderr.String()))
	}
	var rep WriteReport
	sc := bufio.NewScanner(&out)
	sc.Buffer(make([]byte, 64*1024), 16<<20)
	for sc.Scan() {
		if json.Unmarshal(sc.Bytes(), &rep) == nil {
			return rep, nil
		}
	}
	return rep, errors.New("the helper container gave no report")
}

// ServePutFiles runs inside the helper: it writes the tar on in and prints
// the report as JSON.
func ServePutFiles(in io.Reader, out io.Writer) error {
	if os.Getenv(helperEnv) == "" {
		return errors.New("put-files only runs in a helper container started by Dockup")
	}
	rep, err := writeTar(in)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(rep)
}
