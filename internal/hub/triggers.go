package hub

// Trigger rules and dockup.yml.
//
// Trigger rules narrow which webhook pushes deploy: only tags that match a
// pattern, and only branch pushes that change files the path rules count.
// A push the rules turn away is kept on the project as a skip, with the
// reason, and shown on the Activity page.
//
// dockup.yml is read by the runner after the checkout of a deploy, because
// only the server has the code. The runner applies what changes the deploy
// itself (compose file, profiles, health check, hooks, build options). The
// hub keeps what the file said and uses its trigger rules for the pushes
// that come after: the rules of the newest deploy of the project's own
// branch (or of a tag) that read the file.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/repocfg"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

const maxSkips = 20

var reSHA = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// effTriggers are the trigger rules that apply to p, and whether they come
// from dockup.yml.
func effTriggers(p *store.Project) (*repocfg.Triggers, bool) {
	if rc := p.RepoConfig; rc != nil && rc.Enabled && p.RepoFile != nil && p.RepoFile.Triggers != nil {
		return p.RepoFile.Triggers, true
	}
	return p.Triggers, false
}

// fileRepo is the dockup.yml p reads, when it reads one.
func fileRepo(p *store.Project) *store.RepoFile {
	if rc := p.RepoConfig; rc != nil && rc.Enabled {
		return p.RepoFile
	}
	return nil
}

// push is what a push webhook says, whatever git host sent it.
type push struct {
	Ref      string
	Commit   string   // the pushed commit (for a tag, the commit it points to), when known
	Files    []string // files added, changed or removed by the pushed commits
	Complete bool     // Files lists every changed file
	Deleted  bool
}

// parsePush reads the push payload of GitHub, Gitea, Forgejo or GitLab.
func parsePush(body []byte) push {
	var pl struct {
		Ref         string `json:"ref"`
		After       string `json:"after"`
		CheckoutSHA string `json:"checkout_sha"` // GitLab
		Deleted     bool   `json:"deleted"`
		HeadCommit  *struct {
			ID string `json:"id"`
		} `json:"head_commit"`
		Commits []struct {
			Added    []string `json:"added"`
			Modified []string `json:"modified"`
			Removed  []string `json:"removed"`
		} `json:"commits"`
		TotalGitLab int `json:"total_commits_count"`
		TotalGitea  int `json:"total_commits"`
	}
	if json.Unmarshal(body, &pl) != nil {
		return push{}
	}
	p := push{Ref: pl.Ref, Deleted: pl.Deleted || strings.Trim(pl.After, "0") == "" && pl.After != ""}
	switch {
	case pl.HeadCommit != nil && pl.HeadCommit.ID != "":
		p.Commit = pl.HeadCommit.ID
	case pl.CheckoutSHA != "":
		p.Commit = pl.CheckoutSHA
	case !strings.HasPrefix(pl.Ref, "refs/tags/"):
		p.Commit = pl.After // for an annotated tag this is the tag, not a commit
	}
	if !reSHA.MatchString(p.Commit) {
		p.Commit = ""
	}
	seen := map[string]bool{}
	for _, c := range pl.Commits {
		for _, l := range [][]string{c.Added, c.Modified, c.Removed} {
			for _, f := range l {
				if f != "" && !seen[f] && len(seen) < 5000 {
					seen[f] = true
					p.Files = append(p.Files, f)
				}
			}
		}
	}
	total := max(pl.TotalGitLab, pl.TotalGitea)
	// GitHub lists at most 2048 commits, GitLab 20: a longer push, or one
	// with no commit list (a new branch, a force push), cannot be checked
	p.Complete = len(pl.Commits) > 0 && len(pl.Commits) < 2048 && (total == 0 || total <= len(pl.Commits)) && len(seen) < 5000
	return p
}

// decision is what the trigger rules make of a push for one project.
type decision struct {
	Deploy bool
	Tag    string // deploy this tag
	Note   string // a line for the build log
	Skip   string // why it does not deploy; "" = not worth recording (another branch)
}

// decide applies p's trigger rules to ps.
func decide(p *store.Project, ps push) decision {
	t, fromFile := effTriggers(p)
	from := ""
	if fromFile {
		from = " (rules from dockup.yml)"
	}
	branch := savedBranch(p)
	if tag, ok := strings.CutPrefix(ps.Ref, "refs/tags/"); ok {
		switch {
		case ps.Deleted || !t.OnTags():
			return decision{}
		case !runner.ValidTag(tag):
			return decision{Skip: "tag " + cut(tag, 80) + ": the name has characters Dockup does not pass to git"}
		case !t.TagMatch(tag):
			return decision{Skip: "tag " + tag + " does not match " + strings.Join(t.Tags, ", ") + from}
		}
		return decision{Deploy: true, Tag: tag, Note: "==> tag " + tag + " matches the trigger rules" + from}
	}
	if ps.Ref != "refs/heads/"+branch || ps.Deleted {
		return decision{}
	}
	if !t.OnBranch() {
		return decision{Skip: "push to " + branch + ": the project deploys on " + t.Describe(branch) + from}
	}
	if !t.HasPaths() {
		return decision{Deploy: true}
	}
	if !ps.Complete {
		return decision{Deploy: true, Note: "==> the push did not list every changed file, so the path rules were not checked" + from}
	}
	for _, f := range ps.Files {
		if repocfg.IsName(f) {
			return decision{Deploy: true, Note: "==> " + f + " changed, so the push deploys whatever the path rules say"}
		}
	}
	rel := t.Relevant(ps.Files)
	if len(rel) == 0 {
		return decision{Skip: fmt.Sprintf("no changed file counts under the path rules%s: %s", from, listFiles(ps.Files, 4))}
	}
	return decision{Deploy: true, Note: fmt.Sprintf("==> %d of %d changed files count under the path rules%s: %s", len(rel), len(ps.Files), from, listFiles(rel, 4))}
}

func listFiles(fs []string, n int) string {
	if len(fs) == 0 {
		return "none"
	}
	out := make([]string, 0, n)
	for i, f := range fs {
		if i == n {
			break
		}
		out = append(out, cut(f, 80))
	}
	s := strings.Join(out, ", ")
	if len(fs) > n {
		s += fmt.Sprintf(" and %d more", len(fs)-n)
	}
	return s
}

// queuePush queues the deploy a decision asks for and writes its note.
func (h *Hub) queuePush(pid, trigger, by string, d decision, ps push) (*store.Build, error) {
	var b *store.Build
	var err error
	if d.Tag != "" {
		b, err = h.enqueueTag(pid, trigger, by, d.Tag, ps.Commit)
	} else {
		b, err = h.enqueue(pid, "deploy", trigger, by, nil, "")
	}
	if err == nil && d.Note != "" {
		h.logs.Append(b.ID, d.Note)
	}
	return b, err
}

// enqueueTag queues a deploy of a tag of a git project.
func (h *Hub) enqueueTag(pid, trigger, by, tag, commit string) (*store.Build, error) {
	return h.enqueueBranch(pid, 0, "deploy", trigger, by, nil, commit, "", "refs/tags/"+tag)
}

// recordSkip keeps a push the trigger rules did not deploy.
func (h *Hub) recordSkip(pid string, ps push, via, reason string) {
	sk := store.Skip{Time: time.Now(), Ref: cut(ps.Ref, 200), Commit: cut(ps.Commit, 64), Via: via, Reason: cut(reason, 400)}
	h.db.Update(func(s *store.State) {
		p := h.projectByID(s, pid)
		if p == nil {
			return
		}
		out := []store.Skip{sk}
		for _, x := range p.Skips {
			if len(out) == maxSkips {
				break
			}
			out = append(out, x)
		}
		p.Skips = out
	})
}

// saveRepoFile keeps what a deploy found in dockup.yml. Only deploys of the
// project's own branch or of a tag count: a one-off branch, a rollback to
// an old commit or a preview must not change the rules of later pushes.
func (h *Hub) saveRepoFile(id, commit string, rf *runner.RepoFile) {
	if rf == nil {
		return
	}
	b, ok := h.db.Build(id)
	if !ok || b.Preview != 0 || b.Action != "deploy" || b.Branch != "" {
		return
	}
	nf := &store.RepoFile{Name: cut(rf.Name, 40), Build: b.Number, Commit: cut(commit, 64), Read: time.Now(), Err: cut(rf.Err, 600)}
	if rf.Name != "" {
		nf.Text = cut(rf.Text, repocfg.MaxSize)
		for i, x := range rf.Applied {
			if i < 12 {
				nf.Applied = append(nf.Applied, cut(x, 120))
			}
		}
		for i, x := range rf.Ignored {
			if i < 12 {
				nf.Ignored = append(nf.Ignored, cut(x, 200))
			}
		}
	}
	// the hub reads the rules itself rather than trusting what the server says
	if rf.Name != "" && nf.Err == "" {
		if f, err := repocfg.Parse([]byte(rf.Text)); err != nil {
			nf.Err = cut(err.Error(), 600)
		} else {
			nf.Triggers, nf.Timeout, nf.Rollback = f.Triggers, f.Timeout, f.Rollback
		}
	}
	h.db.Update(func(s *store.State) {
		p := h.projectByID(s, b.ProjectID)
		if p == nil || p.RepoConfig == nil || !p.RepoConfig.Enabled {
			return
		}
		if rf.Name != "" && nf.Err != "" && p.RepoFile != nil {
			// a broken file keeps the last good rules
			nf.Triggers, nf.Timeout, nf.Rollback = p.RepoFile.Triggers, p.RepoFile.Timeout, p.RepoFile.Rollback
		}
		p.RepoFile = nf
	})
}

// validTriggers trims and checks trigger rules set in Dockup.
func validTriggers(t **repocfg.Triggers) error {
	*t = repocfg.Normalize(*t)
	return (*t).Check()
}

// skipView is one skipped push on the Activity page.
type skipView struct {
	store.Skip
	ProjectID string `json:"projectId"`
	Project   string `json:"project"`
}

// skipViews are the newest skipped pushes of the projects vis can see.
func skipViews(s *store.State, vis map[string]bool, n int) []skipView {
	out := []skipView{}
	for _, p := range s.Projects {
		if !sees(vis, p.ID) {
			continue
		}
		for _, x := range p.Skips {
			out = append(out, skipView{Skip: x, ProjectID: p.ID, Project: p.Name})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	if len(out) > n {
		out = out[:n]
	}
	return out
}
