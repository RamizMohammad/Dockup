package runner

// Service states: what each container of every Compose stack on this server
// is doing right now, read with one docker ps and one docker inspect. The
// hub turns it into service offline alerts. It is cheap enough to run on
// every agent ping (30 s).

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// ContainerState is one container of a Compose service.
type ContainerState struct {
	Stack    string `json:"stack"`            // compose project name
	Service  string `json:"service"`          // compose service name
	Name     string `json:"name"`             // container name
	State    string `json:"state"`            // created | running | paused | restarting | removing | exited | dead
	Exit     int    `json:"exit,omitempty"`   // exit code, when exited
	Health   string `json:"health,omitempty"` // starting | healthy | unhealthy, when the image has a health check
	Restarts int    `json:"restarts"`         // restarts by Docker's restart policy
}

// inspectFmt prints the fields ServiceStates needs, tab separated, one
// container per line. Compose names never hold tabs.
const inspectFmt = `{{index .Config.Labels "com.docker.compose.project"}}	{{index .Config.Labels "com.docker.compose.service"}}	` +
	`{{index .Config.Labels "com.docker.compose.oneoff"}}	{{index .Config.Labels "dockup.role"}}	{{index .Config.Labels "dockup.lb"}}	` +
	`{{.Name}}	{{.State.Status}}	{{.State.ExitCode}}	{{.RestartCount}}	{{if .State.Health}}{{.State.Health.Status}}{{end}}`

// ServiceStates lists the containers of every Compose stack on this server.
// Job helpers, Dockup's load balancers and one-off `compose run`
// containers are left out. An error means Docker could not be asked.
func (r *Runner) ServiceStates(ctx context.Context) ([]ContainerState, error) {
	env := buildEnv(nil)
	out, err := r.capture(ctx, "", env, "docker", "ps", "-aq", "--no-trunc", "--filter", "label=com.docker.compose.project")
	if err != nil {
		return nil, errors.New("Docker is not reachable")
	}
	ids := strings.Fields(out)
	list := []ContainerState{}
	for len(ids) > 0 {
		n := min(len(ids), 200)
		raw, _ := r.capture(ctx, "", env, "docker", append([]string{"inspect", "--type", "container", "--format", inspectFmt}, ids[:n]...)...)
		ids = ids[n:]
		for _, line := range strings.Split(raw, "\n") {
			f := strings.Split(line, "\t")
			if len(f) < 10 || f[0] == "" || f[1] == "" {
				continue
			}
			if strings.EqualFold(f[2], "true") || f[3] != "" || f[4] != "" {
				continue
			}
			c := ContainerState{Stack: f[0], Service: f[1], Name: strings.TrimPrefix(f[5], "/"), State: f[6], Health: strings.TrimSpace(f[9])}
			c.Exit, _ = strconv.Atoi(f[7])
			c.Restarts, _ = strconv.Atoi(f[8])
			if c.State != "exited" {
				c.Exit = 0
			}
			list = append(list, c)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Stack != list[j].Stack {
			return list[i].Stack < list[j].Stack
		}
		return list[i].Name < list[j].Name
	})
	return list, nil
}
