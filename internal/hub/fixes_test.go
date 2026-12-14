package hub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RamizMohammad/dockup/internal/store"
)

func TestSecretParamsSealedAndMasked(t *testing.T) {
	x := newTH(t, Config{})
	sv := &store.Server{ID: store.NewID(), Name: "offline"} // keeps the build queued
	x.h.db.Update(func(s *store.State) {
		s.Servers = append(s.Servers, sv)
		s.Projects = append(s.Projects, &store.Project{ID: "p1", Name: "p", ServerID: sv.ID, Source: store.Source{Kind: "path", Path: "/x"},
			Params: []store.Param{{Name: "DB_PASSWORD", Secret: true}, {Name: "TAG", Default: "latest"}}})
	})
	op, v := x.session("operator"), x.session("viewer")
	rec := x.do("POST", "/api/projects/p1/builds", op, map[string]any{"params": map[string]string{"DB_PASSWORD": "hunter2-very-secret", "TAG": "v2"}})
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "hunter2") || strings.Contains(rec.Body.String(), "secretEnc") {
		t.Fatalf("trigger: %d %s", rec.Code, rec.Body.String())
	}
	var b store.Build
	x.h.db.View(func(s *store.State) { b = *s.Builds[0] })
	for _, path := range []string{"/api/builds/" + b.ID, "/api/builds", "/api/dashboard"} {
		body := x.do("GET", path, v, nil).Body.String()
		if strings.Contains(body, "hunter2") || strings.Contains(body, b.SecretEnc) {
			t.Fatalf("%s leaks the secret parameter: %s", path, body)
		}
		if path == "/api/builds/"+b.ID && !strings.Contains(body, `"TAG":"v2"`) {
			t.Fatalf("plain parameters should stay visible: %s", body)
		}
	}
	x.h.db.Flush()
	raw, _ := os.ReadFile(filepath.Join(x.dir, "state.json"))
	if strings.Contains(string(raw), "hunter2") {
		t.Fatal("state.json holds the secret parameter in clear text")
	}
	// the runner still receives the real value
	var p store.Project
	x.h.db.View(func(s *store.State) { p = *s.Projects[0] })
	j, err := x.h.jobFor(b, p)
	if err != nil || j.Params["DB_PASSWORD"] != "hunter2-very-secret" || j.Params["TAG"] != "v2" {
		t.Fatalf("job params: %v %v", j.Params, err)
	}
	if b.Params["DB_PASSWORD"] != "****" {
		t.Fatal("jobFor must not write the secret back into the stored build")
	}
}

func TestBadSecretKeyFileIsNeverReplaced(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "secret.key")
	os.WriteFile(p, []byte("0123456789abcdef0123456789abcdef\n"), 0o600) // 33 bytes: hex + newline
	if _, err := store.Open(dir); err == nil {
		t.Fatal("a malformed key file must stop start-up")
	}
	if b, _ := os.ReadFile(p); len(b) != 33 {
		t.Fatal("the existing key file was overwritten")
	}
}

func TestPendingInviteDoesNotCountAsAdmin(t *testing.T) {
	x := newTH(t, Config{})
	a := x.session("admin")
	var me string
	x.h.db.Update(func(s *store.State) {
		me = s.Users[0].ID
		s.Users = append(s.Users, &store.User{ID: store.NewID(), Login: "invited", Email: "i@example.com", Role: "admin"}) // never signed in
	})
	if rec := x.do("PUT", "/api/users/"+me, a, map[string]string{"role": "viewer"}); rec.Code != 400 {
		t.Fatalf("the only admin who can sign in was demoted: %d", rec.Code)
	}
}

func TestReservedParamNames(t *testing.T) {
	x := newTH(t, Config{})
	a := x.session("admin")
	var local string
	x.h.db.View(func(s *store.State) { local = s.Servers[0].ID })
	for _, n := range []string{"LD_PRELOAD", "PATH", "GIT_SSH_COMMAND", "DOCKER_HOST", "BASH_ENV", "DOCKUP_SECRET_KEY", "ld_preload"} {
		rec := x.do("POST", "/api/projects", a, map[string]any{"name": "p-" + n, "serverId": local,
			"source": map[string]any{"kind": "path", "path": "/x"}, "params": []map[string]string{{"name": n}}})
		if rec.Code != 400 {
			t.Errorf("parameter %s accepted", n)
		}
	}
	rec := x.do("POST", "/api/projects", a, map[string]any{"name": "ok", "serverId": local,
		"source": map[string]any{"kind": "path", "path": "/x"}, "params": []map[string]string{{"name": "IMAGE_TAG"}}})
	if rec.Code != 200 {
		t.Fatalf("ordinary parameter refused: %d %s", rec.Code, rec.Body.String())
	}
}

func TestTokenNeverOverPlainHTTP(t *testing.T) {
	x := newTH(t, Config{})
	a := x.session("admin")
	var local string
	x.h.db.View(func(s *store.State) { local = s.Servers[0].ID })
	rec := x.do("POST", "/api/projects", a, map[string]any{"name": "p", "serverId": local,
		"source": map[string]any{"kind": "git", "repo": "http://git.example.com/a/b.git", "credentialId": "c1"}})
	if rec.Code != 400 {
		t.Fatalf("http repo with a credential accepted: %d", rec.Code)
	}
}

func TestOAuthStateBounded(t *testing.T) {
	x := newTH(t, Config{OAuth: map[string]*OAuthProvider{"github": {ID: "github", AuthURL: "https://github.com/login/oauth/authorize"}}})
	codes := map[int]int{}
	for i := 0; i < 70; i++ {
		codes[x.do("GET", "/auth/github/login", "", nil).Code]++
	}
	if codes[429] == 0 || len(x.h.oauthSt) > 60 {
		t.Fatalf("sign-in starts are not limited: %v, %d pending", codes, len(x.h.oauthSt))
	}
}
