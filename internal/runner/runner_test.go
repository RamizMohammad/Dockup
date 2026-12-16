package runner

import (
	"context"
	"encoding/base64"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeDocker puts a stub `docker` first on PATH that records its arguments.
func fakeDocker(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	rec := filepath.Join(dir, "calls.log")
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = compose ] && [ \"$2\" = version ]; then exit 0; fi\n" +
		"echo \"$@\" >> " + rec + "\n" +
		"echo \"out: $@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return rec
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestGitDeployAndRollback(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	rec := fakeDocker(t)
	repo := t.TempDir()
	git(t, repo, "init", "-b", "main")
	os.WriteFile(filepath.Join(repo, "compose.yaml"), []byte("services: {}\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "v.txt"), []byte("1"), 0o644)
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "one")
	c1 := git(t, repo, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(repo, "v.txt"), []byte("2"), 0o644)
	git(t, repo, "commit", "-am", "two")
	c2 := git(t, repo, "rev-parse", "HEAD")

	r := &Runner{WorkDir: t.TempDir()}
	var lines []string
	logf := func(s string) { lines = append(lines, s) }
	job := Job{BuildID: "b1", Action: "deploy", ProjectID: "p1", ComposeProject: "demo", SourceKind: "git", Repo: repo, Branch: "main",
		EnvInline: "SECRET=hunter2hunter2", HealthSecs: 1}

	res := r.Run(context.Background(), job, logf)
	if res.Err != "" || res.Commit != c2 {
		t.Fatalf("deploy: err=%q commit=%q want %q\n%s", res.Err, res.Commit, c2, strings.Join(lines, "\n"))
	}
	// roll back to the first commit
	job.Commit = c1
	res = r.Run(context.Background(), job, logf)
	if res.Err != "" || res.Commit != c1 {
		t.Fatalf("rollback: err=%q commit=%q want %q", res.Err, res.Commit, c1)
	}
	calls, _ := os.ReadFile(rec)
	if !strings.Contains(string(calls), "up -d --build --remove-orphans") || strings.Contains(string(calls), "compose compose") {
		t.Fatalf("unexpected docker calls:\n%s", calls)
	}
	// CheckOnly reports the remote head without deploying
	job.CheckOnly, job.Commit = true, ""
	res = r.Run(context.Background(), job, logf)
	if res.Err != "" || res.Commit != c2 {
		t.Fatalf("poll: err=%q commit=%q want %q", res.Err, res.Commit, c2)
	}
}

func TestSecretsMaskedAndCancel(t *testing.T) {
	fakeDocker(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "compose.yaml"), []byte("services: {}\n"), 0o644)
	r := &Runner{WorkDir: t.TempDir()}
	var lines []string
	job := Job{BuildID: "b", Action: "deploy", ProjectID: "p", ComposeProject: "x", SourceKind: "path", Path: dir,
		GitToken: "tok_supersecret", PreCmd: "echo token=tok_supersecret"}
	res := r.Run(context.Background(), job, func(s string) { lines = append(lines, s) })
	if res.Err != "" {
		t.Fatal(res.Err)
	}
	if strings.Contains(strings.Join(lines, "\n"), "tok_supersecret") {
		t.Fatalf("secret leaked in log:\n%s", strings.Join(lines, "\n"))
	}

	// cancellation kills the running command group
	job.PreCmd, job.GitToken = "sleep 30", ""
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(300 * time.Millisecond); cancel() }()
	start := time.Now()
	res = r.Run(ctx, job, func(string) {})
	if res.Err == "" || time.Since(start) > 5*time.Second {
		t.Fatalf("cancel did not stop the job quickly: err=%q after %s", res.Err, time.Since(start))
	}
}

func TestMissingComposeFile(t *testing.T) {
	fakeDocker(t)
	r := &Runner{WorkDir: t.TempDir()}
	res := r.Run(context.Background(), Job{Action: "deploy", ProjectID: "p", ComposeProject: "x", SourceKind: "path", Path: t.TempDir()}, func(string) {})
	if !strings.Contains(res.Err, "no compose file") {
		t.Fatalf("got %q", res.Err)
	}
}

func TestRepoURLChangeFollowed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	fakeDocker(t)
	mk := func(content string) (string, string) {
		repo := t.TempDir()
		git(t, repo, "init", "-b", "main")
		os.WriteFile(filepath.Join(repo, "compose.yaml"), []byte("services: {}\n"), 0o644)
		os.WriteFile(filepath.Join(repo, "who.txt"), []byte(content), 0o644)
		git(t, repo, "add", ".")
		git(t, repo, "commit", "-m", content)
		return repo, git(t, repo, "rev-parse", "HEAD")
	}
	a, _ := mk("a")
	b, cb := mk("b")
	r := &Runner{WorkDir: t.TempDir()}
	job := Job{Action: "deploy", ProjectID: "p", ComposeProject: "x", SourceKind: "git", Repo: a, Branch: "main"}
	if res := r.Run(context.Background(), job, func(string) {}); res.Err != "" {
		t.Fatal(res.Err)
	}
	job.Repo = b
	res := r.Run(context.Background(), job, func(string) {})
	if res.Err != "" || res.Commit != cb {
		t.Fatalf("after repo change: err=%q commit=%q want %q", res.Err, res.Commit, cb)
	}
}

func TestEnvHygieneAndStages(t *testing.T) {
	fakeDocker(t)
	t.Setenv("DOCKUP_SECRET_KEY", "must-not-leak")
	t.Setenv("DEPLOYHUB_SECRET_KEY", "must-not-leak-either")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "compose.yaml"), []byte("services: {}\n"), 0o644)
	work := t.TempDir()
	r := &Runner{WorkDir: work}
	var lines []string
	job := Job{Action: "deploy", ProjectID: "p", ComposeProject: "x", SourceKind: "path", Path: dir,
		EnvInline: "NODE_ENV=production\nDB_PASSWORD=abcd1234\nLONG=0123456789abcdef",
		Params:    map[string]string{"TOKEN_P": "param-secret-value"}, SecretParams: []string{"TOKEN_P"},
		PreCmd:  "env | grep -c -e DOCKUP_ -e DEPLOYHUB_ || true; echo production abcd1234 0123456789abcdef $TOKEN_P",
		PostCmd: "true"}
	res := r.Run(context.Background(), job, func(s string) { lines = append(lines, s) })
	if res.Err != "" {
		t.Fatal(res.Err)
	}
	out := strings.Join(lines, "\n")
	for _, leak := range []string{"must-not-leak", "must-not-leak-either", "abcd1234", "0123456789abcdef", "param-secret-value"} {
		if strings.Contains(out, leak) {
			t.Errorf("%q leaked:\n%s", leak, out)
		}
	}
	if !strings.Contains(out, "\n0\n") {
		t.Errorf("DOCKUP_ vars reached the build:\n%s", out)
	}
	if !strings.Contains(out, "production") {
		t.Errorf("short non-secret value should stay readable:\n%s", out)
	}
	if ents, _ := os.ReadDir(filepath.Join(work, "env")); len(ents) != 0 {
		t.Errorf("decrypted env file left on disk: %v", ents)
	}
	var stages []string
	for _, l := range lines {
		if strings.HasPrefix(l, StagePrefix) {
			stages = append(stages, strings.TrimPrefix(l, StagePrefix))
		}
	}
	want := "prepare running|prepare success|pre-deploy running|pre-deploy success|up running|up success|post-deploy running|post-deploy success"
	if strings.Join(stages, "|") != want {
		t.Errorf("stages = %v", stages)
	}
}

// A compose file in a sub-folder that loads `env_file: .env` (a file the
// repository does not have) gets the project's env under that name.
func TestDotEnvForGitCheckouts(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	bin, rec := t.TempDir(), filepath.Join(t.TempDir(), "calls.log")
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = compose ] && [ \"$2\" = version ]; then exit 0; fi\n" +
		"echo \"DIR=$(pwd) DOTENV=$(cat .env 2>/dev/null | tr '\\n' ' ')\" >> " + rec + "\n"
	os.WriteFile(filepath.Join(bin, "docker"), []byte(script), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	repo := t.TempDir()
	git(t, repo, "init", "-b", "qa")
	os.MkdirAll(filepath.Join(repo, "app"), 0o755)
	os.WriteFile(filepath.Join(repo, "app", "docker-compose.yml"), []byte("services: {}\n"), 0o644)
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "one")
	serverEnv := filepath.Join(t.TempDir(), "confess.env")
	os.WriteFile(serverEnv, []byte("DB_URL=postgres://x\nMODE=server"), 0o600)

	r := &Runner{WorkDir: t.TempDir()}
	job := Job{BuildID: "b1", Action: "deploy", ProjectID: "p1", ComposeProject: "confess", SourceKind: "git", Repo: repo, Branch: "qa",
		ComposeFile: "app/docker-compose.yml", EnvFile: serverEnv, EnvInline: "MODE=inline"}
	if res := r.Run(context.Background(), job, func(string) {}); res.Err != "" {
		t.Fatal(res.Err)
	}
	calls, _ := os.ReadFile(rec)
	if !strings.Contains(string(calls), "DOTENV=DB_URL=postgres://x MODE=server MODE=inline") {
		t.Fatalf("compose did not see the project env as .env: %s", calls)
	}
	checkout := filepath.Join(r.WorkDir, "checkouts", "p1", "app")
	if _, err := os.Stat(filepath.Join(checkout, ".env")); !os.IsNotExist(err) {
		t.Fatal("the decrypted .env must be removed after the run")
	}

	// a .env committed to the repository is never overwritten
	os.WriteFile(filepath.Join(repo, "app", ".env"), []byte("FROM_REPO=1\n"), 0o644)
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "two")
	os.Remove(rec)
	if res := r.Run(context.Background(), job, func(string) {}); res.Err != "" {
		t.Fatal(res.Err)
	}
	calls, _ = os.ReadFile(rec)
	if !strings.Contains(string(calls), "DOTENV=FROM_REPO=1") || strings.Contains(string(calls), "postgres") {
		t.Fatalf("committed .env was replaced: %s", calls)
	}
	if b, _ := os.ReadFile(filepath.Join(checkout, ".env")); string(b) != "FROM_REPO=1\n" {
		t.Fatal("committed .env was deleted or changed")
	}
}

// Env files outside the container are read through the read-only host mount.
func TestEnvFileThroughHostRoot(t *testing.T) {
	host := t.TempDir()
	os.MkdirAll(filepath.Join(host, "opt", "conf"), 0o755)
	os.WriteFile(filepath.Join(host, "opt", "conf", ".env"), []byte("A=1\n"), 0o644)
	t.Setenv("DOCKUP_HOST_ROOT", host)
	got, err := HostPath("/opt/conf/.env")
	if err != nil || got != filepath.Join(host, "opt", "conf", ".env") {
		t.Fatalf("host path: %q %v", got, err)
	}
	if _, err := HostPath("/opt/conf/missing.env"); err == nil || !strings.Contains(err.Error(), "looked on the host too") {
		t.Fatalf("missing file: %v", err)
	}
	// a path that exists as is wins over the host mount
	local := filepath.Join(t.TempDir(), "x.env")
	os.WriteFile(local, []byte("B=2\n"), 0o644)
	if got, _ := HostPath(local); got != local {
		t.Fatalf("local path not preferred: %s", got)
	}
}

func TestInspectRepoAndComposeHints(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	git(t, repo, "init", "-b", "qa")
	os.MkdirAll(filepath.Join(repo, "confess_server"), 0o755)
	os.WriteFile(filepath.Join(repo, "confess_server", "docker-compose.yml"), []byte("services: {}\n"), 0o644)
	os.WriteFile(filepath.Join(repo, "confess_server", "app.py"), []byte("x"), 0o644)
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "one")
	git(t, repo, "branch", "master")
	r := &Runner{WorkDir: t.TempDir()}
	info, err := r.InspectRepo(context.Background(), Job{Repo: repo, Branch: "qa"})
	if err != nil || !info.BranchFound || !info.Listed {
		t.Fatalf("inspect: %+v %v", info, err)
	}
	if strings.Join(info.ComposeFiles, ",") != "confess_server/docker-compose.yml" || strings.Join(info.Branches, ",") != "master,qa" {
		t.Fatalf("inspect: %+v", info)
	}
	if info, _ := r.InspectRepo(context.Background(), Job{Repo: repo, Branch: "nope"}); info == nil || info.BranchFound {
		t.Fatal("missing branch reported as found")
	}
	// a failed deploy names the compose files it did find
	fakeDocker(t)
	res := r.Run(context.Background(), Job{BuildID: "b", Action: "deploy", ProjectID: "p", ComposeProject: "p", SourceKind: "git", Repo: repo, Branch: "qa"}, func(string) {})
	if !strings.Contains(res.Err, "found confess_server/docker-compose.yml: set Compose file") {
		t.Fatalf("no hint: %s", res.Err)
	}
}

func TestCustomCheckoutDir(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	fakeDocker(t)
	repo := t.TempDir()
	git(t, repo, "init", "-b", "main")
	os.WriteFile(filepath.Join(repo, "compose.yaml"), []byte("services: {}\n"), 0o644)
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "one")

	r := &Runner{WorkDir: t.TempDir()}
	dir := filepath.Join(t.TempDir(), "apps", "demo")
	job := Job{BuildID: "b1", Action: "deploy", ProjectID: "p1", ComposeProject: "demo", SourceKind: "git", Repo: repo, Branch: "main", CheckoutDir: dir}
	var lines []string
	logf := func(s string) { lines = append(lines, s) }
	if res := r.Run(context.Background(), job, logf); res.Err != "" {
		t.Fatalf("deploy: %s\n%s", res.Err, strings.Join(lines, "\n"))
	}
	if _, err := os.Stat(filepath.Join(dir, "compose.yaml")); err != nil {
		t.Fatalf("not cloned into the chosen folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(r.WorkDir, "checkouts")); err == nil {
		t.Fatal("default checkout folder used as well")
	}
	// a redeploy updates the checkout it made
	if res := r.Run(context.Background(), job, logf); res.Err != "" {
		t.Fatalf("redeploy: %s", res.Err)
	}
	// another project never takes over that clone
	other := job
	other.ProjectID = "p2"
	if res := r.Run(context.Background(), other, logf); !strings.Contains(res.Err, "did not clone for this project") {
		t.Fatalf("foreign checkout used: %q", res.Err)
	}
	// nor a clone someone made by hand
	own := t.TempDir()
	git(t, own, "init", "-b", "main")
	os.WriteFile(filepath.Join(own, "work.txt"), []byte("mine"), 0o644)
	other.CheckoutDir = own
	if res := r.Run(context.Background(), other, logf); !strings.Contains(res.Err, "did not clone for this project") {
		t.Fatalf("hand-made clone used: %q", res.Err)
	}
	if b, _ := os.ReadFile(filepath.Join(own, "work.txt")); string(b) != "mine" {
		t.Fatal("hand-made clone was touched")
	}
}

func TestRequiredFilesPlaced(t *testing.T) {
	fakeDocker(t)
	stack := t.TempDir()
	os.WriteFile(filepath.Join(stack, "compose.yaml"), []byte("services: {}\n"), 0o644)
	os.WriteFile(filepath.Join(stack, "taken.pem"), []byte("theirs"), 0o644)
	keys := t.TempDir()
	sa, pem := filepath.Join(keys, "sa.json"), filepath.Join(keys, "key.pem")
	os.WriteFile(sa, []byte(`{"k":1}`), 0o640)
	os.WriteFile(pem, []byte("PEM"), 0o600)

	r := &Runner{WorkDir: t.TempDir()}
	job := Job{BuildID: "b1", Action: "deploy", ProjectID: "p1", ComposeProject: "demo", SourceKind: "path", Path: stack,
		Files: []File{{Src: sa, Dest: "secrets/sa.json"}, {Src: pem, Dest: "key.pem"}}}
	var lines []string
	logf := func(s string) { lines = append(lines, s) }
	if res := r.Run(context.Background(), job, logf); res.Err != "" {
		t.Fatalf("deploy: %s\n%s", res.Err, strings.Join(lines, "\n"))
	}
	if b, _ := os.ReadFile(filepath.Join(stack, "secrets", "sa.json")); string(b) != `{"k":1}` {
		t.Fatalf("sa.json not placed: %q", b)
	}
	if fi, err := os.Stat(filepath.Join(stack, "key.pem")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("key.pem mode: %v %v", fi, err)
	}
	// redeploy overwrites its own copies with the server's current content
	os.WriteFile(sa, []byte(`{"k":2}`), 0o640)
	if res := r.Run(context.Background(), job, logf); res.Err != "" {
		t.Fatalf("redeploy: %s", res.Err)
	}
	if b, _ := os.ReadFile(filepath.Join(stack, "secrets", "sa.json")); string(b) != `{"k":2}` {
		t.Fatalf("sa.json not refreshed: %q", b)
	}
	// a file Dockup did not place is never overwritten
	bad := job
	bad.Files = append(bad.Files, File{Src: pem, Dest: "taken.pem"})
	if res := r.Run(context.Background(), bad, logf); !strings.Contains(res.Err, "not placed by Dockup") {
		t.Fatalf("overwrote a foreign file: %q", res.Err)
	}
	if b, _ := os.ReadFile(filepath.Join(stack, "taken.pem")); string(b) != "theirs" {
		t.Fatal("foreign file changed")
	}
	// dropping a file from the settings removes the copy
	job.Files = job.Files[:1]
	if res := r.Run(context.Background(), job, logf); res.Err != "" {
		t.Fatalf("deploy: %s", res.Err)
	}
	if _, err := os.Stat(filepath.Join(stack, "key.pem")); err == nil {
		t.Fatal("dropped file kept")
	}
	// a missing source fails the deploy with its path
	job.Files = []File{{Src: filepath.Join(keys, "nope.json"), Dest: "nope.json"}}
	if res := r.Run(context.Background(), job, logf); !strings.Contains(res.Err, "required file not found") {
		t.Fatalf("missing file: %q", res.Err)
	}
}

func TestPlaintextRepoRefused(t *testing.T) {
	r := &Runner{WorkDir: t.TempDir()}
	for _, repo := range []string{"http://example.com/r.git", "git://example.com/r.git"} {
		res := r.Run(context.Background(), Job{BuildID: "b", Action: "deploy", ProjectID: "p", ComposeProject: "p", SourceKind: "git", Repo: repo, Branch: "main"}, func(string) {})
		if !strings.Contains(res.Err, "plain http") {
			t.Fatalf("%s: %q", repo, res.Err)
		}
	}
}

func TestMaskerHidesEncodedForms(t *testing.T) {
	var got []string
	m := &masker{out: func(s string) { got = append(got, s) }}
	sec := "p@ss w/rd+42"
	m.add(sec)
	b64 := base64.StdEncoding.EncodeToString([]byte(sec))
	m.log("plain=" + sec + " url=" + url.QueryEscape(sec) + " path=" + url.PathEscape(sec) + " b64=" + b64)
	for _, x := range []string{sec, url.QueryEscape(sec), url.PathEscape(sec), b64} {
		if strings.Contains(got[0], x) {
			t.Fatalf("%q leaked in %q", x, got[0])
		}
	}
}
