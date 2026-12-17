package runner

// Job helpers. When Dockup runs in a container, a project folder on the server
// (a git checkout folder or a compose path) is only usable if it is mounted
// into that container at the same path. Rather than asking for a volume per
// folder, Dockup runs such a job in a short-lived helper container: its own
// image, with its own mounts, environment and network, plus that one folder
// mounted at the same path. Git, compose and the hooks then see the folder
// exactly where the server has it.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// helperEnv is set in a job helper to the ID of the Dockup container that
// started it.
const helperEnv = "DOCKUP_HELPER_OF"

// ownerEnv carries uid:gid of the folder's owner on the server, so files the
// helper creates there belong to that user and not to root.
const ownerEnv = "DOCKUP_CHECKOUT_OWNER"

// jobFolder returns the server folder a job works in, if the project chose one.
func jobFolder(j Job) string {
	switch {
	case j.CheckOnly:
		return ""
	case j.SourceKind == "git" && j.CheckoutDir != "":
		return filepath.Clean(j.CheckoutDir)
	case j.SourceKind == "path" && filepath.IsAbs(j.Path):
		p := filepath.Clean(j.Path)
		root := envx.Get("HOST_ROOT")
		if root == "" || !isDir(root) {
			if e := strings.ToLower(filepath.Ext(p)); e == ".yml" || e == ".yaml" {
				p = filepath.Dir(p)
			}
			return p
		}
		fi, err := os.Stat(filepath.Join(root, p))
		if err != nil {
			return "" // not on the server either: the job reports it
		}
		if !fi.IsDir() { // a compose file: its folder
			p = filepath.Dir(p)
		}
		return p
	}
	return ""
}

// NeedsHelper reports whether dir, a folder on the server, is missing from
// Dockup's container, so a job using it runs in a helper that mounts it.
func NeedsHelper(dir string) bool {
	if dir == "" || os.Getenv(helperEnv) != "" || !inContainer() {
		return false
	}
	mp, ok := mountPointFor(filepath.Clean(dir))
	return ok && mp == "/"
}

// runInHelper runs j in a helper container that mounts dir at the same path,
// relaying its console lines to logf.
func (r *Runner) runInHelper(ctx context.Context, j Job, dir string, logf func(string)) (res Result) {
	fail := func(err error) Result {
		m := &masker{out: logf}
		if j.SourceKind == "git" {
			m.begin("checkout")
		} else {
			m.begin("prepare")
		}
		m.end("failed")
		return Result{Err: err.Error()}
	}
	env := os.Environ()
	me := r.self(ctx, env)
	if me == nil || me.Image == "" {
		return fail(fmt.Errorf("%s is not mounted into Dockup's container, and Dockup could not find its own container to start a helper that mounts it. "+
			"Add `- %s:%s` (the same path on both sides) to the volumes of %s", dir, dir, dir, composeWhere()))
	}
	name := "dockup-job-" + ComposeName(j.BuildID)
	if j.BuildID == "" {
		name += strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	args := []string{"run", "--rm", "-i", "--name", name,
		"--label", "dockup.role=job", "--label", "dockup.build=" + j.BuildID,
		"--volumes-from", me.ID, // the Docker socket, data folder and host view, as Dockup has them
		"-v", dir + ":" + dir, // the job's folder, at the same path
		"--network", "container:" + me.ID, // same network, DNS and proxies as Dockup
		"--entrypoint", "dockup"}
	if me.Config.User != "" {
		args = append(args, "--user", me.Config.User)
	}
	for _, kv := range env {
		k := strings.SplitN(kv, "=", 2)[0]
		switch {
		case k == "" || k == "PATH" || k == "HOME" || k == "HOSTNAME" || k == "PWD" || k == helperEnv || k == ownerEnv:
		case envx.Internal(k) && secretKey.MatchString(k): // agent token, secret key, admin password, OAuth secrets
		default:
			args = append(args, "-e", k) // the value comes from this process, not the command line
		}
	}
	args = append(args, "-e", helperEnv+"="+me.ID)
	if o := hostOwner(dir); o != "" {
		args = append(args, "-e", ownerEnv+"="+o)
	}
	args = append(args, me.Image, "run-job", r.WorkDir)

	in, err := json.Marshal(j)
	if err != nil {
		return fail(err)
	}
	c := exec.Command("docker", args...)
	c.Env = env
	c.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	c.Stderr = &limited{w: &stderr, n: 16 << 10}
	out, err := c.StdoutPipe()
	if err != nil {
		return fail(err)
	}
	if err := c.Start(); err != nil {
		return fail(fmt.Errorf("could not start a helper container for %s: %v", dir, err))
	}
	stop := make(chan struct{})
	var once sync.Once
	go func() {
		select {
		case <-ctx.Done():
			kctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			exec.CommandContext(kctx, "docker", "rm", "-f", name).Run()
			cancel()
		case <-stop:
		}
	}()
	defer once.Do(func() { close(stop) })

	got, lines := false, 0
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		var msg struct {
			L *string `json:"l"`
			R *Result `json:"r"`
		}
		if json.Unmarshal([]byte(line), &msg) == nil && (msg.L != nil || msg.R != nil) {
			if msg.L != nil {
				logf(*msg.L)
				lines++
			}
			if msg.R != nil {
				res, got = *msg.R, true
			}
			continue
		}
		logf(line)
	}
	werr := c.Wait()
	if got {
		return res
	}
	if ctx.Err() != nil {
		return Result{Err: ctx.Err().Error()}
	}
	why := strings.TrimSpace(stderr.String())
	if why == "" && werr != nil {
		why = werr.Error()
	}
	if lines == 0 {
		return fail(fmt.Errorf("the helper container for %s did not start: %s", dir, why))
	}
	return Result{Err: "the helper container stopped before the job finished: " + why}
}

// ServeHelper runs inside a job helper: it reads a job from in, runs it, and
// writes its console lines and result to out as JSON lines.
func ServeHelper(ctx context.Context, workDir string, in io.Reader, out io.Writer) error {
	var j Job
	if err := json.NewDecoder(in).Decode(&j); err != nil {
		return fmt.Errorf("reading the job: %w", err)
	}
	if os.Getenv(helperEnv) == "" {
		return errors.New("run-job only runs in a job helper container started by Dockup")
	}
	var mu sync.Mutex
	enc := json.NewEncoder(out)
	send := func(v any) {
		mu.Lock()
		enc.Encode(v)
		mu.Unlock()
	}
	r := &Runner{WorkDir: workDir}
	res := r.Run(ctx, j, func(s string) { send(map[string]string{"l": s}) })
	send(map[string]any{"r": res})
	return nil
}

// hostOwner returns uid:gid of the closest existing folder at or above dir on
// the server, when that is not root, so the helper can hand its files over.
func hostOwner(dir string) string {
	root := envx.Get("HOST_ROOT")
	if root == "" || !isDir(root) {
		return ""
	}
	for p := filepath.Clean(dir); ; p = filepath.Dir(p) {
		if fi, err := os.Stat(filepath.Join(root, p)); err == nil {
			st, ok := fi.Sys().(*syscall.Stat_t)
			if !ok || st.Uid == 0 {
				return ""
			}
			return fmt.Sprintf("%d:%d", st.Uid, st.Gid)
		}
		if p == "/" {
			return ""
		}
	}
}

// checkoutOwner parses ownerEnv.
func checkoutOwner() (uid, gid int, ok bool) {
	v := os.Getenv(ownerEnv)
	a, b, found := strings.Cut(v, ":")
	if !found {
		return 0, 0, false
	}
	u, err1 := strconv.Atoi(a)
	g, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil || u <= 0 {
		return 0, 0, false
	}
	return u, g, true
}

// chownCheckout gives the checkout's git data and tracked files to the
// folder's owner on the server. Files the stack's containers create there
// (databases, uploads) are left as they are.
func (r *Runner) chownCheckout(ctx context.Context, dir string, env []string, uid, gid int) {
	os.Lchown(dir, uid, gid)
	filepath.Walk(filepath.Join(dir, ".git"), func(p string, _ os.FileInfo, err error) error {
		if err == nil {
			os.Lchown(p, uid, gid)
		}
		return nil
	})
	out, err := r.capture(ctx, dir, env, "git", "ls-files", "-z")
	if err != nil {
		return
	}
	seen := map[string]bool{}
	for _, f := range strings.Split(out, "\x00") {
		if f == "" {
			continue
		}
		p := filepath.Join(dir, f)
		os.Lchown(p, uid, gid)
		for d := filepath.Dir(p); d != dir && strings.HasPrefix(d, dir+"/") && !seen[d]; d = filepath.Dir(d) {
			seen[d] = true
			os.Lchown(d, uid, gid)
		}
	}
}

// limited writes at most n bytes to w and drops the rest.
type limited struct {
	w io.Writer
	n int
}

func (l *limited) Write(p []byte) (int, error) {
	if l.n > 0 {
		k := len(p)
		if k > l.n {
			k = l.n
		}
		l.w.Write(p[:k])
		l.n -= k
	}
	return len(p), nil
}
