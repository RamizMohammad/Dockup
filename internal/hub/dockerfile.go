package hub

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// dockerfileOn reports whether a project deploys in Dockerfile mode.
func dockerfileOn(p *store.Project) bool { return p.Dockerfile != nil && p.Dockerfile.Enabled }

// dockerfileSpec is the compose file a project's Dockerfile mode writes.
func dockerfileSpec(p *store.Project) runner.DockerfileSpec {
	d := p.Dockerfile
	return runner.DockerfileSpec{Context: d.Context, Dockerfile: d.Dockerfile, Service: d.Service, Port: d.Port, Publish: d.Publish,
		Restart: d.Restart, Env: p.EnvFile != "" || p.EnvEnc != ""}.Defaults()
}

// dockerfileCompose is the compose file a Dockerfile-mode project deploys
// with: the one edited in its settings, or the one written from them.
func dockerfileCompose(p *store.Project) string {
	if c := strings.TrimSpace(p.Dockerfile.Compose); c != "" {
		return c + "\n"
	}
	return dockerfileSpec(p).Compose()
}

// dockerfileJob is what the runner needs for a Dockerfile-mode project.
func dockerfileJob(p *store.Project) *runner.DockerfileJob {
	if !dockerfileOn(p) {
		return nil
	}
	sp := dockerfileSpec(p)
	j := &runner.DockerfileJob{Compose: dockerfileCompose(p), Context: sp.Context, Dockerfile: sp.Dockerfile}
	if strings.TrimSpace(p.Dockerfile.Compose) != "" {
		// an edited file may build from elsewhere: compose reports that itself
		j.Context, j.Dockerfile = ".", ""
	}
	return j
}

var restarts = map[string]bool{"": true, "unless-stopped": true, "always": true, "on-failure": true, "no": true}

// relInside cleans a path that must stay inside the source folder.
func relInside(v, what string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	c := path.Clean(strings.ReplaceAll(v, "\\", "/"))
	if strings.HasPrefix(c, "/") || c == ".." || strings.HasPrefix(c, "../") || strings.ContainsAny(c, "\n\r\x00") {
		return "", fmt.Errorf("%s must be a relative path inside the repository or folder", what)
	}
	return c, nil
}

// validDockerfile checks a project's Dockerfile mode; nil or off is fine.
func validDockerfile(d *store.Dockerfile) error {
	if d == nil || !d.Enabled {
		return nil
	}
	var err error
	if d.Context, err = relInside(d.Context, "build context"); err != nil {
		return err
	}
	if d.Dockerfile, err = relInside(d.Dockerfile, "Dockerfile"); err != nil {
		return err
	}
	d.Service = strings.TrimSpace(d.Service)
	d.Restart = strings.TrimSpace(d.Restart)
	switch {
	case d.Service != "" && !serviceRe.MatchString(d.Service):
		return errors.New("service name: letters, digits, dot, dash and underscore, starting with a letter or digit")
	case d.Port < 0 || d.Port > 65535 || d.Publish < 0 || d.Publish > 65535:
		return errors.New("ports must be between 1 and 65535")
	case d.Publish != 0 && d.Port == 0:
		return errors.New("set the container port too: the port your app listens on inside its container")
	case !restarts[d.Restart]:
		return errors.New("restart must be unless-stopped, always, on-failure or no")
	case len(d.Compose) > 64<<10:
		return errors.New("the compose file is larger than 64 KB")
	case strings.TrimSpace(d.Compose) != "" && !strings.Contains(d.Compose, "services:"):
		return errors.New("the edited compose file has no services: section")
	}
	return nil
}
