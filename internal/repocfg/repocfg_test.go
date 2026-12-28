package repocfg

import (
	"strings"
	"testing"
)

func TestGlob(t *testing.T) {
	for _, c := range []struct {
		pat, name string
		want      bool
	}{
		{"*.md", "README.md", true},
		{"*.md", "docs/guide/intro.md", true},
		{"*.md", "main.go", false},
		{"docs", "docs/a.md", true},
		{"docs", "web/docs/a.md", true},
		{"docs/", "docs/a.md", true},
		{"docs/**", "docs/a/b.md", true},
		{"docs/**", "src/docs.go", false},
		{"/docs/*.md", "docs/a.md", true},
		{"src/api", "src/api/v1/x.go", true},
		{"src/*.go", "src/api/x.go", false},
		{"**/*.go", "x.go", true},
		{"**/*.go", "a/b/x.go", true},
		{"**/test/**", "a/test/b/c.txt", true},
		{"**/test/**", "a/tests/c.txt", false},
	} {
		if got := Glob(c.pat, c.name); got != c.want {
			t.Errorf("Glob(%q, %q) = %v, want %v", c.pat, c.name, got, c.want)
		}
	}
}

func TestRelevantAndTags(t *testing.T) {
	tr := &Triggers{Paths: List{"src/**", "compose.yaml"}, Ignore: List{"*.md"}}
	got := tr.Relevant([]string{"README.md", "src/a.go", "src/notes.md", "docs/x.txt", "compose.yaml"})
	if strings.Join(got, ",") != "src/a.go,compose.yaml" {
		t.Fatalf("relevant: %v", got)
	}
	only := &Triggers{Ignore: List{"docs/**"}}
	if len(only.Relevant([]string{"docs/a.md"})) != 0 || len(only.Relevant([]string{"docs/a.md", "main.go"})) != 1 {
		t.Fatal("ignore-only rules")
	}
	tags := &Triggers{On: "tags", Tags: List{"v*"}}
	if !tags.TagMatch("v1.2.0") || tags.TagMatch("nightly") || tags.OnBranch() || !tags.OnTags() {
		t.Fatal("tag rules")
	}
	if (*Triggers)(nil).OnTags() || !(*Triggers)(nil).OnBranch() || !(&Triggers{On: "tags"}).TagMatch("anything") {
		t.Fatal("defaults")
	}
}

func TestParse(t *testing.T) {
	f, err := Parse([]byte(`
version: 1
compose: deploy/compose.yaml
profiles: web, worker
triggers:
  on: both
  tags: [v*]
  ignore:
    - docs/**
    - "*.md"
health:
  url: http://web:3000/healthz
  timeout: 90
hooks:
  pre: ./migrate.sh
build:
  pull: true
`))
	if err != nil {
		t.Fatal(err)
	}
	if *f.Compose != "deploy/compose.yaml" || len(*f.Profiles) != 2 || f.Triggers.On != "both" || len(f.Triggers.Ignore) != 2 ||
		*f.Health.Timeout != 90 || *f.Hooks.Pre != "./migrate.sh" || f.Hooks.Post != nil || !*f.Build.Pull || f.Build.NoCache != nil {
		t.Fatalf("parsed: %+v", f)
	}
	if strings.Join(f.Sets(), ",") != "compose file,profiles,trigger rules,health check,health timeout,pre-deploy hook,image pull" {
		t.Fatalf("sets: %v", f.Sets())
	}
	if f, err := Parse(nil); err != nil || len(f.Sets()) != 0 {
		t.Fatalf("empty file: %v %v", f, err)
	}
	if f, err := Parse([]byte("triggers:\n")); err != nil || f.Triggers == nil || !f.Triggers.Empty() {
		t.Fatalf("empty triggers key: %+v %v", f, err)
	}
	for in, want := range map[string]string{
		"helth:\n  url: x\n":           `line 1: unknown setting "helth"`,
		"compose: ../etc/passwd\n":     "compose:",
		"triggers:\n  on: sometimes\n": "on must be branch, tags or both",
		"health:\n  url: ftp://x\n":    "health.url",
		"version: 2\n":                 "version",
		"profiles: [\"bad name\"]\n":   "profiles",
		"a: 1\n---\nb: 2\n":            "unknown setting",
		"triggers:\n  paths: [../x]\n": ".. is not allowed",
		"health:\n  timeout: 99999\n":  "health.timeout",
		"build:\n  no_cache: maybe\n":  "line 2",
	} {
		if _, err := Parse([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Parse(%q) error = %v, want it to mention %q", in, err, want)
		}
	}
}

func TestParseTimeoutRollback(t *testing.T) {
	f, err := Parse([]byte("timeout: 45\nrollback: false\n"))
	if err != nil || *f.Timeout != 45 || *f.Rollback {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err := Parse([]byte("timeout: 5000\n")); err == nil {
		t.Fatal("a timeout over a day is accepted")
	}
}
