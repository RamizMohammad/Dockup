package runner

// Running stacks: the Compose projects already running on a server, read
// from the labels Docker Compose puts on every container it starts, so an
// admin can bring one into Dockup without redeploying it.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RunningStack is one Compose project found on a server.
type RunningStack struct {
	Name        string   `json:"name"`               // compose project name (-p)
	WorkingDir  string   `json:"workingDir"`         // compose's project directory
	ConfigFiles []string `json:"configFiles"`        // the -f files it was started with, in order
	EnvFiles    []string `json:"envFiles,omitempty"` // --env-file paths, when compose recorded them
	Services    []string `json:"services"`           // service names, sorted
	Containers  int      `json:"containers"`         // all containers of the project
	Running     int      `json:"running"`            // of which running
	Self        bool     `json:"self,omitempty"`     // the stack Dockup itself runs in
	Missing     string   `json:"missing,omitempty"`  // why it cannot be adopted as found, if it cannot
}

type stackCtr struct {
	ID     string `json:"Id"`
	Config struct {
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
	State struct {
		Running bool `json:"Running"`
	} `json:"State"`
}

// splitList splits a compose label that holds a comma separated list.
func splitList(v string) []string {
	var out []string
	for _, x := range strings.Split(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// ListStacks lists the Compose projects with containers on this server
// (running or stopped). Job helpers and Dockup's load balancers are left out.
func (r *Runner) ListStacks(ctx context.Context) ([]RunningStack, error) {
	env := buildEnv(nil)
	out, err := r.capture(ctx, "", env, "docker", "ps", "-aq", "--no-trunc", "--filter", "label=com.docker.compose.project")
	if err != nil {
		return nil, errors.New("could not list containers: is Docker reachable? " + strings.TrimSpace(out))
	}
	ids := strings.Fields(out)
	var cs []stackCtr
	for len(ids) > 0 {
		n := min(len(ids), 200)
		raw, _ := r.capture(ctx, "", env, "docker", append([]string{"inspect", "--type", "container"}, ids[:n]...)...)
		var part []stackCtr
		if json.Unmarshal([]byte(raw), &part) == nil {
			cs = append(cs, part...)
		}
		ids = ids[n:]
	}
	selfProject := ""
	if me := r.self(ctx, env); me != nil {
		selfProject = me.Config.Labels["com.docker.compose.project"]
	}
	byName := map[string]*RunningStack{}
	svcs := map[string]map[string]bool{}
	for _, c := range cs {
		l := c.Config.Labels
		name := l["com.docker.compose.project"]
		if name == "" || l["dockup.role"] != "" || l["dockup.lb"] != "" {
			continue
		}
		s := byName[name]
		if s == nil {
			s = &RunningStack{Name: name, Self: name == selfProject}
			byName[name] = s
			svcs[name] = map[string]bool{}
		}
		if s.WorkingDir == "" {
			s.WorkingDir = l["com.docker.compose.project.working_dir"]
		}
		if len(s.ConfigFiles) == 0 {
			s.ConfigFiles = splitList(l["com.docker.compose.project.config_files"])
		}
		if len(s.EnvFiles) == 0 {
			s.EnvFiles = splitList(l["com.docker.compose.project.environment_file"])
		}
		if sv := l["com.docker.compose.service"]; sv != "" {
			svcs[name][sv] = true
		}
		s.Containers++
		if c.State.Running {
			s.Running++
		}
	}
	list := make([]RunningStack, 0, len(byName))
	for name, s := range byName {
		for sv := range svcs[name] {
			s.Services = append(s.Services, sv)
		}
		sort.Strings(s.Services)
		s.Missing = adoptProblem(*s)
		if s.Missing == "" {
			if gone := stackFilesGone(*s); len(gone) > 0 {
				s.Missing = "Its compose file is no longer on the server: " + strings.Join(gone, ", ")
			}
		}
		list = append(list, *s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// adoptProblem says why a stack cannot be adopted as found, or "".
func adoptProblem(s RunningStack) string {
	switch {
	case s.Self:
		return "This is the stack Dockup itself runs in."
	case len(s.ConfigFiles) == 0 || s.WorkingDir == "":
		return "Compose did not record where its compose files are (it was started by an old Compose, or by another tool)."
	case strings.HasPrefix(s.ConfigFiles[0], "-") || !filepath.IsAbs(s.ConfigFiles[0]):
		return "It was started from standard input or a relative path, so there is no compose file on disk to deploy from."
	case !filepath.IsAbs(s.WorkingDir):
		return "Its project folder is not an absolute path."
	}
	return ""
}

// stackFilesGone reports which of a stack's compose files no longer exist,
// looking through the host mount when Dockup runs in a container. It reports
// nothing when it cannot see the server's files at all.
func stackFilesGone(s RunningStack) []string {
	if h := GetHostAccess(); h.Container && !h.Mounted {
		return nil
	}
	var gone []string
	for _, f := range s.ConfigFiles {
		if _, err := os.Stat(f); err == nil {
			continue
		}
		if _, err := hostFile(f, "compose file"); err == nil {
			continue
		}
		gone = append(gone, f)
	}
	return gone
}
