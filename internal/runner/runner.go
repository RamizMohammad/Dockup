// Package runner executes a deploy job on the machine it runs on. It is used
// by the hub for the "local" server and by the remote agent, so behaviour is
// identical everywhere.
package runner

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
)

type Job struct {
	BuildID        string            `json:"buildId"`
	Action         string            `json:"action"` // deploy | rollback | restart | stop | down | pull
	ProjectID      string            `json:"projectId"`
	ComposeProject string            `json:"composeProject"`
	SourceKind     string            `json:"sourceKind"` // path | git
	Path           string            `json:"path"`
	CheckoutDir    string            `json:"checkoutDir"` // git: clone here instead of the default
	Repo           string            `json:"repo"`
	Branch         string            `json:"branch"`
	Commit         string            `json:"commit"` // pin to commit (rollback)
	ComposeFile    string            `json:"composeFile"`
	MoreCompose    []string          `json:"moreCompose,omitempty"` // layered after ComposeFile with -f, in order
	ProjectDir     string            `json:"projectDir,omitempty"`  // compose --project-directory, when not the compose file's folder
	Dockerfile     *DockerfileJob    `json:"dockerfile,omitempty"`  // Dockerfile-only source: deploy with this generated compose
	GitToken       string            `json:"gitToken"`
	SSHKey         string            `json:"sshKey"`
	EnvFile        string            `json:"envFile"`
	EnvInline      string            `json:"envInline"`
	Files          []File            `json:"files"`
	Params         map[string]string `json:"params"`
	SecretParams   []string          `json:"secretParams"` // names whose values are masked
	Profiles       []string          `json:"profiles"`
	PreCmd         string            `json:"preCmd"`
	PostCmd        string            `json:"postCmd"`
	HealthURL      string            `json:"healthUrl"`
	HealthSecs     int               `json:"healthSecs"`
	NoCache        bool              `json:"noCache"`
	Pull           bool              `json:"pull"`
	CheckOnly      bool              `json:"checkOnly"`            // SCM poll: just report remote HEAD
	PrevCommit     string            `json:"prevCommit,omitempty"` // commit of the last good deploy, to count what changed
	Scale          *Scale            `json:"scale,omitempty"`      // load balancer + autoscaling (preview), nil = off
	Preview        *Preview          `json:"preview,omitempty"`    // pull request preview stack, nil = the project's own stack
	ConfigKey      string            `json:"configKey,omitempty"`  // deploys: key for the config snapshot's fingerprints, "" = no snapshot

	// Registries are the logins compose pulls and builds with, through a
	// docker config of the run's own. HookEnv goes to the hooks only. Both
	// are masked in the log.
	Registries []RegistryAuth    `json:"registries,omitempty"`
	HookEnv    map[string]string `json:"hookEnv,omitempty"`
	Tag        string            `json:"tag,omitempty"`        // git deploys: deploy this tag instead of the branch head
	RepoConfig *RepoConfig       `json:"repoConfig,omitempty"` // read dockup.yml from the source, nil = do not
}

// File is copied from Src on the server to Dest, relative to the compose
// file's folder, before the stack starts.
type File struct {
	Src  string `json:"src"`
	Dest string `json:"dest"`
}

type Result struct {
	Commit  string    `json:"commit"`
	Err     string    `json:"err"`
	Changes *Changes  `json:"changes,omitempty"`
	Config  *Config   `json:"config,omitempty"`   // deploys: the compose file and env it ran with
	Repo    *RepoFile `json:"repoFile,omitempty"` // the dockup.yml that was read, when the job asked for it
}

// Changes describes the deployed commit and how it relates to the commit of
// the previous good deploy.
type Changes struct {
	Subject string `json:"subject,omitempty"` // of the deployed commit
	Author  string `json:"author,omitempty"`
	Since   string `json:"since,omitempty"` // previous deploy's commit
	// Kind: first (nothing to compare with), same (no new commits), ahead (new
	// commits on top), back (an older commit, e.g. a rollback), diverged
	// (history was rewritten, e.g. a force push), unknown (previous commit gone)
	Kind    string         `json:"kind"`
	Count   int            `json:"count"`          // commits added since the previous deploy
	Back    int            `json:"back,omitempty"` // commits of the previous deploy left out
	Commits []ChangeCommit `json:"commits,omitempty"`
}

type ChangeCommit struct {
	SHA     string `json:"sha"`
	Author  string `json:"author"`
	Subject string `json:"subject"`
}

// maxChangeList caps the commits kept per build (they live in the hub state).
const maxChangeList = 15

type Runner struct {
	WorkDir string // where git checkouts and env files live
}

var safe = regexp.MustCompile(`[^a-z0-9_-]+`)

// OwnerFile, inside .git, records which project a checkout was cloned for.
const OwnerFile = "dockup-project"

// CheckoutDir is where a git job's repository is cloned: the project's chosen
// folder, or <WorkDir>/checkouts/<project>.
func (r *Runner) CheckoutDir(j Job) string {
	if j.Preview != nil {
		return r.PreviewDir(j)
	}
	if j.CheckoutDir != "" {
		return filepath.Clean(j.CheckoutDir)
	}
	return filepath.Join(r.WorkDir, "checkouts", ComposeName(j.ProjectID))
}

func ownedBy(dir, projectID string) bool {
	b, err := os.ReadFile(filepath.Join(dir, ".git", OwnerFile))
	return err == nil && strings.TrimSpace(string(b)) == projectID
}

func ComposeName(n string) string {
	s := safe.ReplaceAllString(strings.ToLower(n), "-")
	s = strings.Trim(s, "-_")
	if s == "" {
		s = "project"
	}
	return s
}

type masker struct {
	secrets []string
	out     func(string)
	stage   string
	config  *Config   // the run's config snapshot, once taken
	repo    *RepoFile // the dockup.yml that was read, once read
}

func (m *masker) add(v string) {
	if len(v) < 4 {
		return
	}
	// also hide the forms a secret commonly takes in output: URL-encoded (in
	// a printed connection string) and base64 (in a printed auth header)
	for _, x := range []string{v, url.QueryEscape(v), url.PathEscape(v),
		base64.StdEncoding.EncodeToString([]byte(v)), base64.RawStdEncoding.EncodeToString([]byte(v)), base64.URLEncoding.EncodeToString([]byte(v))} {
		if !slices.Contains(m.secrets, x) {
			m.secrets = append(m.secrets, x)
		}
	}
	// longest first, so a secret is never half-replaced by a shorter one inside it
	slices.SortFunc(m.secrets, func(a, b string) int { return len(b) - len(a) })
}

func (m *masker) log(s string) {
	for _, x := range m.secrets {
		s = strings.ReplaceAll(s, x, "****")
	}
	m.out(s)
}

// StagePrefix marks pipeline stage transitions in the console stream. The hub
// turns these lines into structured stage records (and keeps them in the log
// so the console can fold output per stage).
const StagePrefix = "##[stage] "

// begin closes the running stage (as success) and opens a new one.
func (m *masker) begin(name string) {
	m.end("success")
	m.stage = name
	m.out(StagePrefix + name + " running")
}

// end closes the running stage with the given status.
func (m *masker) end(status string) {
	if m.stage != "" {
		m.out(StagePrefix + m.stage + " " + status)
		m.stage = ""
	}
}

var secretKey = regexp.MustCompile(`(?i)(secret|token|passw|pwd|key|auth|credential|private|cert|dsn|api)`)

// envSecrets returns the values of KEY=VAL lines that should be masked: any
// value whose key looks sensitive, plus any long value (12+ chars). Short
// non-sensitive values such as "production" or "8080" stay readable.
func envSecrets(env string) []string {
	var out []string
	for _, l := range strings.Split(env, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		i := strings.Index(l, "=")
		if i <= 0 {
			continue
		}
		k := strings.TrimPrefix(strings.TrimSpace(l[:i]), "export ")
		v := strings.Trim(strings.TrimSpace(l[i+1:]), `"'`)
		if secretKey.MatchString(k) || len(v) >= 12 {
			out = append(out, v)
		}
	}
	return out
}

// buildEnv is the environment for every command a build runs. Dockup's own
// configuration (secret key, OAuth secrets, agent token, admin password) is
// removed so compose files, hooks and git never see it.
func buildEnv(params map[string]string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if envx.Internal(kv) {
			continue
		}
		env = append(env, kv)
	}
	for k, v := range params {
		if envx.Reserved(k) { // also enforced when the project is saved; hubs and agents may differ in version
			continue
		}
		env = append(env, k+"="+v)
	}
	return env
}

// Run executes the job, streaming console lines to logf.
func (r *Runner) Run(ctx context.Context, j Job, logf func(string)) (res Result) {
	if j.Preview != nil {
		// a preview lives in Dockup's own folder and leaves the project's
		// load balancer, hooks and health check alone
		j.CheckoutDir, j.Scale, j.PreCmd, j.PostCmd, j.HealthURL = "", nil, "", "", ""
		if err := j.Preview.check(j.Action == "deploy"); err != nil {
			return Result{Err: err.Error()}
		}
		if j.Action != "deploy" && j.Action != "down" {
			return Result{Err: "a preview can only be deployed or removed"}
		}
	} else {
		defer r.holdScaler(j)()
	}
	if dir := jobFolder(j); NeedsHelper(dir) {
		return r.runInHelper(ctx, j, dir, logf)
	}
	m := &masker{out: logf}
	m.add(j.GitToken)
	for _, v := range envSecrets(j.EnvInline) {
		m.add(v)
	}
	for _, n := range j.SecretParams {
		m.add(j.Params[n])
	}
	maskLogins(j, m)
	defer func() {
		if p := recover(); p != nil {
			res.Err = fmt.Sprint("internal error: ", p)
		}
		switch {
		case res.Err != "" && ctx.Err() != nil:
			m.end("cancelled")
		case res.Err != "":
			m.end("failed")
		default:
			m.end("success")
		}
	}()
	commit, err := r.run(ctx, j, m, &res.Changes)
	res.Commit, res.Config, res.Repo = commit, m.config, m.repo
	if err != nil {
		res.Err = err.Error()
	}
	return
}

func (r *Runner) run(ctx context.Context, j Job, m *masker, changes **Changes) (string, error) {
	started := time.Now()
	dir, composeFile, commit := j.Path, j.ComposeFile, ""
	env := buildEnv(j.Params)
	if dc, cleanup, err := dockerConfig(j, env, m); err != nil {
		return "", err
	} else if dc != "" {
		defer cleanup()
		env = append(env, "DOCKER_CONFIG="+dc)
	}
	if j.Preview != nil && j.Action == "down" {
		if err := r.previewDown(ctx, j, env, m); err != nil {
			return "", err
		}
		m.end("success")
		return "", nil
	}

	// ---- git checkout ----
	if j.SourceKind == "git" {
		if envx.PlaintextURL(j.Repo) && !envx.AllowInsecure() {
			return "", errors.New("refusing to fetch code over plain http:// or git://: change the repository URL to https:// or ssh (or set DOCKUP_ALLOW_INSECURE=1 on a closed network)")
		}
		gitEnv, cleanup, err := r.gitEnv(j, m)
		if err != nil {
			return "", err
		}
		defer cleanup()
		dir = r.CheckoutDir(j)
		uid, gid, owned := checkoutOwner()
		if owned && j.CheckoutDir != "" {
			// the checkout belongs to the folder's owner on the server, and git
			// refuses a repository owned by another user unless told it is safe
			env = append(env, "GIT_CONFIG_PARAMETERS='safe.directory=*'")
		}
		if j.CheckOnly {
			m.begin("poll")
			out, err := r.capture(ctx, "", append(env, gitEnv...), "git", "ls-remote", j.Repo, "refs/heads/"+j.Branch)
			if err != nil {
				return "", err
			}
			f := strings.Fields(out)
			if len(f) > 0 {
				return f[0], nil
			}
			return "", errors.New("branch not found on remote")
		}
		m.begin("checkout")
		if j.CheckoutDir != "" {
			// in a container, a folder that is not mounted is the container's own,
			// not the server's: fail now rather than clone where nobody can see it
			if err := CheckoutOnHost(dir); err != nil {
				return "", err
			}
		}
		if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
			return "", err
		}
		if j.CheckoutDir != "" {
			m.log("==> checkout folder " + dir)
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			m.log("==> cloning " + j.Repo + " (" + j.Branch + ")")
			if err := r.stream(ctx, "", append(env, gitEnv...), m, "git", "clone", "--branch", j.Branch, j.Repo, dir); err != nil {
				return "", fmt.Errorf("git clone: %w", err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".git", OwnerFile), []byte(j.ProjectID+"\n"), 0o640); err != nil {
				return "", err
			}
		} else {
			// A chosen folder may hold someone's own clone: never reset it or
			// re-point its origin unless Dockup cloned it for this project.
			if j.CheckoutDir != "" && !ownedBy(dir, j.ProjectID) {
				return "", fmt.Errorf("checkout folder %s already holds a git repository that Dockup did not clone for this project: choose an empty or new folder", dir)
			}
			m.log("==> updating checkout")
			// follow repo URL changes made in the project settings
			if cur, _ := r.capture(ctx, dir, env, "git", "remote", "get-url", "origin"); strings.TrimSpace(cur) != j.Repo {
				m.log("==> repository URL changed, re-pointing origin")
				if err := r.stream(ctx, dir, env, m, "git", "remote", "set-url", "origin", j.Repo); err != nil {
					return "", fmt.Errorf("git remote set-url: %w", err)
				}
			}
			if err := r.stream(ctx, dir, append(env, gitEnv...), m, "git", "fetch", "--prune", "origin"); err != nil {
				return "", fmt.Errorf("git fetch: %w", err)
			}
		}
		target := "origin/" + j.Branch
		if j.Tag != "" && j.Preview == nil {
			if !ValidTag(j.Tag) {
				return "", fmt.Errorf("invalid tag name %q", j.Tag)
			}
			m.log("==> fetching tag " + j.Tag)
			if err := r.stream(ctx, dir, append(env, gitEnv...), m, "git", "fetch", "--force", "origin", "+refs/tags/"+j.Tag+":refs/tags/"+j.Tag); err != nil {
				return "", fmt.Errorf("git fetch tag %s: %w", j.Tag, err)
			}
			target = "refs/tags/" + j.Tag + "^{commit}"
		}
		if j.Preview != nil {
			if target, err = r.previewFetch(ctx, dir, append(env, gitEnv...), j, m); err != nil {
				return "", err
			}
		}
		if j.Commit != "" {
			// ^{commit} makes git read it as a commit, never as a branch or tag name
			target = j.Commit + "^{commit}"
		}
		if err := r.stream(ctx, dir, env, m, "git", "reset", "--hard", target); err != nil {
			return "", fmt.Errorf("git reset: %w", err)
		}
		if owned && j.CheckoutDir != "" {
			r.chownCheckout(ctx, dir, env, uid, gid)
		}
		if out, err := r.capture(ctx, dir, env, "git", "rev-parse", "HEAD"); err == nil {
			commit = strings.TrimSpace(out)
			ch := r.changes(ctx, dir, env, j.PrevCommit, commit)
			at := "==> at " + short(commit)
			if ch.Subject != "" {
				at += "  " + ch.Author + ": " + ch.Subject
			}
			m.log(at)
			if j.Action == "deploy" {
				if s := ch.describe(); s != "" {
					m.log("==> " + s)
				}
				*changes = ch
			}
		}
	} else if j.CheckOnly {
		return "", nil
	}

	// ---- locate compose file ----
	m.begin("prepare")
	if j.SourceKind == "path" {
		if _, err := os.Stat(dir); err != nil {
			if root := envx.Get("HOST_ROOT"); root != "" {
				if _, herr := os.Stat(filepath.Join(root, dir)); herr == nil {
					// compose turns relative bind mounts into absolute paths for the
					// host daemon, so a stack must be at the same path inside and out
					return commit, fmt.Errorf("%s exists on the host but is not mounted into the Dockup container: add - %s:%s to its volumes (same path on both sides)", dir, dir, dir)
				}
			}
		}
		if fi, err := os.Stat(dir); err == nil && !fi.IsDir() {
			composeFile, dir = filepath.Base(dir), filepath.Dir(dir)
		}
	}
	if j.RepoConfig != nil && j.Preview == nil && (j.Action == "deploy" || j.Action == "restart") {
		rf, err := readRepoFile(&j, dir, &composeFile, m)
		m.repo = rf
		if err != nil {
			return commit, err
		}
	}
	full, cdir, projDir := "", "", j.ProjectDir
	if j.Dockerfile != nil {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			return commit, fmt.Errorf("folder not found: %s (a Dockerfile project deploys from the folder that holds the Dockerfile)", dir)
		}
		p, err := r.writeDockerfileCompose(j, dir)
		if err != nil {
			return commit, err
		}
		m.log("==> no compose file: deploying " + filepath.ToSlash(filepath.Join(j.Dockerfile.Context, j.Dockerfile.Dockerfile)) + " with the compose file Dockup writes for it")
		// relative paths in it (the build context) are relative to the source folder
		full, cdir, projDir = p, dir, dir
	} else {
		var err error
		if full, err = findCompose(j, dir, composeFile); err != nil {
			return commit, err
		}
		cdir = filepath.Dir(full)
	}

	// ---- env files ----
	args := []string{"-p", j.ComposeProject, "-f", full}
	if j.Dockerfile == nil {
		for _, f := range j.MoreCompose {
			if !filepath.IsAbs(f) {
				f = filepath.Join(dir, f)
			}
			if _, err := os.Stat(f); err != nil {
				return commit, fmt.Errorf("compose file not found: %s", f)
			}
			args = append(args, "-f", f)
		}
	}
	if projDir != "" {
		args = append(args, "--project-directory", projDir)
	}
	return r.deploy(ctx, j, dir, cdir, full, commit, args, env, m, started)
}

// findCompose finds the compose file of a job whose source has one.
func findCompose(j Job, dir, composeFile string) (string, error) {
	if composeFile == "" {
		for _, c := range []string{"compose.yaml", "compose.yml", "docker-compose.yml", "docker-compose.yaml"} {
			if _, err := os.Stat(filepath.Join(dir, c)); err == nil {
				composeFile = c
				break
			}
		}
	}
	if composeFile == "" {
		where := "the repository root"
		if j.SourceKind == "path" {
			where = dir
		}
		if found := FindComposeFiles(dir); len(found) > 0 {
			if len(found) > 5 {
				found = found[:5]
			}
			return "", fmt.Errorf("no compose file found in %s; found %s: set Compose file to one of these", where, strings.Join(found, ", "))
		}
		if df := FindDockerfiles(dir); len(df) > 0 {
			return "", fmt.Errorf("no compose file found in %s, but it has a Dockerfile (%s): switch the project to Dockerfile mode under Source & Compose, and Dockup writes the compose file for you", where, df[0])
		}
		return "", fmt.Errorf("no compose file found in %s (looked for compose.yaml, docker-compose.yml and variants)", where)
	}
	full := composeFile
	if !filepath.IsAbs(full) {
		full = filepath.Join(dir, composeFile)
	}
	if _, err := os.Stat(full); err != nil {
		return "", fmt.Errorf("compose file not found: %s", full)
	}
	return full, nil
}

// deploy runs the job's compose commands, hooks and checks.
func (r *Runner) deploy(ctx context.Context, j Job, dir, cdir, full, commit string, args, env []string, m *masker, started time.Time) (string, error) {
	envPath := ""
	if j.EnvFile != "" {
		ef := j.EnvFile
		if !filepath.IsAbs(ef) {
			ef = filepath.Join(cdir, ef)
		}
		found, err := HostPath(ef)
		if err != nil {
			return commit, err
		}
		envPath = found
		args = append(args, "--env-file", envPath)
		m.log("==> env file applied")
	}
	if strings.TrimSpace(j.EnvInline) != "" {
		ed := filepath.Join(r.WorkDir, "env")
		os.MkdirAll(ed, 0o700)
		ep := filepath.Join(ed, j.key()+".env")
		if err := os.WriteFile(ep, []byte(j.EnvInline+"\n"), 0o600); err != nil {
			return commit, err
		}
		// the decrypted copy only lives for the duration of the build
		defer os.Remove(ep)
		args = append(args, "--env-file", ep)
		m.log("==> inline env applied")
	}
	// --env-file above only feeds ${VAR} interpolation. Compose files very
	// often also load `env_file: .env` into their containers, a file a git
	// checkout never has, so give the project's env that name for this run.
	if j.Dockerfile != nil {
		// the generated compose hands the variables to the container through
		// an env file in the work folder: a .env beside the Dockerfile could
		// be copied into the image by COPY . .
		ap, err := r.writeAppEnv(j, envPath)
		if err != nil {
			return commit, err
		}
		defer os.Remove(ap)
		env = append(env, DockerfileEnvVar+"="+ap)
	} else if j.SourceKind == "git" && (j.EnvFile != "" || strings.TrimSpace(j.EnvInline) != "") {
		wrote, err := r.writeDotEnv(ctx, dir, cdir, envPath, j.EnvInline, env, m)
		if err != nil {
			return commit, err
		}
		if wrote { // only ever remove the file Dockup wrote, never the repository's own
			defer os.Remove(filepath.Join(cdir, ".env"))
		}
	}
	if err := r.placeFiles(j, cdir, m); err != nil {
		return commit, err
	}
	for _, p := range j.Profiles {
		if p = strings.TrimSpace(p); p != "" {
			args = append(args, "--profile", p)
		}
	}

	m.config = snapshot(j, dir, full, envPath)

	if j.Preview != nil && (j.Action == "deploy" || j.Action == "rollback") {
		ov, err := r.previewOverride(ctx, cdir, env, args, j, m)
		if err != nil {
			return commit, err
		}
		defer os.Remove(ov)
		args = append(args[:4:4], append([]string{"-f", ov}, args[4:]...)...)
	}

	bin, pre := dockerCmd()
	run := func(extra ...string) error {
		a := append(append([]string{}, pre...), args...)
		a = append(a, extra...)
		m.log("$ " + filepath.Base(bin) + " " + strings.Join(a, " "))
		if err := r.stream(ctx, cdir, env, m, bin, a...); err != nil {
			if ctx.Err() != nil {
				return err
			}
			return fmt.Errorf("compose %s: %w", extra[0], err)
		}
		return nil
	}

	if j.PreCmd != "" && (j.Action == "deploy" || j.Action == "rollback") {
		m.begin("pre-deploy")
		m.log("==> pre-deploy command")
		if err := r.stream(ctx, cdir, hookEnv(env, j), m, "sh", "-c", j.PreCmd); err != nil {
			return commit, fmt.Errorf("pre command: %w", err)
		}
	}

	switch j.Action {
	case "deploy", "rollback":
		if j.Pull {
			m.begin("pull")
			if err := run("pull", "--ignore-buildable"); err != nil {
				m.log("(pull failed, continuing)")
			}
		}
		if j.NoCache {
			m.begin("build")
			if err := run("build", "--no-cache"); err != nil {
				return commit, err
			}
		}
		if j.Scale != nil {
			if err := r.scaleCheck(ctx, cdir, env, args, j.Scale, m); err != nil {
				return commit, err
			}
		}
		m.begin("up")
		if err := run(append([]string{"up", "-d", "--build", "--remove-orphans"}, scaleArgs(j)...)...); err != nil {
			return commit, err
		}
		_ = run("ps")
	case "restart":
		m.begin("restart")
		if err := run("restart"); err != nil {
			return commit, err
		}
	case "stop":
		m.begin("stop")
		r.scaleOff(ctx, j, m)
		if err := run("stop"); err != nil {
			return commit, err
		}
	case "down":
		m.begin("down")
		r.scaleOff(ctx, j, m) // the load balancer holds the stack network
		if err := run("down"); err != nil {
			return commit, err
		}
	case "pull":
		m.begin("pull")
		if err := run("pull"); err != nil {
			return commit, err
		}
	default:
		return commit, fmt.Errorf("unknown action %q", j.Action)
	}

	// The load balancer goes up before the health check, because the check
	// URL is often the port it publishes: on a first deploy it did not exist
	// yet, so the check could only fail.
	scaled := (j.Action == "deploy" || j.Action == "rollback") && j.Preview == nil && j.Scale != nil
	var lbFirst bool
	if scaled {
		_, had := r.readScale(j.ProjectID)
		if err := r.scaleBalancer(ctx, j, m); err != nil {
			return commit, err
		}
		lbFirst = !had
	}
	if j.HealthURL != "" && (j.Action == "deploy" || j.Action == "rollback" || j.Action == "restart") {
		m.begin("health")
		if err := r.health(ctx, j, env, m); err != nil {
			if lbFirst {
				r.dropLB(ctx, j, m) // nothing else would remove it
			}
			return commit, err
		}
	}
	if (j.Action == "deploy" || j.Action == "rollback") && j.Preview == nil {
		if err := r.scaleAfter(ctx, j, m); err != nil {
			return commit, err
		}
	}
	if j.PostCmd != "" && (j.Action == "deploy" || j.Action == "rollback") {
		m.begin("post-deploy")
		m.log("==> post-deploy command")
		if err := r.stream(ctx, cdir, hookEnv(env, j), m, "sh", "-c", j.PostCmd); err != nil {
			return commit, fmt.Errorf("post command: %w", err)
		}
	}
	m.end("success")
	m.log(fmt.Sprintf("==> finished in %s", time.Since(started).Round(time.Millisecond)))
	return commit, nil
}

// writeDotEnv writes the server env file followed by the inline variables (so
// inline values win, as with the --env-file order) to <compose dir>/.env. A
// .env committed to the repository is left untouched.
func (r *Runner) writeDotEnv(ctx context.Context, repoDir, cdir, envPath, inline string, env []string, m *masker) (bool, error) {
	p := filepath.Join(cdir, ".env")
	if rel, err := filepath.Rel(repoDir, p); err == nil {
		if out, _ := r.capture(ctx, repoDir, env, "git", "ls-files", "--", rel); strings.TrimSpace(out) != "" {
			m.log("==> the repository has its own .env beside the compose file: using it as is")
			return false, nil
		}
	}
	var b strings.Builder
	if envPath != "" {
		raw, err := os.ReadFile(envPath)
		if err != nil {
			return false, fmt.Errorf("read env file: %w", err)
		}
		b.Write(raw)
		b.WriteString("\n")
	}
	if strings.TrimSpace(inline) != "" {
		b.WriteString(inline + "\n")
	}
	os.Remove(p) // never write through a leftover symlink
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false, fmt.Errorf("write .env: %w", err)
	}
	_, werr := f.WriteString(b.String())
	if cerr := f.Close(); werr != nil || cerr != nil {
		os.Remove(p)
		return false, fmt.Errorf("write .env: %v %v", werr, cerr)
	}
	m.log("==> project env written to .env beside the compose file (removed after this run)")
	return true, nil
}

// HostPath finds a file Dockup only needs to read (such as a server env file).
// In the Docker image the host's filesystem is mounted read-only at
// DOCKUP_HOST_ROOT (default /host), so a host path that is not mounted into
// the container at the same path is read through it instead.
func HostPath(p string) (string, error) { return hostFile(p, "env file") }

// hostFile finds a server file, through the host mount when Dockup runs in
// a container; what names it in errors.
func hostFile(p, what string) (string, error) {
	if _, err := os.Stat(p); err == nil {
		return p, nil
	}
	if root := envx.Get("HOST_ROOT"); root != "" && filepath.IsAbs(p) && isDir(root) {
		alt := filepath.Join(root, p)
		if _, err := os.Stat(alt); err == nil {
			return alt, nil
		}
		return "", fmt.Errorf("%s not found: %s (looked on the host too, through %s)", what, p, root)
	}
	if inContainer() {
		return "", fmt.Errorf("%s not found: %s (Dockup runs in a container: mount the host filesystem with - /:/host:ro, see docker-compose.yml)", what, p)
	}
	return "", fmt.Errorf("%s not found: %s", what, p)
}

// FindFile finds a required file on the server, as HostPath does env files.
func FindFile(p string) (string, error) { return hostFile(p, "required file") }

// placeFiles copies the project's required files beside the compose file.
// The files stay after the run, because containers bind-mount them. A list
// of what was placed is kept so that a file dropped from the settings is
// removed, and so that a file Dockup did not place is never overwritten.
func (r *Runner) placeFiles(j Job, cdir string, m *masker) error {
	list := filepath.Join(r.WorkDir, "files", j.key()+".list")
	prev := map[string]bool{}
	if b, err := os.ReadFile(list); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				prev[l] = true
			}
		}
	}
	if len(j.Files) == 0 && len(prev) == 0 {
		return nil
	}
	placed := map[string]bool{}
	for _, f := range j.Files {
		dst := filepath.Join(cdir, f.Dest)
		if rel, err := filepath.Rel(cdir, dst); err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(f.Dest) {
			return fmt.Errorf("required file %s: the destination must be a path inside the compose folder", f.Dest)
		}
		if _, err := os.Lstat(dst); err == nil && !prev[dst] {
			return fmt.Errorf("required file %s: %s already exists and was not placed by Dockup; choose another destination", f.Dest, dst)
		}
		src, err := FindFile(f.Src)
		if err != nil {
			return err
		}
		fi, err := os.Stat(src)
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("required file %s is not a regular file", f.Src)
		}
		b, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("read required file %s: %w", f.Src, err)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		tmp := dst + ".dockup-tmp"
		if err := os.WriteFile(tmp, b, fi.Mode().Perm()); err != nil {
			return err
		}
		os.Chmod(tmp, fi.Mode().Perm()) // WriteFile's mode is masked by umask
		if err := os.Rename(tmp, dst); err != nil {
			os.Remove(tmp)
			return err
		}
		placed[dst] = true
		m.log("==> placed " + f.Dest)
	}
	for p := range prev {
		if !placed[p] {
			if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() {
				os.Remove(p)
				m.log("==> removed " + p + " (no longer a required file)")
			}
		}
	}
	var out []string
	for p := range placed {
		out = append(out, p)
	}
	sort.Strings(out)
	if err := os.MkdirAll(filepath.Dir(list), 0o700); err != nil {
		return err
	}
	return os.WriteFile(list, []byte(strings.Join(out, "\n")+"\n"), 0o600)
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func inContainer() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

var reSHA = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// gitLog reads commits as sha, author, subject, newest first.
func (r *Runner) gitLog(ctx context.Context, dir string, env []string, max int, args ...string) []ChangeCommit {
	out, err := r.capture(ctx, dir, env, "git", append([]string{"log", "-n", strconv.Itoa(max), "--format=%H%x1f%an%x1f%s"}, args...)...)
	if err != nil {
		return nil
	}
	var list []ChangeCommit
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.SplitN(l, "\x1f", 3)
		if len(f) == 3 {
			list = append(list, ChangeCommit{SHA: f[0], Author: clip(f[1], 60), Subject: clip(f[2], 120)})
		}
	}
	return list
}

func (r *Runner) revCount(ctx context.Context, dir string, env []string, rng string) int {
	out, err := r.capture(ctx, dir, env, "git", "rev-list", "--count", rng)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(out))
	return n
}

// changes compares the checked-out commit with the previous deploy's. It never
// fails the build: anything it cannot work out is reported as unknown.
func (r *Runner) changes(ctx context.Context, dir string, env []string, prev, cur string) *Changes {
	ch := &Changes{Kind: "unknown"}
	if head := r.gitLog(ctx, dir, env, 1, cur); len(head) == 1 {
		ch.Author, ch.Subject = head[0].Author, head[0].Subject
	}
	prev = strings.ToLower(strings.TrimSpace(prev))
	switch {
	case prev == "":
		ch.Kind = "first"
		return ch
	case !reSHA.MatchString(prev):
		return ch
	}
	ch.Since = prev
	if strings.HasPrefix(cur, prev) || strings.HasPrefix(prev, cur) {
		ch.Kind = "same"
		return ch
	}
	if _, err := r.capture(ctx, dir, env, "git", "cat-file", "-e", prev+"^{commit}"); err != nil {
		return ch // e.g. a force push dropped it and a fresh clone never had it
	}
	ancestor := func(a, b string) bool {
		c := exec.CommandContext(ctx, "git", "merge-base", "--is-ancestor", a, b)
		c.Dir, c.Env = dir, env
		return c.Run() == nil
	}
	switch {
	case ancestor(prev, cur):
		ch.Kind = "ahead"
		ch.Count = r.revCount(ctx, dir, env, prev+".."+cur)
		ch.Commits = r.gitLog(ctx, dir, env, maxChangeList, prev+".."+cur)
	case ancestor(cur, prev):
		ch.Kind = "back"
		ch.Back = r.revCount(ctx, dir, env, cur+".."+prev)
		ch.Commits = r.gitLog(ctx, dir, env, maxChangeList, cur+".."+prev)
	default:
		ch.Kind = "diverged"
		ch.Count = r.revCount(ctx, dir, env, prev+".."+cur)
		ch.Back = r.revCount(ctx, dir, env, cur+".."+prev)
		ch.Commits = r.gitLog(ctx, dir, env, maxChangeList, prev+".."+cur)
	}
	return ch
}

func plural(n int, w string) string {
	if n == 1 {
		return "1 " + w
	}
	return strconv.Itoa(n) + " " + w + "s"
}

// describe is the console line for the change set.
func (c *Changes) describe() string {
	switch c.Kind {
	case "first":
		return "first deploy: nothing to compare with"
	case "same":
		return "no new commits since the last deploy"
	case "ahead":
		return plural(c.Count, "new commit") + " since the last deploy (" + short(c.Since) + ")"
	case "back":
		return "going back " + plural(c.Back, "commit") + " from the last deploy (" + short(c.Since) + ")"
	case "diverged":
		return "history was rewritten since the last deploy (" + short(c.Since) + "): " + plural(c.Count, "new commit") + ", " + strconv.Itoa(c.Back) + " dropped"
	case "unknown":
		if c.Since != "" {
			return "the last deploy's commit " + short(c.Since) + " is no longer in the repository: commit count unknown"
		}
	}
	return ""
}

func short(c string) string {
	if len(c) > 8 {
		return c[:8]
	}
	return c
}

// dockerCmd returns the docker compose invocation (plugin preferred).
func dockerCmd() (string, []string) {
	if exec.Command("docker", "compose", "version").Run() == nil {
		return "docker", []string{"compose"}
	}
	if p, err := exec.LookPath("docker-compose"); err == nil {
		return p, nil
	}
	return "docker", []string{"compose"}
}

func (r *Runner) gitEnv(j Job, m *masker) ([]string, func(), error) {
	env := []string{"GIT_TERMINAL_PROMPT=0"}
	cleanup := func() {}
	if j.GitToken != "" {
		// the token only goes to the repository's own HTTPS origin: never in
		// clear text, and never to submodules or redirects on other hosts
		u, err := url.Parse(j.Repo)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, cleanup, errors.New("a git token can only be used with an https:// repository URL")
		}
		b := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + j.GitToken))
		key := "http.https://" + u.Host + "/.extraHeader"
		env = append(env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0="+key,
			"GIT_CONFIG_VALUE_0=Authorization: Basic "+b)
		m.add(b)
	}
	if j.SSHKey != "" {
		dir, err := os.MkdirTemp("", "dockup-ssh")
		if err == nil {
			kp := filepath.Join(dir, "id")
			key := j.SSHKey
			if !strings.HasSuffix(key, "\n") {
				key += "\n"
			}
			os.WriteFile(kp, []byte(key), 0o600)
			env = append(env, "GIT_SSH_COMMAND=ssh -i "+kp+" -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new")
			cleanup = func() { os.RemoveAll(dir) }
		}
	}
	return env, cleanup, nil
}

func (r *Runner) capture(ctx context.Context, dir string, env []string, name string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, name, args...)
	c.Dir, c.Env = dir, env
	out, err := c.Output()
	return string(out), err
}

// stream runs a command in its own process group, forwards combined output
// line by line, and kills the whole group when ctx is cancelled.
func (r *Runner) stream(ctx context.Context, dir string, env []string, m *masker, name string, args ...string) error {
	c := exec.CommandContext(ctx, name, args...)
	c.Dir, c.Env = dir, env
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
	c.WaitDelay = 3 * time.Second
	pr, pw := io.Pipe()
	c.Stdout, c.Stderr = pw, pw
	if err := c.Start(); err != nil {
		return err
	}
	done := make(chan struct{})
	var last string
	go func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := strings.TrimRight(sc.Text(), "\r")
			if strings.TrimSpace(line) != "" {
				last = line
			}
			m.log(line)
		}
		close(done)
	}()
	err := c.Wait()
	pw.Close()
	<-done
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil && last != "" {
		// the last output line usually says why (shown as the build's failure reason)
		for _, x := range m.secrets {
			last = strings.ReplaceAll(last, x, "****")
		}
		if len(last) > 300 {
			last = last[:300] + "…"
		}
		return fmt.Errorf("%s (%w)", strings.TrimSpace(last), err)
	}
	return err
}

// Info describes the host for the dashboard.
func Info() (host, osName, dockerVer string) {
	host, _ = os.Hostname()
	osName = runtimeOS()
	if out, err := exec.Command("docker", "version", "--format", "{{.Server.Version}}").Output(); err == nil {
		dockerVer = strings.TrimSpace(string(out))
	}
	return
}

// HostName is the name of the server Docker runs on. In a container
// os.Hostname is the container's ID, which changes on every recreate.
func HostName() string {
	if out, err := exec.Command("docker", "info", "--format", "{{.Name}}").Output(); err == nil {
		if n := strings.TrimSpace(string(out)); n != "" {
			return n
		}
	}
	if inContainer() {
		return "" // the container's own name changes on every recreate: better none
	}
	h, _ := os.Hostname()
	return h
}

// ComposeVersion returns the docker compose (plugin or standalone) version, or "".
func ComposeVersion() string {
	bin, pre := dockerCmd()
	out, err := exec.Command(bin, append(pre, "version", "--short")...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "v")
}

func runtimeOS() string {
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "PRETTY_NAME=") {
				return strings.Trim(strings.TrimPrefix(l, "PRETTY_NAME="), `"`)
			}
		}
	}
	return "linux"
}
