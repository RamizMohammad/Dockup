package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/repocfg"
)

// reCompose matches compose files, including variants such as
// docker-compose.prod.yml or compose.override.yaml.
var reCompose = regexp.MustCompile(`(^|/)(docker-)?compose(\.[A-Za-z0-9_-]+)?\.ya?ml$`)

// IsComposeFile reports whether a repository path looks like a compose file.
func IsComposeFile(p string) bool { return reCompose.MatchString(filepath.ToSlash(p)) }

// FindComposeFiles lists compose files under dir (relative paths, at most 4
// levels deep, skipping VCS and dependency folders), shallowest first.
func FindComposeFiles(dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor", ".venv", "venv", "__pycache__":
				return filepath.SkipDir
			}
			if strings.Count(rel, string(filepath.Separator)) >= 4 {
				return filepath.SkipDir
			}
			return nil
		}
		if IsComposeFile(rel) {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sortCompose(out)
	return out
}

// sortCompose puts shallow paths and canonical names first.
func sortCompose(v []string) {
	sort.SliceStable(v, func(i, j int) bool {
		di, dj := strings.Count(v[i], "/"), strings.Count(v[j], "/")
		if di != dj {
			return di < dj
		}
		return len(v[i]) < len(v[j])
	})
}

// RepoInfo is what a pre-deploy check learns about a git source.
type RepoInfo struct {
	Branches     []string `json:"branches"`
	BranchFound  bool     `json:"branchFound"`
	Commit       string   `json:"commit"`
	ComposeFiles []string `json:"composeFiles"`
	Dockerfiles  []string `json:"dockerfiles,omitempty"`
	Listed       bool     `json:"listed"` // ComposeFiles is known (the file list could be fetched)
}

// InspectRepo checks that the repository and branch are reachable with the
// job's credentials and lists its compose files, without downloading file
// contents (a blobless, depth-1 clone into a temporary folder).
func (r *Runner) InspectRepo(ctx context.Context, j Job) (*RepoInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if envx.PlaintextURL(j.Repo) && !envx.AllowInsecure() {
		return nil, errors.New("the repository URL uses plain http:// or git://: use https:// or ssh")
	}
	m := &masker{out: func(string) {}}
	m.add(j.GitToken)
	gitEnv, cleanup, err := r.gitEnv(j, m)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	env := append(buildEnv(nil), gitEnv...)
	run := func(dir string, args ...string) (string, error) {
		c := exec.CommandContext(ctx, "git", args...)
		c.Dir, c.Env = dir, env
		out, err := c.CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			for _, x := range m.secrets {
				msg = strings.ReplaceAll(msg, x, "****")
			}
			if i := strings.LastIndex(msg, "\n"); i >= 0 && len(msg) > 400 {
				msg = msg[i+1:]
			}
			if msg == "" {
				msg = err.Error()
			}
			return "", errors.New(msg)
		}
		return string(out), nil
	}
	out, err := run("", "ls-remote", "--heads", j.Repo)
	if err != nil {
		return nil, err
	}
	info := &RepoInfo{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && strings.HasPrefix(f[1], "refs/heads/") {
			b := strings.TrimPrefix(f[1], "refs/heads/")
			info.Branches = append(info.Branches, b)
			if b == j.Branch {
				info.BranchFound, info.Commit = true, f[0]
			}
		}
	}
	sort.Strings(info.Branches)
	if !info.BranchFound {
		return info, nil
	}
	tmp, err := os.MkdirTemp("", "dockup-inspect")
	if err != nil {
		return info, nil
	}
	defer os.RemoveAll(tmp)
	dst := filepath.Join(tmp, "repo")
	if _, err := run("", "clone", "--quiet", "--depth", "1", "--no-checkout", "--filter=blob:none", "--branch", j.Branch, j.Repo, dst); err != nil {
		os.RemoveAll(dst) // servers without partial clone: a plain shallow clone still skips the checkout
		if _, err := run("", "clone", "--quiet", "--depth", "1", "--no-checkout", "--branch", j.Branch, j.Repo, dst); err != nil {
			return info, nil
		}
	}
	files, err := run(dst, "ls-tree", "-r", "--name-only", "HEAD")
	if err != nil {
		return info, nil
	}
	info.Listed = true
	for _, f := range strings.Split(files, "\n") {
		if f != "" && IsComposeFile(f) && strings.Count(f, "/") <= 4 {
			info.ComposeFiles = append(info.ComposeFiles, f)
		}
		if f != "" && IsDockerfile(f) && strings.Count(f, "/") <= 3 {
			info.Dockerfiles = append(info.Dockerfiles, f)
		}
	}
	sortCompose(info.ComposeFiles)
	sortCompose(info.Dockerfiles)
	return info, nil
}

// HostAccess describes what a containerised Dockup can see of its host.
type HostAccess struct {
	Container bool   `json:"container"` // running inside a container
	Mounted   bool   `json:"mounted"`   // the host filesystem is mounted at Root
	Root      string `json:"root"`
}

func GetHostAccess() HostAccess {
	h := HostAccess{Container: inContainer(), Root: envx.Get("HOST_ROOT")}
	if h.Root != "" && isDir(h.Root) {
		// anything mounted there counts: all of / on a server, /Users on Docker Desktop
		entries, _ := os.ReadDir(h.Root)
		h.Mounted = len(entries) > 0
	}
	return h
}

// ListBranches lists the repository's branches (git ls-remote --heads) with
// the job's credentials, sorted by name.
func (r *Runner) ListBranches(ctx context.Context, j Job) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if envx.PlaintextURL(j.Repo) && !envx.AllowInsecure() {
		return nil, errors.New("the repository URL uses plain http:// or git://: use https:// or ssh")
	}
	m := &masker{out: func(string) {}}
	m.add(j.GitToken)
	gitEnv, cleanup, err := r.gitEnv(j, m)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	c := exec.CommandContext(ctx, "git", "ls-remote", "--heads", j.Repo)
	c.Env = append(buildEnv(nil), gitEnv...)
	out, err := c.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		for _, x := range m.secrets {
			msg = strings.ReplaceAll(msg, x, "****")
		}
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		if msg == "" {
			msg = err.Error()
		}
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return nil, errors.New(msg)
	}
	var bs []string
	for _, l := range strings.Split(string(out), "\n") {
		if f := strings.Fields(l); len(f) == 2 && strings.HasPrefix(f[1], "refs/heads/") {
			bs = append(bs, strings.TrimPrefix(f[1], "refs/heads/"))
		}
	}
	sort.Strings(bs)
	return bs, nil
}

// RepoFileAt is the project file fetched from a repository by FetchRepoFile.
type RepoFileAt struct {
	Name   string `json:"name"`   // .dockup/dockup.yml, or "" when the branch has none
	Text   string `json:"text"`   // its contents
	Commit string `json:"commit"` // the commit it was read at
}

// FetchRepoFile reads the project file (.dockup/dockup.yml, or one of the
// older names) from the head of the job's branch, without a checkout: a
// blobless, depth-1 clone into a temporary folder that only downloads the
// file itself. A file that is a link, too large or not a file is refused.
func (r *Runner) FetchRepoFile(ctx context.Context, j Job) (*RepoFileAt, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if envx.PlaintextURL(j.Repo) && !envx.AllowInsecure() {
		return nil, errors.New("the repository URL uses plain http:// or git://: use https:// or ssh")
	}
	m := &masker{out: func(string) {}}
	m.add(j.GitToken)
	gitEnv, cleanup, err := r.gitEnv(j, m)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	env := append(buildEnv(nil), gitEnv...)
	// stdout only: fetching the file's blob on demand prints to stderr
	run := func(dir string, args ...string) (string, error) {
		c := exec.CommandContext(ctx, "git", args...)
		c.Dir, c.Env = dir, env
		var stderr bytes.Buffer
		c.Stderr = &stderr
		out, err := c.Output()
		if err != nil {
			msg := strings.TrimSpace(stderr.String())
			for _, x := range m.secrets {
				msg = strings.ReplaceAll(msg, x, "****")
			}
			if i := strings.LastIndex(msg, "\n"); i >= 0 {
				msg = msg[i+1:]
			}
			if len(msg) > 300 {
				msg = msg[:300]
			}
			if msg == "" {
				msg = err.Error()
			}
			return "", errors.New(msg)
		}
		return string(out), nil
	}
	tmp, err := os.MkdirTemp("", "dockup-file")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	dst := filepath.Join(tmp, "repo")
	base := []string{"clone", "--quiet", "--depth", "1", "--no-checkout"}
	if j.Branch != "" {
		base = append(base, "--branch", j.Branch)
	}
	if _, err := run("", append(append(append([]string{}, base...), "--filter=blob:none"), j.Repo, dst)...); err != nil {
		os.RemoveAll(dst) // servers without partial clone: a plain shallow clone
		if _, err := run("", append(append([]string{}, base...), j.Repo, dst)...); err != nil {
			return nil, err
		}
	}
	out := &RepoFileAt{}
	if c, err := run(dst, "rev-parse", "HEAD"); err == nil {
		out.Commit = strings.TrimSpace(c)
	}
	for _, n := range repocfg.Names {
		ls, err := run(dst, "ls-tree", "HEAD", "--", n)
		if err != nil || strings.TrimSpace(ls) == "" {
			continue
		}
		// <mode> <type> <object>\t<path>
		f := strings.Fields(ls)
		if len(f) < 3 || f[1] != "blob" || (f[0] != "100644" && f[0] != "100755") {
			return nil, fmt.Errorf("%s is not a plain file (a link or a folder)", n)
		}
		if d := filepath.Dir(n); d != "." {
			if dl, err := run(dst, "ls-tree", "HEAD", "--", d); err != nil || !strings.HasPrefix(strings.TrimSpace(dl), "040000 tree") {
				return nil, fmt.Errorf("%s is not a folder", d)
			}
		}
		size, err := run(dst, "cat-file", "-s", f[2])
		if err != nil {
			return nil, err
		}
		if sz, _ := strconv.Atoi(strings.TrimSpace(size)); sz > repocfg.MaxSize {
			return nil, fmt.Errorf("%s is larger than %d KB", n, repocfg.MaxSize>>10)
		}
		text, err := run(dst, "cat-file", "blob", f[2])
		if err != nil {
			return nil, err
		}
		out.Name, out.Text = n, strings.ToValidUTF8(text, "?")
		return out, nil
	}
	return out, nil
}
