package hub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

func writeLog(t *testing.T, lines ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "b.log")
	var b strings.Builder
	for _, l := range lines {
		b.WriteString("2026-12-26T10:00:00.000Z\t" + l + "\n")
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSummarizeBuildkitFailure(t *testing.T) {
	p := writeLog(t,
		"Started by ramiz (manual) on prod",
		runner.StagePrefix+"checkout running",
		"==> at abc1234",
		runner.StagePrefix+"checkout success",
		runner.StagePrefix+"up running",
		"$ docker compose -p web -f /srv/web/compose.yaml up -d --build --remove-orphans",
		"#8 [web 4/6] RUN npm ci",
		"#8 2.31 npm ERR! code ERESOLVE",
		"#8 2.31 npm ERR! could not resolve dependency react@19",
		"#8 ERROR: process \"/bin/sh -c npm ci\" did not complete successfully: exit code: 1",
		"------",
		" > [web 4/6] RUN npm ci:",
		"------",
		"failed to solve: process \"/bin/sh -c npm ci\" did not complete successfully: exit code: 1",
		runner.StagePrefix+"up failed",
		"==> FAILED: compose up: exit status 1",
	)
	f := summarizeFailure(p, "compose up: exit status 1", []store.Stage{{Name: "checkout", Status: "success"}, {Name: "up", Status: "failed"}})
	if f == nil {
		t.Fatal("no summary")
	}
	if f.Stage != "up" || f.Command != "npm ci" || f.Exit != 1 || f.Step != "web 4/6" {
		t.Errorf("summary %+v", f)
	}
	if !strings.Contains(f.Cause, "failed to solve") || f.Line != 11 {
		t.Errorf("cause %q at %d", f.Cause, f.Line)
	}
	text := failureText(f)
	if !strings.Contains(text, "ERESOLVE") {
		t.Errorf("lines miss the first error: %q", text)
	}
}

func TestSummarizeComposeFailure(t *testing.T) {
	p := writeLog(t,
		runner.StagePrefix+"up running",
		"$ docker compose -p api up -d --build --remove-orphans",
		" Container api-db-1  Running",
		"Error response from daemon: driver failed programming external connectivity: Bind for 0.0.0.0:5432 failed: port is already allocated",
		runner.StagePrefix+"up failed",
		"==> FAILED: compose up: exit status 1",
	)
	f := summarizeFailure(p, "compose up: exit status 1", nil)
	if f == nil || !strings.Contains(f.Cause, "port is already allocated") || f.Exit != 1 || !strings.HasPrefix(f.Command, "docker compose") || f.Line != 3 {
		t.Fatalf("summary %+v", f)
	}
}

func TestEnvDiff(t *testing.T) {
	old := []runner.EnvVar{{Key: "A", Value: "1"}, {Key: "B", Value: "x"}, {Key: "TOKEN", Value: "fp1", Masked: true}}
	cur := []runner.EnvVar{{Key: "A", Value: "2"}, {Key: "C", Value: "y"}, {Key: "TOKEN", Value: "fp2", Masked: true}}
	ch, same := envDiff(old, cur, true)
	if same != 0 || len(ch) != 4 {
		t.Fatalf("%v %d", ch, same)
	}
	want := map[string]string{"A": "changed", "B": "removed", "C": "added", "TOKEN": "changed"}
	for _, c := range ch {
		if want[c.Key] != c.Change {
			t.Errorf("%s: %s", c.Key, c.Change)
		}
		if c.Key == "TOKEN" && (c.Old != "" || c.New != "") {
			t.Error("masked value shown")
		}
	}
	ch, _ = envDiff(old, cur, false)
	for _, c := range ch {
		if c.Old != "" || c.New != "" {
			t.Error("value shown without permission")
		}
	}
}
