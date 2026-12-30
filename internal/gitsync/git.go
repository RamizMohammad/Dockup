// Package gitsync copies a git branch somewhere else: onto a branch of
// another repository, or as a zip or tar.gz archive to object storage (S3 and
// S3-compatible services) or Google Drive. It runs on the hub.
//
// Secrets never reach the log: every token, its base64 form and every key
// are masked in each line before it is written.
package gitsync

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// Repo is one end of a sync: a repository URL, a branch and how to reach it.
type Repo struct {
	URL    string
	Branch string
	Token  string // https access token (or GitHub App installation token)
	SSHKey string // private key for git@ / ssh:// URLs
}

// Log writes masked lines.
type Log struct {
	secrets []string
	out     func(string)
}

// NewLog returns a log that sends each masked line to out.
func NewLog(out func(string)) *Log { return &Log{out: out} }

// Mask hides v (and its base64 form) in every later line.
func (l *Log) Mask(v string) {
	v = strings.TrimSpace(v)
	if len(v) < 4 {
		return
	}
	l.secrets = append(l.secrets, v, base64.StdEncoding.EncodeToString([]byte(v)),
		base64.StdEncoding.EncodeToString([]byte("x-access-token:"+v)))
}

// Clean returns s with every secret replaced.
func (l *Log) Clean(s string) string {
	for _, x := range l.secrets {
		if x != "" {
			s = strings.ReplaceAll(s, x, "****")
		}
	}
	return s
}

// Printf writes one line (or several, split on newlines).
func (l *Log) Printf(format string, a ...any) {
	for _, line := range strings.Split(strings.TrimRight(fmt.Sprintf(format, a...), "\n"), "\n") {
		if l.out != nil {
			l.out(l.Clean(line))
		}
	}
}

// Check refuses repository URLs that would leak a token or are not git.
func Check(r Repo) error {
	if strings.TrimSpace(r.URL) == "" {
		return errors.New("enter the repository URL")
	}
	if r.Branch == "" || strings.HasPrefix(r.Branch, "-") || strings.ContainsAny(r.Branch, " ~^:?*[\\") || strings.Contains(r.Branch, "..") {
		return fmt.Errorf("%q is not a valid branch name", r.Branch)
	}
	if strings.HasPrefix(r.URL, "-") {
		return errors.New("the repository URL cannot start with -")
	}
	if envx.PlaintextURL(r.URL) && !envx.AllowInsecure() {
		return errors.New("refusing plain http:// or git:// repository URLs: use https:// or ssh (or set DOCKUP_ALLOW_INSECURE=1 on a closed network)")
	}
	if u, err := url.Parse(r.URL); err == nil && u.Scheme != "" {
		if u.User != nil && u.Scheme != "ssh" {
			return errors.New("put the token in a credential, not in the repository URL")
		}
		if u.Scheme == "file" || u.Scheme == "ext" {
			return errors.New("only https:// and ssh repository URLs are supported")
		}
	}
	if r.Token != "" {
		u, err := url.Parse(r.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return errors.New("an access token can only be used with an https:// repository URL")
		}
	}
	return nil
}

// cache is a bare repository kept between runs, so each run fetches only
// what is new.
type cache struct {
	dir string
	log *Log
}

func openCache(dir string, l *Log) (*cache, error) {
	if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
		return nil, err
	}
	c := &cache{dir: dir, log: l}
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); err != nil {
		os.RemoveAll(dir)
		if _, err := c.git(context.Background(), nil, "init", "--bare", "-q", dir); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// env is what git needs to reach r: the token as a header for r's URL only
// (never sent to another host, a redirect or a submodule), or the SSH key.
func (c *cache) env(r Repo) ([]string, func(), error) {
	env := []string{"GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=true", "SSH_ASKPASS=true", "GIT_CONFIG_NOSYSTEM=1"}
	done := func() {}
	if r.Token != "" {
		b := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + r.Token))
		c.log.Mask(r.Token)
		env = append(env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http."+r.URL+".extraHeader",
			"GIT_CONFIG_VALUE_0=Authorization: Basic "+b)
	}
	if r.SSHKey != "" {
		dir, err := os.MkdirTemp("", "dockup-sync-ssh")
		if err != nil {
			return nil, done, err
		}
		key := r.SSHKey
		if !strings.HasSuffix(key, "\n") {
			key += "\n"
		}
		kp := filepath.Join(dir, "id")
		if err := os.WriteFile(kp, []byte(key), 0o600); err != nil {
			os.RemoveAll(dir)
			return nil, done, err
		}
		env = append(env, "GIT_SSH_COMMAND=ssh -i "+kp+" -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o BatchMode=yes")
		done = func() { os.RemoveAll(dir) }
	}
	return env, done, nil
}

// git runs git in the cache with extra env and returns its trimmed output.
// Output lines go to the log when quiet is false.
func (c *cache) git(ctx context.Context, extra []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if !(len(args) > 0 && args[0] == "init") {
		cmd.Args = append([]string{"git", "--git-dir", c.dir}, args...)
	}
	cmd.Env = append(baseEnv(), extra...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		msg := strings.TrimSpace(c.log.Clean(errb.String()))
		if msg == "" {
			msg = err.Error()
		}
		if i := strings.LastIndex(msg, "\n"); i >= 0 && len(msg) > 600 {
			msg = msg[i+1:]
		}
		return "", errors.New(msg)
	}
	return strings.TrimSpace(out.String()), nil
}

// baseEnv is the hub's environment without anything git would read as an
// instruction from the process (an inherited GIT_DIR, for one).
func baseEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// remote runs a git command that talks to r.
func (c *cache) remote(ctx context.Context, r Repo, args ...string) (string, error) {
	env, done, err := c.env(r)
	if err != nil {
		return "", err
	}
	defer done()
	return c.git(ctx, env, args...)
}

// head is the commit at the tip of r's branch on the remote ("" when the
// branch does not exist).
func (c *cache) head(ctx context.Context, r Repo) (string, error) {
	out, err := c.remote(ctx, r, "ls-remote", "--heads", "--", r.URL, "refs/heads/"+r.Branch)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[1] == "refs/heads/"+r.Branch {
			return f[0], nil
		}
	}
	return "", nil
}

// fetch brings r's branch into the cache as ref; depth 0 fetches all of it.
func (c *cache) fetch(ctx context.Context, r Repo, ref string, depth int) error {
	args := []string{"fetch", "--no-tags", "--quiet", "--no-write-fetch-head"}
	if depth > 0 {
		args = append(args, "--depth", strconv.Itoa(depth))
	} else if c.shallow() {
		args = append(args, "--unshallow")
	}
	args = append(args, "--", r.URL, "+refs/heads/"+r.Branch+":"+ref)
	_, err := c.remote(ctx, r, args...)
	return err
}

func (c *cache) shallow() bool {
	_, err := os.Stat(filepath.Join(c.dir, "shallow"))
	return err == nil
}

// Head returns the commit at the tip of r's branch ("" when it is missing),
// for a quick check without touching any cache.
func Head(ctx context.Context, tmp string, r Repo, l *Log) (string, error) {
	if err := Check(r); err != nil {
		return "", err
	}
	c := &cache{dir: tmp, log: l}
	env, done, err := c.env(r)
	if err != nil {
		return "", err
	}
	defer done()
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", "--", r.URL, "refs/heads/"+r.Branch)
	cmd.Env = append(baseEnv(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(l.Clean(errb.String()))
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == "refs/heads/"+r.Branch {
			return f[0], nil
		}
	}
	return "", nil
}

// Result is what one run did.
type Result struct {
	Commit  string // source commit
	Subject string // its first line
	Before  string // target branch before the run (git), "" when it did not exist
	Kind    string // git: same | created | fast-forward | forced; archive: archived
	Ahead   int    // commits the target gained
	Dropped int    // forced: commits of the target that were replaced
	Saved   string // forced: ref in the cache that keeps the replaced commits
	Made    string // committed: the new commit Dockup made on the target
	Outside int    // committed: commits made on the target outside Dockup since its last commit
}

// Branch makes dst's branch match src's branch. Without force it only
// fast-forwards: when dst has commits that src lacks it stops and changes
// nothing. With force it overwrites them (with a lease, so a push that lands
// on dst during the run is never lost unseen) and keeps the replaced tip in
// the cache under refs/dockup/replaced/.
func Branch(ctx context.Context, cacheDir string, src, dst Repo, force bool, l *Log) (Result, error) {
	var res Result
	for _, r := range []Repo{src, dst} {
		if err := Check(r); err != nil {
			return res, err
		}
	}
	c, err := openCache(cacheDir, l)
	if err != nil {
		return res, err
	}
	l.Printf("Fetching %s (%s)", src.URL, src.Branch)
	if err := c.fetch(ctx, src, "refs/dockup/src", 0); err != nil {
		return res, fmt.Errorf("fetch the source: %w", err)
	}
	res.Commit, _ = c.git(ctx, nil, "rev-parse", "refs/dockup/src")
	res.Subject, _ = c.git(ctx, nil, "log", "-1", "--format=%s", "refs/dockup/src")
	l.Printf("Source is at %s %s", short(res.Commit), res.Subject)

	l.Printf("Checking %s (%s)", dst.URL, dst.Branch)
	before, err := c.head(ctx, dst)
	if err != nil {
		return res, fmt.Errorf("reach the target: %w", err)
	}
	res.Before = before
	push := func(extra ...string) error {
		args := append([]string{"push", "--quiet", "--no-verify"}, extra...)
		args = append(args, "--", dst.URL, res.Commit+":refs/heads/"+dst.Branch)
		_, err := c.remote(ctx, dst, args...)
		if err != nil {
			return pushErr(err)
		}
		return nil
	}
	switch {
	case before == res.Commit:
		res.Kind = "same"
		l.Printf("The target branch is already at %s: nothing to push", short(res.Commit))
		return res, nil
	case before == "":
		n, _ := c.git(ctx, nil, "rev-list", "--count", "refs/dockup/src")
		res.Ahead, _ = strconv.Atoi(n)
		l.Printf("The target has no branch %s yet: creating it", dst.Branch)
		if err := push(); err != nil {
			return res, err
		}
		res.Kind = "created"
		l.Printf("Created %s at %s", dst.Branch, short(res.Commit))
		return res, nil
	}
	if err := c.fetch(ctx, dst, "refs/dockup/dst", 0); err != nil {
		return res, fmt.Errorf("fetch the target: %w", err)
	}
	cur, _ := c.git(ctx, nil, "rev-parse", "refs/dockup/dst")
	if cur != "" && cur != before {
		before, res.Before = cur, cur // someone pushed between the two looks
	}
	ahead, _ := c.git(ctx, nil, "rev-list", "--count", before+".."+res.Commit)
	behind, _ := c.git(ctx, nil, "rev-list", "--count", res.Commit+".."+before)
	res.Ahead, _ = strconv.Atoi(ahead)
	res.Dropped, _ = strconv.Atoi(behind)
	if res.Dropped == 0 {
		l.Printf("Fast-forward: %d new commit(s)", res.Ahead)
		if err := push(); err != nil {
			return res, err
		}
		res.Kind = "fast-forward"
		l.Printf("Pushed %s → %s", short(before), short(res.Commit))
		return res, nil
	}
	if !force {
		return res, fmt.Errorf("the target branch has %d commit(s) that the source does not have, so nothing was pushed. "+
			"Merge them into the source, or switch this sync to Mirror to overwrite them", res.Dropped)
	}
	res.Saved = "refs/dockup/replaced/" + time.Now().UTC().Format("20060102-150405")
	if _, err := c.git(ctx, nil, "update-ref", res.Saved, before); err != nil {
		return res, fmt.Errorf("keep the replaced commits: %w", err)
	}
	l.Printf("Mirror: replacing %d commit(s) on the target (old tip %s is kept on the hub as %s)", res.Dropped, short(before), res.Saved)
	if err := push("--force-with-lease=refs/heads/" + dst.Branch + ":" + before); err != nil {
		return res, err
	}
	res.Kind = "forced"
	l.Printf("Force-pushed %s → %s", short(before), short(res.Commit))
	return res, nil
}

// Identity is who the commits of a Commit as sync are by. The committer
// defaults to the author. Message is a template: {subject}, {commit},
// {sha}, {branch}, {repo} and {date} are filled in from the source.
type Identity struct {
	Name, Email                   string
	CommitterName, CommitterEmail string
	Message                       string
	Repo                          string // the source repository's short name, for {repo}
}

// DefaultMessage is the commit message when a sync sets none.
const DefaultMessage = "Sync {commit}: {subject}"

var reEmail = regexp.MustCompile(`^[^\s@<>,;"]+@[^\s@<>,;"]+\.[^\s@<>,;".]+$`)

// CheckIdentity refuses names and emails git would mangle.
func CheckIdentity(name, email, what string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return fmt.Errorf("%s: enter a name", what)
	case len(name) > 100 || strings.ContainsAny(name, "<>\n\r\x00"):
		return fmt.Errorf("%s: the name may not hold < > or a line break (up to 100 characters)", what)
	case len(email) > 200 || !reEmail.MatchString(email):
		return fmt.Errorf("%s: %q is not an email address", what, email)
	}
	return nil
}

// render fills in a message template.
func (id Identity) render(sha, subject, branch string) string {
	t := strings.TrimSpace(id.Message)
	if t == "" {
		t = DefaultMessage
	}
	m := strings.NewReplacer("{subject}", subject, "{commit}", short(sha), "{sha}", sha, "{branch}", branch,
		"{repo}", id.Repo, "{date}", time.Now().UTC().Format("2006-01-02 15:04 UTC")).Replace(t)
	if m = strings.TrimSpace(m); m == "" {
		m = "Sync " + short(sha)
	}
	return m + "\n"
}

func (id Identity) env() []string {
	cn, ce := id.CommitterName, id.CommitterEmail
	if cn == "" || ce == "" {
		cn, ce = id.Name, id.Email
	}
	return []string{"GIT_AUTHOR_NAME=" + id.Name, "GIT_AUTHOR_EMAIL=" + id.Email, "GIT_COMMITTER_NAME=" + cn, "GIT_COMMITTER_EMAIL=" + ce}
}

// Commit makes dst's branch hold the files of src's branch by adding one new
// commit by id on top of dst's history, instead of copying src's commits.
// Nothing is committed when the files already match. last is the target
// commit of the last run that worked: when dst moved since (someone pushed
// to it outside Dockup) it stops and changes nothing, unless force is set,
// then it commits on top anyway. It never force-pushes: dst's history is kept.
func Commit(ctx context.Context, cacheDir string, src, dst Repo, id Identity, last string, force bool, l *Log) (Result, error) {
	var res Result
	for _, r := range []Repo{src, dst} {
		if err := Check(r); err != nil {
			return res, err
		}
	}
	if err := CheckIdentity(id.Name, id.Email, "Commit as"); err != nil {
		return res, err
	}
	if id.CommitterName != "" || id.CommitterEmail != "" {
		if err := CheckIdentity(id.CommitterName, id.CommitterEmail, "Committer"); err != nil {
			return res, err
		}
	}
	c, err := openCache(cacheDir, l)
	if err != nil {
		return res, err
	}
	l.Printf("Fetching %s (%s)", src.URL, src.Branch)
	if err := c.fetch(ctx, src, "refs/dockup/src", 0); err != nil {
		return res, fmt.Errorf("fetch the source: %w", err)
	}
	res.Commit, _ = c.git(ctx, nil, "rev-parse", "refs/dockup/src")
	res.Subject, _ = c.git(ctx, nil, "log", "-1", "--format=%s", "refs/dockup/src")
	tree, err := c.git(ctx, nil, "rev-parse", "refs/dockup/src^{tree}")
	if err != nil || tree == "" {
		return res, fmt.Errorf("read the source files: %v", err)
	}
	l.Printf("Source is at %s %s", short(res.Commit), res.Subject)

	l.Printf("Checking %s (%s)", dst.URL, dst.Branch)
	before, err := c.head(ctx, dst)
	if err != nil {
		return res, fmt.Errorf("reach the target: %w", err)
	}
	var parent []string
	if before != "" {
		if err := c.fetch(ctx, dst, "refs/dockup/dst", 0); err != nil {
			return res, fmt.Errorf("fetch the target: %w", err)
		}
		if cur, _ := c.git(ctx, nil, "rev-parse", "refs/dockup/dst"); cur != "" {
			before = cur // someone may have pushed between the two looks
		}
		res.Before = before
		if t, _ := c.git(ctx, nil, "rev-parse", before+"^{tree}"); t == tree {
			res.Kind = "same"
			l.Printf("The target branch already holds the same files as %s: nothing to commit", short(res.Commit))
			return res, nil
		}
		if last != "" && last != before {
			n := -1
			if _, err := c.git(ctx, nil, "merge-base", "--is-ancestor", last, before); err == nil {
				v, _ := c.git(ctx, nil, "rev-list", "--count", last+".."+before)
				n, _ = strconv.Atoi(v)
			}
			res.Outside = n
			what := "was changed outside Dockup since its last commit"
			if n > 0 {
				what = fmt.Sprintf("got %d commit(s) from outside Dockup since its last commit", n)
			}
			if !force {
				return res, fmt.Errorf("the target branch %s, so nothing was pushed. Bring those changes into the source, "+
					"or switch this sync to Overwrite to commit the source's files on top anyway", what)
			}
			l.Printf("The target branch %s: committing on top anyway, so the source's files replace those changes (the commits stay in the history)", what)
		} else if last == "" {
			l.Printf("First commit of this sync: it goes on top of the target's history")
		}
		parent = []string{"-p", before}
	} else {
		l.Printf("The target has no branch %s yet: creating it with one commit", dst.Branch)
	}
	args := append([]string{"commit-tree", "--no-gpg-sign", tree}, parent...)
	args = append(args, "-m", id.render(res.Commit, res.Subject, src.Branch))
	made, err := c.git(ctx, id.env(), args...)
	if err != nil {
		return res, fmt.Errorf("make the commit: %w", err)
	}
	res.Made = made
	who := id.Name + " <" + id.Email + ">"
	if id.CommitterName != "" && id.CommitterEmail != "" && (id.CommitterName != id.Name || id.CommitterEmail != id.Email) {
		who += ", committed by " + id.CommitterName + " <" + id.CommitterEmail + ">"
	}
	l.Printf("Made commit %s as %s", short(made), who)
	_, err = c.remote(ctx, dst, "push", "--quiet", "--no-verify", "--force-with-lease=refs/heads/"+dst.Branch+":"+before,
		"--", dst.URL, made+":refs/heads/"+dst.Branch)
	if err != nil {
		return res, pushErr(err)
	}
	res.Kind, res.Ahead = "committed", 1
	if before == "" {
		l.Printf("Created %s at %s", dst.Branch, short(made))
	} else {
		l.Printf("Pushed %s → %s", short(before), short(made))
	}
	return res, nil
}

// pushErr explains the usual reasons a push is refused.
func pushErr(err error) error {
	m := err.Error()
	low := strings.ToLower(m)
	switch {
	case strings.Contains(low, "workflow") && strings.Contains(low, "permission"):
		return fmt.Errorf("push refused: the commits change .github/workflows and the token may not. Give the token the workflow scope (or the GitHub App Workflows: write). GitHub said: %s", m)
	case strings.Contains(low, "protected branch") || strings.Contains(low, "gh006") || strings.Contains(low, "pre-receive hook declined"):
		return fmt.Errorf("push refused by a branch protection rule on the target. Allow this token (or the GitHub App) to push there, or sync into another branch. The host said: %s", m)
	case strings.Contains(low, "stale info") || strings.Contains(low, "fetch first") || strings.Contains(low, "non-fast-forward"):
		return fmt.Errorf("the target branch moved during the run, so nothing was overwritten. Run the sync again: %s", m)
	case strings.Contains(low, "403") || strings.Contains(low, "permission") || strings.Contains(low, "denied") || strings.Contains(low, "not allowed"):
		return fmt.Errorf("push refused: the target's credential can read but not write. Use a token with write access (with the GitHub App, Contents: Read and write). The host said: %s", m)
	}
	return fmt.Errorf("push: %s", m)
}

// Archive writes src's branch to out as a zip or tar.gz, every path under
// prefix/. Only the tip is fetched.
func Archive(ctx context.Context, cacheDir string, src Repo, format, prefix, out string, l *Log) (Result, error) {
	var res Result
	if err := Check(src); err != nil {
		return res, err
	}
	if format != "zip" && format != "tar.gz" {
		return res, errors.New("format must be zip or tar.gz")
	}
	c, err := openCache(cacheDir, l)
	if err != nil {
		return res, err
	}
	l.Printf("Fetching %s (%s)", src.URL, src.Branch)
	if err := c.fetch(ctx, src, "refs/dockup/src", 1); err != nil {
		return res, fmt.Errorf("fetch the source: %w", err)
	}
	res.Commit, _ = c.git(ctx, nil, "rev-parse", "refs/dockup/src")
	res.Subject, _ = c.git(ctx, nil, "log", "-1", "--format=%s", "refs/dockup/src")
	l.Printf("Source is at %s %s", short(res.Commit), res.Subject)
	if _, err := c.git(ctx, nil, "archive", "--format="+format, "--prefix="+prefix+"/", "-o", out, "refs/dockup/src"); err != nil {
		return res, fmt.Errorf("archive: %w", err)
	}
	if fi, err := os.Stat(out); err == nil {
		l.Printf("Archived %s (%s)", filepath.Base(out), Size(fi.Size()))
	}
	res.Kind = "archived"
	return res, nil
}

// Size is a byte count for people.
func Size(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func short(c string) string {
	if len(c) > 7 {
		return c[:7]
	}
	return c
}
