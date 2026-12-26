package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testBuilds(pid string, n int, start time.Time) []*Build {
	var out []*Build
	for i := 1; i <= n; i++ {
		t := start.Add(time.Duration(i) * time.Minute)
		out = append(out, &Build{ID: NewID(), ProjectID: pid, Number: i, Action: "deploy", Status: "success",
			Commit: fmt.Sprintf("%040x", i), Queued: t, Started: t, Finished: t.Add(30 * time.Second),
			Stages: []Stage{{Name: "up", Status: "success", Start: t, End: t.Add(time.Second)}}})
	}
	return out
}

func liveCount(s *Store, pid string) int {
	n := 0
	s.View(func(st *State) {
		for _, b := range st.Builds {
			if b.ProjectID == pid {
				n++
			}
		}
	})
	return n
}

func TestOldStateMovesIntoHistory(t *testing.T) {
	dir := t.TempDir()
	old := State{Projects: []*Project{{ID: "p1", Name: "shop"}}, NextNum: map[string]int{"p1": 60},
		Builds: testBuilds("p1", 60, time.Now().Add(-48*time.Hour))}
	for i := 0; i < 10; i++ {
		old.Audit = append(old.Audit, &Audit{Time: time.Now().Add(time.Duration(i-20) * time.Minute), User: "admin", Action: fmt.Sprintf("a%d", i)})
	}
	b, _ := json.Marshal(&old)
	os.WriteFile(filepath.Join(dir, "state.json"), b, 0o600)

	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n := liveCount(s, "p1"); n != LiveFinished {
		t.Fatalf("want %d builds in memory, got %d", LiveFinished, n)
	}
	if bs := s.Builds(BuildQuery{Project: "p1"}); len(bs) != 60 || bs[0].Number != 60 || bs[59].Number != 1 {
		t.Fatalf("whole history: %d builds", len(bs))
	}
	if bs := s.Builds(BuildQuery{Project: "p1", Limit: 40}); len(bs) != 40 || bs[39].Number != 21 {
		t.Fatalf("limit: %d", len(bs))
	}
	if _, ok := s.Build(old.Builds[0].ID); !ok {
		t.Fatal("an old build should be found in the history")
	}
	au := s.ListAudit(nil, 300)
	if len(au) != 10 || au[0].Action != "a9" {
		t.Fatalf("audit: %+v", au)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "state.json"))
	var now State
	json.Unmarshal(raw, &now)
	if len(now.Builds) != 0 || len(now.Audit) != 0 || len(now.Projects) != 1 {
		t.Fatalf("state.json still holds history: %d builds, %d audit", len(now.Builds), len(now.Audit))
	}
	if _, err := os.Stat(filepath.Join(dir, PreSQLiteFile)); err != nil {
		t.Fatal("the old state.json should be kept")
	}
	s.Close()

	// opening again neither loses nor doubles anything
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if n := len(s.Builds(BuildQuery{})); n != 60 {
		t.Fatalf("after reopen: %d builds", n)
	}
	if n := len(s.ListAudit(nil, 300)); n != 10 {
		t.Fatalf("after reopen: %d audit entries", n)
	}
}

func TestFlushKeepsMemorySmall(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	bs := testBuilds("p1", 40, time.Now().Add(-time.Hour))
	bs[39].Status, bs[39].Finished = "running", time.Time{}
	s.Update(func(st *State) { st.Builds = append(st.Builds, bs...) })
	s.Flush()
	if n := liveCount(s, "p1"); n != LiveFinished+1 {
		t.Fatalf("want %d finished + 1 running in memory, got %d", LiveFinished, n)
	}
	if _, ok := s.Build(bs[0].ID); !ok {
		t.Fatal("a build that left memory must stay in the history")
	}
	// a change to a live build reaches the history
	s.Update(func(st *State) {
		for _, b := range st.Builds {
			if b.ID == bs[39].ID {
				b.Status, b.Finished = "failed", time.Now()
			}
		}
	})
	s.Flush()
	if all := s.Builds(BuildQuery{Project: "p1"}); len(all) != 40 || all[0].Status != "failed" {
		t.Fatalf("history after change: %d builds, newest %s", len(all), all[0].Status)
	}
	if !s.DeployedCommit("p1", bs[0].Commit) || s.DeployedCommit("p1", fmt.Sprintf("%040x", 999)) {
		t.Fatal("DeployedCommit should look in the whole history")
	}
	if n := s.LastDeployNumber("p1", 10, bs[2].Commit); n != 3 {
		t.Fatalf("LastDeployNumber: %d", n)
	}
}

func TestRetainAndDelete(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Update(func(st *State) {
		st.Builds = append(st.Builds, testBuilds("p1", 70, time.Now().Add(-time.Hour))...)
		st.Builds = append(st.Builds, testBuilds("p2", 5, time.Now().Add(-time.Hour))...)
	})
	if gone := s.Retain("p1", 50); len(gone) != 20 {
		t.Fatalf("retain removed %d", len(gone))
	}
	if all := s.Builds(BuildQuery{Project: "p1"}); len(all) != 50 || all[49].Number != 21 {
		t.Fatalf("after retain: %d", len(all))
	}
	if gone := s.DeleteProjectBuilds("p1"); len(gone) != 50 {
		t.Fatalf("delete removed %d", len(gone))
	}
	if n := len(s.Builds(BuildQuery{})); n != 5 {
		t.Fatalf("other project's builds: %d", n)
	}
	if n := len(s.Builds(BuildQuery{Visible: map[string]bool{"p3": true}})); n != 0 {
		t.Fatalf("visible filter: %d", n)
	}
}

func TestExportKeepsBackupShape(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Update(func(st *State) { st.Builds = append(st.Builds, testBuilds("p1", 30, time.Now().Add(-time.Hour))...) })
	s.Flush()
	s.AddAudit(Audit{Time: time.Now(), User: "admin", Action: "project.create"})
	for _, history := range []bool{true, false} {
		b, err := s.Export(history)
		if err != nil {
			t.Fatal(err)
		}
		var st State
		json.Unmarshal(b, &st)
		want, wantAudit := 30, 1
		if !history {
			want, wantAudit = 0, 0
		}
		if len(st.Builds) != want || len(st.Audit) != wantAudit {
			t.Fatalf("history=%v: %d builds, %d audit", history, len(st.Builds), len(st.Audit))
		}
		if history && st.Builds[0].Number != 1 {
			t.Fatal("exported builds should be oldest first, as state.json held them")
		}
	}
	dst := filepath.Join(t.TempDir(), HistoryFile)
	if err := CopyHistory(dir, dst); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dst); err != nil || fi.Size() == 0 {
		t.Fatal("history copy missing")
	}
}
