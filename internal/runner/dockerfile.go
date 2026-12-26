package runner

// Dockerfile-only sources: a repository or folder with a Dockerfile and no
// compose file. Dockup writes a small compose file for it at deploy time, in
// its own work folder, so nothing is ever added to the user's repository.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DockerfileSpec describes the compose file Dockup writes for a Dockerfile.
type DockerfileSpec struct {
	Context    string // build context, relative to the source folder; default .
	Dockerfile string // relative to the build context; default Dockerfile
	Service    string // compose service name; default app
	Port       int    // port the app listens on in its container; 0 publishes nothing
	Publish    int    // host port; 0 = same as Port
	Restart    string // no | always | on-failure | unless-stopped (default)
	Env        bool   // the project has env variables to hand to the container
}

// DockerfileJob is what a deploy needs to run a Dockerfile-only source.
type DockerfileJob struct {
	Compose    string `json:"compose"`    // the compose file to deploy with
	Context    string `json:"context"`    // relative to the source folder
	Dockerfile string `json:"dockerfile"` // relative to Context; checked before the deploy for a clear error
}

// DockerfileEnvVar names the env file with the project's variables, for the
// generated compose's env_file. It always points at a file, empty or not.
const DockerfileEnvVar = "DOCKUP_ENV_FILE"

// Defaults fills the empty fields with their defaults.
func (d DockerfileSpec) Defaults() DockerfileSpec {
	if strings.TrimSpace(d.Dockerfile) == "" {
		d.Dockerfile = "Dockerfile"
	}
	if strings.TrimSpace(d.Context) == "" {
		d.Context = "."
	}
	if strings.TrimSpace(d.Service) == "" {
		d.Service = "app"
	}
	if d.Restart == "" {
		d.Restart = "unless-stopped"
	}
	if d.Publish == 0 {
		d.Publish = d.Port
	}
	return d
}

// yq quotes s for YAML when it needs it.
func yq(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._/-", r))
	}) < 0 {
		return s
	}
	return strconv.Quote(s)
}

// Compose is the compose file for the spec. The web panel draws the same
// text (generatedCompose in app.js): keep the two in step.
func (d DockerfileSpec) Compose() string {
	d = d.Defaults()
	var b strings.Builder
	b.WriteString("# Written by Dockup for a repository with a Dockerfile and no compose file.\n")
	b.WriteString("# It is never added to your repository. Edit it in the project settings.\n")
	b.WriteString("services:\n")
	fmt.Fprintf(&b, "  %s:\n", yq(d.Service))
	b.WriteString("    build:\n")
	fmt.Fprintf(&b, "      context: %s\n", yq(d.Context))
	fmt.Fprintf(&b, "      dockerfile: %s\n", yq(d.Dockerfile))
	if d.Port > 0 {
		b.WriteString("    ports:\n")
		fmt.Fprintf(&b, "      - \"%d:%d\"\n", d.Publish, d.Port)
	}
	if d.Env {
		b.WriteString("    env_file:\n")
		b.WriteString("      - ${" + DockerfileEnvVar + "}\n")
	}
	fmt.Fprintf(&b, "    restart: %s\n", yq(d.Restart))
	return b.String()
}

// writeDockerfileCompose writes the job's compose file into the work folder
// and returns its path.
func (r *Runner) writeDockerfileCompose(j Job, dir string) (string, error) {
	df := j.Dockerfile
	ctxDir := filepath.Join(dir, filepath.FromSlash(df.Context))
	if fi, err := os.Stat(ctxDir); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("build context %s not found", ctxDir)
	}
	if df.Dockerfile != "" {
		p := filepath.Join(ctxDir, filepath.FromSlash(df.Dockerfile))
		if _, err := os.Stat(p); err != nil {
			if found := FindDockerfiles(dir); len(found) > 0 {
				return "", fmt.Errorf("Dockerfile not found: %s; found %s: set Dockerfile to one of these", p, strings.Join(found, ", "))
			}
			return "", fmt.Errorf("Dockerfile not found: %s", p)
		}
	}
	cd := filepath.Join(r.WorkDir, "compose")
	if err := os.MkdirAll(cd, 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(cd, j.key()+".yml")
	if err := os.WriteFile(p, []byte(df.Compose), 0o600); err != nil {
		return "", err
	}
	return p, nil
}

// writeAppEnv writes the project's variables (server env file, then inline,
// so inline wins) to a file in the work folder for the generated compose's
// env_file, and returns its path. The file exists even with no variables.
func (r *Runner) writeAppEnv(j Job, envPath string) (string, error) {
	var b strings.Builder
	if envPath != "" {
		raw, err := os.ReadFile(envPath)
		if err != nil {
			return "", fmt.Errorf("read env file: %w", err)
		}
		b.Write(raw)
		b.WriteString("\n")
	}
	if strings.TrimSpace(j.EnvInline) != "" {
		b.WriteString(j.EnvInline + "\n")
	}
	ed := filepath.Join(r.WorkDir, "env")
	if err := os.MkdirAll(ed, 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(ed, j.key()+".app.env")
	os.Remove(p)
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		return "", err
	}
	return p, nil
}

// IsDockerfile reports whether a repository path looks like a Dockerfile
// (Dockerfile, Dockerfile.prod, app.Dockerfile, Containerfile).
func IsDockerfile(p string) bool {
	n := strings.ToLower(filepath.Base(filepath.FromSlash(p)))
	return n == "dockerfile" || n == "containerfile" || strings.HasPrefix(n, "dockerfile.") || strings.HasSuffix(n, ".dockerfile")
}

// FindDockerfiles lists Dockerfiles under dir (relative paths, at most 3
// levels deep), shallowest first.
func FindDockerfiles(dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor", ".venv", "venv", "__pycache__":
				return filepath.SkipDir
			}
			if strings.Count(rel, string(filepath.Separator)) >= 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if IsDockerfile(rel) {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sortCompose(out)
	return out
}
