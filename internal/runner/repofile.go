package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/RamizMohammad/dockup/internal/repocfg"
)

// RepoConfig asks the runner to read dockup.yml from the top of the source
// after the checkout and to let it replace some of the job's settings.
type RepoConfig struct {
	Hooks     bool `json:"hooks,omitempty"`     // the file may set the pre and post deploy commands
	KeepCache bool `json:"keepCache,omitempty"` // this deploy has its own cache choice, which build.no_cache does not replace
}

// RepoFile is what the runner found: the file's name ("" = none) and text,
// or why it could not be used, and which settings it replaced.
type RepoFile struct {
	Name    string   `json:"name,omitempty"`
	Text    string   `json:"text,omitempty"`
	Err     string   `json:"err,omitempty"`
	Applied []string `json:"applied,omitempty"`
	Ignored []string `json:"ignored,omitempty"`
}

var reTag = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/+-]{0,199}$`)

// ValidTag reports whether tag is a tag name Dockup passes to git.
func ValidTag(tag string) bool {
	return reTag.MatchString(tag) && !strings.Contains(tag, "..") && !strings.HasSuffix(tag, ".lock") &&
		!strings.HasSuffix(tag, "/") && !strings.Contains(tag, "//") && !strings.Contains(tag, "@{")
}

// readRepoFile reads dockup.yml from dir and applies it to j and
// composeFile. A file that cannot be read or has a mistake fails the build:
// deploying with half of the intended settings would be worse.
func readRepoFile(j *Job, dir string, composeFile *string, m *masker) (*RepoFile, error) {
	rf := &RepoFile{}
	var raw []byte
	var other []string
	for _, n := range repocfg.Names {
		p := filepath.Join(dir, n)
		if d := filepath.Dir(n); d != "." {
			// the .dockup folder must be a real folder in the source, not a
			// link that leads somewhere else on the server
			if fi, err := os.Lstat(filepath.Join(dir, d)); err != nil || !fi.IsDir() {
				continue
			}
		}
		fi, err := os.Lstat(p)
		if err != nil {
			continue
		}
		if rf.Name != "" {
			other = append(other, n)
			continue
		}
		rf.Name = n
		if !fi.Mode().IsRegular() {
			rf.Err = "not a regular file (a link or a folder)"
		} else if fi.Size() > repocfg.MaxSize {
			rf.Err = fmt.Sprintf("larger than %d KB", repocfg.MaxSize>>10)
		} else if raw, err = os.ReadFile(p); err != nil {
			rf.Err = err.Error()
		}
	}
	if rf.Name == "" {
		m.log("==> no .dockup/dockup.yml or dockup.yml in the source: the project's settings apply")
		return rf, nil
	}
	if len(other) > 0 {
		m.log("==> using " + rf.Name + "; also found " + strings.Join(other, ", ") + ", which is not read")
	}
	if rf.Err != "" {
		return rf, fmt.Errorf("%s: %s", rf.Name, rf.Err)
	}
	rf.Text = strings.ToValidUTF8(string(raw), "?")
	f, err := repocfg.Parse(raw)
	if err != nil {
		rf.Err = err.Error()
		return rf, fmt.Errorf("%s has a mistake, so nothing was deployed: %s", rf.Name, rf.Err)
	}
	applied := func(s string) { rf.Applied = append(rf.Applied, s) }
	ignored := func(s string) { rf.Ignored = append(rf.Ignored, s) }
	if f.Compose != nil {
		if j.Dockerfile != nil {
			ignored("compose: the project deploys with a Dockerfile, set in Dockup")
		} else {
			*composeFile = *f.Compose
			applied("compose file")
		}
	}
	if f.Profiles != nil {
		j.Profiles = append([]string{}, (*f.Profiles)...)
		applied("profiles")
	}
	if h := f.Health; h != nil {
		if h.URL != nil {
			j.HealthURL = *h.URL
			applied("health check")
		}
		if h.Timeout != nil {
			j.HealthSecs = *h.Timeout
			applied("health timeout")
		}
	}
	if h := f.Hooks; h != nil && (h.Pre != nil || h.Post != nil) {
		if !j.RepoConfig.Hooks {
			ignored("hooks: the project does not let dockup.yml set hooks (Configure > Source & Compose)")
		} else {
			if h.Pre != nil {
				j.PreCmd = *h.Pre
				applied("pre-deploy hook")
			}
			if h.Post != nil {
				j.PostCmd = *h.Post
				applied("post-deploy hook")
			}
		}
	}
	if b := f.Build; b != nil {
		if b.NoCache != nil {
			if j.RepoConfig.KeepCache {
				ignored("build.no_cache: this deploy was started with its own cache choice")
			} else {
				j.NoCache = *b.NoCache
				applied("build cache")
			}
		}
		if b.Pull != nil {
			j.Pull = *b.Pull
			applied("image pull")
		}
	}
	if f.Triggers != nil {
		applied("trigger rules")
	}
	if f.Timeout != nil {
		applied("deploy timeout")
	}
	if f.Rollback != nil {
		applied("auto rollback")
	}
	if keys := f.Project.Keys(); len(keys) > 0 {
		ignored("project: " + strings.Join(keys, ", ") + " (project settings are only used by an upload or \"Load from git\" in Dockup)")
	}
	if len(rf.Applied) == 0 {
		m.log("==> " + rf.Name + " sets nothing: the project's settings apply")
	} else {
		m.log("==> " + rf.Name + " sets: " + strings.Join(rf.Applied, ", ") + " (these replace the project's settings)")
	}
	for _, s := range rf.Ignored {
		m.log("==> " + rf.Name + " ignored " + s)
	}
	return rf, nil
}
