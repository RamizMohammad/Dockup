package hub

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// A pre-deploy check of a project's settings: what would go wrong, and how
// to fix it, before anything is deployed.
type check struct {
	ID      string   `json:"id"`
	Status  string   `json:"status"` // ok | warn | fail | info
	Title   string   `json:"title"`
	Detail  string   `json:"detail,omitempty"`
	Fix     string   `json:"fix,omitempty"`
	Field   string   `json:"field,omitempty"`   // the setting Choices apply to (composeFile, branch, path)
	Choices []string `json:"choices,omitempty"` // values the UI can apply with one click
}

const hostMountFix = "Mount the host filesystem read-only into the Dockup container: add `- /:/host:ro` to its volumes, then `docker compose up -d`."

var rootCompose = []string{"compose.yaml", "compose.yml", "docker-compose.yml", "docker-compose.yaml"}

// sourceAuth opens the credential a source uses, without marking it used.
func (h *Hub) sourceAuth(src store.Source) (token, sshKey string, err error) {
	if src.Installation != 0 {
		token, err = h.installationToken(src.Installation, src.Repo)
		return
	}
	if src.CredentialID == "" {
		return
	}
	var enc, kind string
	h.db.View(func(s *store.State) {
		for _, c := range s.Credentials {
			if c.ID == src.CredentialID {
				enc, kind = c.Enc, c.Kind
			}
		}
	})
	if enc == "" {
		return "", "", errors.New("the selected credential no longer exists")
	}
	v, err := h.db.Open(enc)
	if err != nil {
		return "", "", errors.New("cannot decrypt the credential (secret key changed?)")
	}
	if kind == "ssh-key" {
		return "", v, nil
	}
	return v, "", nil
}

// POST /api/projects/check : checks unsaved project settings.
func (h *Hub) checkProject(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in projectInput
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, "bad request")
		return
	}
	var cs []check
	add := func(c check) { cs = append(cs, c) }
	done := func() { writeJSON(w, 200, map[string]any{"checks": cs}) }

	if err := validate(&in); err != nil {
		add(check{ID: "settings", Status: "fail", Title: "Settings are incomplete", Detail: err.Error()})
		done()
		return
	}
	var rerr error
	h.db.View(func(s *store.State) { rerr = checkReach(s, u, &in) })
	if rerr != nil {
		fail(w, 403, rerr.Error())
		return
	}
	if in.Source.Installation != 0 {
		if err := h.validateGitHubSource(&in.Source); err != nil {
			add(check{ID: "settings", Status: "fail", Title: "GitHub App source", Detail: err.Error()})
			done()
			return
		}
	}

	// ---- server ----
	var sv store.Server
	h.db.View(func(s *store.State) {
		if x := h.serverByID(s, in.ServerID); x != nil {
			sv = *x
		}
	})
	if sv.ID == "" {
		add(check{ID: "server", Status: "fail", Title: "Target server not found", Fix: "Pick a server under General."})
		done()
		return
	}
	switch {
	case !h.isOnline(&sv):
		add(check{ID: "server", Status: "warn", Title: "Server " + sv.Name + " is offline",
			Detail: "Deploys wait in the queue and fail after 5 minutes offline.",
			Fix:    "Start the agent on that machine: `systemctl start dockup-agent` or `docker start dockup-agent`."})
	case sv.Local:
		if _, _, dv := runner.Info(); dv == "" {
			add(check{ID: "server", Status: "fail", Title: "Docker is not reachable from Dockup",
				Fix: "Run Dockup with access to the Docker daemon: mount `/var/run/docker.sock:/var/run/docker.sock` (Docker) or start the docker service (.deb)."})
		} else {
			add(check{ID: "server", Status: "ok", Title: "Server " + sv.Name + " is ready", Detail: "Docker " + dv})
		}
	default:
		add(check{ID: "server", Status: "ok", Title: "Server " + sv.Name + " is online", Detail: "Docker " + sv.Docker})
	}
	host := runner.GetHostAccess()
	if sv.Local && host.Container && !host.Mounted {
		add(check{ID: "host", Status: "warn", Title: "Dockup only sees folders mounted into its container",
			Detail: "Env files and other files elsewhere on the server cannot be read.", Fix: hostMountFix})
	}

	// ---- source ----
	composeDir := ""
	switch in.Source.Kind {
	case "path":
		composeDir = h.checkPath(&in, &sv, host, add)
	case "git":
		h.checkGit(r.Context(), &in, add)
		checkCheckout(&in, &sv, host, add)
	}

	// ---- env file ----
	if ef := strings.TrimSpace(in.EnvFile); ef != "" {
		switch {
		case !sv.Local:
			add(check{ID: "env", Status: "info", Title: "Env file is read on " + sv.Name + " when the deploy runs"})
		case !filepath.IsAbs(ef) && composeDir == "":
			add(check{ID: "env", Status: "info", Title: "Env file is relative to the compose file", Detail: "It is checked when the deploy runs."})
		default:
			if !filepath.IsAbs(ef) {
				ef = filepath.Join(composeDir, ef)
			}
			if got, err := runner.HostPath(ef); err != nil {
				c := check{ID: "env", Status: "fail", Title: "Env file not found", Detail: ef}
				if host.Container && !host.Mounted {
					c.Fix = hostMountFix
				} else {
					c.Fix = "Check the path on the server, and that the file exists."
				}
				add(c)
			} else if _, err := os.ReadFile(got); err != nil {
				add(check{ID: "env", Status: "fail", Title: "Env file cannot be read", Detail: err.Error(),
					Fix: "Make it readable: `sudo chmod 644 " + in.EnvFile + "` (Dockup only reads it)."})
			} else {
				d := "Passed to compose for ${VARS}"
				if in.Source.Kind == "git" {
					d += " and written as .env beside the compose file during each run, for env_file: .env"
				}
				if got != ef {
					d += ". Read through the host mount."
				}
				add(check{ID: "env", Status: "ok", Title: "Env file is readable", Detail: d})
			}
		}
	}

	// ---- required files ----
	checkFiles(&in, &sv, host, add)

	// ---- health check ----
	if hu := strings.ToLower(in.HealthURL); sv.Local && host.Container && (strings.Contains(hu, "://localhost") || strings.Contains(hu, "://127.0.0.1") || strings.Contains(hu, "://0.0.0.0")) {
		add(check{ID: "health", Status: "info", Title: "Health check uses the server's published port",
			Detail: "Dockup runs in a container, where 127.0.0.1 is Dockup itself, so it checks the stack's container that publishes this port instead (or the port on the server)."})
	}
	done()
}

// checkPath checks a compose folder on the local server and returns it.
func (h *Hub) checkPath(in *projectInput, sv *store.Server, host runner.HostAccess, add func(check)) string {
	p := in.Source.Path
	if !sv.Local {
		add(check{ID: "compose", Status: "info", Title: "Compose files on " + sv.Name + " are checked when the deploy runs"})
		return ""
	}
	fi, err := os.Stat(p)
	if err != nil {
		c := check{ID: "compose", Status: "fail", Title: "Compose path not found", Detail: p}
		if host.Mounted && isDirOrFile(filepath.Join(host.Root, p)) {
			add(check{ID: "compose", Status: "ok", Title: "Compose path is mounted for each deploy",
				Detail: p + ": each deploy runs in a short-lived helper container that mounts this folder at the same path, so nothing needs adding to Dockup's volumes."})
			return ""
		} else if host.Container {
			c.Fix = "Put the stack in a folder mounted into Dockup at the same path, such as /opt/stacks/<name>, or use a git source."
		}
		add(c)
		return ""
	}
	if in.Dockerfile != nil && in.Dockerfile.Enabled {
		if !fi.IsDir() {
			add(check{ID: "compose", Status: "fail", Title: "Point the path at a folder", Detail: p, Fix: "A Dockerfile project deploys from the folder that holds the Dockerfile.", Field: "path", Choices: []string{filepath.Dir(p)}})
			return ""
		}
		checkDockerfile(in, runner.FindDockerfiles(p), p, add)
		return p
	}
	if !fi.IsDir() {
		add(check{ID: "compose", Status: "ok", Title: "Compose file found", Detail: p})
		return filepath.Dir(p)
	}
	for _, n := range rootCompose {
		if _, err := os.Stat(filepath.Join(p, n)); err == nil {
			add(check{ID: "compose", Status: "ok", Title: "Compose file found", Detail: filepath.Join(p, n)})
			return p
		}
	}
	c := check{ID: "compose", Status: "fail", Title: "No compose file in " + p}
	if found := runner.FindComposeFiles(p); len(found) > 0 {
		c.Fix = "Point the path at the compose file to use."
		c.Field = "path"
		for _, f := range found {
			c.Choices = append(c.Choices, filepath.Join(p, f))
		}
	} else if df := runner.FindDockerfiles(p); len(df) > 0 {
		c = dockerfileOffer(df)
	} else {
		c.Fix = "Add a compose.yaml (or docker-compose.yml) to the folder."
	}
	add(c)
	return ""
}

func (h *Hub) checkGit(ctx context.Context, in *projectInput, add func(check)) {
	src := in.Source
	tok, ssh, err := h.sourceAuth(src)
	if err != nil {
		add(check{ID: "repo", Status: "fail", Title: "Repository access", Detail: err.Error()})
		return
	}
	info, err := h.local.InspectRepo(ctx, runner.Job{Repo: src.Repo, Branch: src.Branch, GitToken: tok, SSHKey: ssh})
	if err != nil {
		c := check{ID: "repo", Status: "fail", Title: "Cannot reach the repository", Detail: err.Error()}
		switch {
		case src.Installation != 0:
			c.Fix = "Make sure the GitHub App can access this repository: System Settings → GitHub App → Configure on GitHub."
		case src.CredentialID == "":
			c.Fix = "If the repository is private, use the GitHub App or add a credential (Credentials page) and select it."
		default:
			c.Fix = "Check that the credential still has read access to this repository."
		}
		add(c)
		return
	}
	if !info.BranchFound {
		c := check{ID: "branch", Status: "fail", Title: "Branch " + src.Branch + " does not exist", Fix: "Choose an existing branch.", Field: "branch"}
		c.Choices = rankBranches(info.Branches, 12)
		add(c)
		return
	}
	add(check{ID: "repo", Status: "ok", Title: "Repository reachable", Detail: "Branch " + src.Branch + " at " + info.Commit[:min(8, len(info.Commit))]})
	if !info.Listed {
		add(check{ID: "compose", Status: "info", Title: "Could not list the repository's files", Detail: "The compose file is checked when the deploy runs."})
		return
	}
	if in.Dockerfile != nil && in.Dockerfile.Enabled {
		checkDockerfile(in, info.Dockerfiles, "branch "+src.Branch, add)
		return
	}
	has := func(f string) bool {
		for _, x := range info.ComposeFiles {
			if x == f {
				return true
			}
		}
		return false
	}
	want := strings.TrimPrefix(strings.TrimSpace(src.ComposeFile), "./")
	if want != "" {
		if has(want) {
			add(check{ID: "compose", Status: "ok", Title: "Compose file found", Detail: want})
			return
		}
		c := check{ID: "compose", Status: "fail", Title: "Compose file " + want + " is not in branch " + src.Branch, Field: "composeFile", Choices: firstN(info.ComposeFiles, 12)}
		if len(c.Choices) > 0 {
			c.Fix = "Choose one of the compose files in the repository."
		} else {
			c.Fix = "The branch has no compose file: add one, or check the branch."
		}
		add(c)
		return
	}
	for _, n := range rootCompose {
		if has(n) {
			add(check{ID: "compose", Status: "ok", Title: "Compose file found", Detail: n})
			return
		}
	}
	c := check{ID: "compose", Status: "fail", Title: "No compose file at the repository root", Field: "composeFile", Choices: firstN(info.ComposeFiles, 12)}
	if len(c.Choices) > 0 {
		c.Fix = "The repository keeps it in a folder: choose it as the Compose file."
	} else if len(info.Dockerfiles) > 0 {
		c = dockerfileOffer(info.Dockerfiles)
	} else {
		c.Fix = "Branch " + src.Branch + " has no compose.yaml or docker-compose.yml."
	}
	add(c)
}

// dockerfileOffer is the check for a source with a Dockerfile and no
// compose file: one click turns on Dockerfile mode with the file picked.
func dockerfileOffer(found []string) check {
	return check{ID: "compose", Status: "fail", Title: "No compose file, but there is a Dockerfile",
		Fix:   "Deploy it in Dockerfile mode: Dockup writes a small compose file for it at deploy time, never into your repository. Pick the Dockerfile to turn it on.",
		Field: "dockerfileMode", Choices: firstN(found, 12)}
}

// checkDockerfile checks a Dockerfile-mode project against the Dockerfiles
// found in its source (where names them in the messages).
func checkDockerfile(in *projectInput, found []string, where string, add func(check)) {
	d := in.Dockerfile
	if strings.TrimSpace(d.Compose) != "" {
		add(check{ID: "compose", Status: "info", Title: "Deploys with the compose file edited in the settings", Detail: "Its build paths are checked when the deploy runs."})
		return
	}
	ctx, df := d.Context, d.Dockerfile
	if ctx == "" {
		ctx = "."
	}
	if df == "" {
		df = "Dockerfile"
	}
	want := path.Clean(path.Join(ctx, df))
	for _, f := range found {
		if f == want {
			msg := "Dockup writes the compose file for it at deploy time."
			if d.Port == 0 {
				msg += " No port is published: set the container port if the app serves traffic."
			}
			add(check{ID: "compose", Status: "ok", Title: "Dockerfile found", Detail: want + ". " + msg})
			return
		}
	}
	c := check{ID: "compose", Status: "fail", Title: "Dockerfile " + want + " is not in " + where, Field: "dockerfileMode", Choices: firstN(found, 12)}
	if len(c.Choices) > 0 {
		c.Fix = "Choose one of the Dockerfiles found."
	} else {
		c.Fix = "Add a Dockerfile, or set the build context and Dockerfile under Source & Compose."
	}
	add(c)
}

// rankBranches puts the usual long-lived branches first, then the shortest names.
func rankBranches(all []string, n int) []string {
	common := map[string]int{"main": 0, "master": 1, "develop": 2, "dev": 3, "staging": 4, "qa": 5, "production": 6, "prod": 7, "release": 8}
	out := append([]string{}, all...)
	sort.SliceStable(out, func(i, j int) bool {
		ci, oki := common[out[i]]
		cj, okj := common[out[j]]
		switch {
		case oki && okj:
			return ci < cj
		case oki != okj:
			return oki
		}
		return len(out[i]) < len(out[j])
	})
	return firstN(out, n)
}

func firstN(v []string, n int) []string {
	if len(v) > n {
		return v[:n]
	}
	return v
}

// checkCheckout checks a git source's chosen checkout folder on the local server.
func checkCheckout(in *projectInput, sv *store.Server, host runner.HostAccess, add func(check)) {
	d := in.Source.CheckoutDir
	if d == "" {
		return
	}
	if !sv.Local {
		add(check{ID: "checkout", Status: "info", Title: "The repository is cloned to " + d + " on " + sv.Name,
			Detail: "The folder is created when the first deploy runs. It must be new, empty, or a checkout Dockup made earlier."})
		return
	}
	if host.Container && runner.NeedsHelper(d) {
		add(check{ID: "checkout", Status: "ok", Title: "Checkout folder is mounted for each deploy",
			Detail: d + ": each deploy runs in a short-lived helper container that mounts this folder at the same path, so nothing needs adding to Dockup's volumes."})
		return
	}
	if host.Container {
		if err := runner.CheckoutOnHost(d); err != nil {
			add(check{ID: "checkout", Status: "fail", Title: "The checkout folder is not mounted into Dockup", Detail: err.Error()})
			return
		}
	}
	fi, err := os.Stat(d)
	switch {
	case err != nil:
		add(check{ID: "checkout", Status: "ok", Title: "Checkout folder will be created", Detail: d})
	case !fi.IsDir():
		add(check{ID: "checkout", Status: "fail", Title: "The checkout folder is a file", Detail: d, Fix: "Choose a folder path."})
	case isDirOrFile(filepath.Join(d, ".git", runner.OwnerFile)):
		add(check{ID: "checkout", Status: "ok", Title: "Checkout folder holds a Dockup checkout", Detail: d})
	case isDirOrFile(filepath.Join(d, ".git")):
		add(check{ID: "checkout", Status: "fail", Title: "The checkout folder already holds a git repository", Detail: d,
			Fix: "Dockup resets its checkouts to the branch on every deploy, so it does not use a clone it did not make. Choose an empty or new folder."})
	default:
		if es, _ := os.ReadDir(d); len(es) > 0 {
			add(check{ID: "checkout", Status: "fail", Title: "The checkout folder is not empty", Detail: d, Fix: "Choose an empty or new folder."})
		} else {
			add(check{ID: "checkout", Status: "ok", Title: "Checkout folder is empty and ready", Detail: d})
		}
	}
}

// checkFiles checks that the required files exist and can be read.
func checkFiles(in *projectInput, sv *store.Server, host runner.HostAccess, add func(check)) {
	if len(in.Files) == 0 {
		return
	}
	if !sv.Local {
		add(check{ID: "files", Status: "info", Title: fmt.Sprintf("%d required file(s) are read on %s when the deploy runs", len(in.Files), sv.Name)})
		return
	}
	var bad []string
	for _, f := range in.Files {
		got, err := runner.FindFile(f.Src)
		if err != nil {
			bad = append(bad, f.Src+": not found")
			continue
		}
		if fi, err := os.Stat(got); err != nil || !fi.Mode().IsRegular() {
			bad = append(bad, f.Src+": not a file")
		} else if _, err := os.ReadFile(got); err != nil {
			bad = append(bad, f.Src+": cannot be read")
		}
	}
	if len(bad) == 0 {
		add(check{ID: "files", Status: "ok", Title: fmt.Sprintf("%d required file(s) found", len(in.Files)),
			Detail: "Copied beside the compose file before each deploy."})
		return
	}
	c := check{ID: "files", Status: "fail", Title: "Required files are missing or unreadable", Detail: strings.Join(bad, "; "),
		Fix: "Check the paths on the server and that Dockup can read them (`sudo chmod 644 <file>`, or 640 with Dockup's group)."}
	if host.Container && !host.Mounted {
		c.Fix = hostMountFix
	}
	add(c)
}

func isDirOrFile(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
