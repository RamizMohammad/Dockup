package hub

import (
	"strings"
	"testing"

	"github.com/RamizMohammad/dockup/internal/repocfg"
	"github.com/RamizMohammad/dockup/internal/store"
)

func TestParsePush(t *testing.T) {
	gh := parsePush([]byte(`{"ref":"refs/heads/main","after":"` + strings.Repeat("a", 40) + `","head_commit":{"id":"` + strings.Repeat("b", 40) + `"},
		"commits":[{"added":["docs/a.md"],"modified":["README.md"],"removed":[]},{"modified":["docs/a.md","src/x.go"]}]}`))
	if gh.Commit != strings.Repeat("b", 40) || !gh.Complete || strings.Join(gh.Files, ",") != "docs/a.md,README.md,src/x.go" {
		t.Fatalf("github push: %+v", gh)
	}
	gl := parsePush([]byte(`{"ref":"refs/heads/main","total_commits_count":30,"commits":[{"modified":["a"]}]}`))
	if gl.Complete {
		t.Fatal("a GitLab push with more commits than listed counts as complete")
	}
	if p := parsePush([]byte(`{"ref":"refs/heads/main","commits":[]}`)); p.Complete {
		t.Fatal("a push with no commit list counts as complete")
	}
	tag := parsePush([]byte(`{"ref":"refs/tags/v1.0","after":"` + strings.Repeat("c", 40) + `"}`))
	if tag.Commit != "" {
		t.Fatal("the after of a tag push (maybe a tag object) was taken as its commit")
	}
	if del := parsePush([]byte(`{"ref":"refs/heads/main","after":"0000000000000000000000000000000000000000"}`)); !del.Deleted {
		t.Fatal("a deleted branch is not seen")
	}
}

func TestDecide(t *testing.T) {
	p := &store.Project{Source: store.Source{Kind: "git", Branch: "main"}}
	main := push{Ref: "refs/heads/main", Files: []string{"docs/a.md"}, Complete: true}
	if d := decide(p, main); !d.Deploy {
		t.Fatal("no rules: a push to the branch deploys")
	}
	if d := decide(p, push{Ref: "refs/heads/dev"}); d.Deploy || d.Skip != "" {
		t.Fatal("another branch is skipped without a record")
	}
	if d := decide(p, push{Ref: "refs/tags/v1"}); d.Deploy || d.Skip != "" {
		t.Fatal("tags do not deploy without tag rules")
	}
	p.Triggers = &repocfg.Triggers{Ignore: repocfg.List{"docs/**", "*.md"}}
	if d := decide(p, main); d.Deploy || !strings.Contains(d.Skip, "docs/a.md") {
		t.Fatalf("docs-only push: %+v", d)
	}
	if d := decide(p, push{Ref: "refs/heads/main", Files: []string{"docs/a.md", "main.go"}, Complete: true}); !d.Deploy || !strings.Contains(d.Note, "1 of 2") {
		t.Fatalf("push with code: %+v", d)
	}
	if d := decide(p, push{Ref: "refs/heads/main", Files: []string{"docs/a.md"}}); !d.Deploy {
		t.Fatal("an incomplete file list must deploy")
	}
	if d := decide(p, push{Ref: "refs/heads/main", Files: []string{"dockup.yml"}, Complete: true}); !d.Deploy {
		t.Fatal("a change to dockup.yml must deploy")
	}
	p.Triggers = &repocfg.Triggers{On: "tags", Tags: repocfg.List{"v*"}}
	if d := decide(p, main); d.Deploy || !strings.Contains(d.Skip, "tags v* only") {
		t.Fatalf("tags-only, branch push: %+v", d)
	}
	if d := decide(p, push{Ref: "refs/tags/v2.1.0"}); !d.Deploy || d.Tag != "v2.1.0" {
		t.Fatalf("matching tag: %+v", d)
	}
	if d := decide(p, push{Ref: "refs/tags/nightly"}); d.Deploy || d.Skip == "" {
		t.Fatalf("other tag: %+v", d)
	}
	if d := decide(p, push{Ref: "refs/tags/-x"}); d.Deploy {
		t.Fatal("a tag name git could read as an option deploys")
	}
	// rules from dockup.yml replace the ones set in Dockup, once read
	p.RepoConfig = &store.RepoConfig{Enabled: true}
	p.RepoFile = &store.RepoFile{Name: "dockup.yml", Triggers: &repocfg.Triggers{}}
	if d := decide(p, main); !d.Deploy {
		t.Fatal("empty file rules: every branch push deploys")
	}
	p.RepoConfig.Enabled = false
	if d := decide(p, main); d.Deploy {
		t.Fatal("file rules are used while dockup.yml is turned off")
	}
}
