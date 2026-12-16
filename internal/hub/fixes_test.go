package hub

import (
	"encoding/json"
	"net/http/httptest"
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

func TestPreflightPathAndEnv(t *testing.T) {
	x := newTH(t, Config{})
	a := x.session("admin")
	var local string
	x.h.db.View(func(s *store.State) { local = s.Servers[0].ID })
	stack := t.TempDir()
	os.MkdirAll(filepath.Join(stack, "deploy"), 0o755)
	os.WriteFile(filepath.Join(stack, "deploy", "docker-compose.prod.yml"), []byte("services: {}\n"), 0o644)
	envf := filepath.Join(t.TempDir(), "app.env")
	os.WriteFile(envf, []byte("A=1\n"), 0o644)
	body := map[string]any{"name": "p", "serverId": local, "source": map[string]any{"kind": "path", "path": stack}, "envFile": envf}
	rec := x.do("POST", "/api/projects/check", a, body)
	var out struct{ Checks []check }
	json.Unmarshal(rec.Body.Bytes(), &out)
	got := map[string]check{}
	for _, c := range out.Checks {
		got[c.ID] = c
	}
	if c := got["compose"]; c.Status != "fail" || c.Field != "path" || len(c.Choices) != 1 || !strings.HasSuffix(c.Choices[0], "deploy/docker-compose.prod.yml") {
		t.Fatalf("compose check: %+v", c)
	}
	// once pointed at the file, the env file is checked too
	body["source"] = map[string]any{"kind": "path", "path": filepath.Join(stack, "deploy", "docker-compose.prod.yml")}
	rec = x.do("POST", "/api/projects/check", a, body)
	json.Unmarshal(rec.Body.Bytes(), &out)
	for _, c := range out.Checks {
		got[c.ID] = c
	}
	if got["compose"].Status != "ok" || got["env"].Status != "ok" {
		t.Fatalf("checks: %+v", out.Checks)
	}
	if rec := x.do("POST", "/api/projects/check", x.session("operator"), body); rec.Code != 403 {
		t.Fatalf("operators must not probe the server's files: %d", rec.Code)
	}
}

func TestCheckoutDirValidation(t *testing.T) {
	for in, ok := range map[string]bool{"": true, " /srv/apps/blog/ ": true, "relative/dir": false, "/srv/../etc": false,
		"/": false, "/etc": false, "/opt": false, "/srv/app/.git": false} {
		d := in
		if err := validCheckoutDir(&d); (err == nil) != ok {
			t.Errorf("%q: err=%v", in, err)
		}
	}
	x := newTH(t, Config{})
	a := x.session("admin")
	var local string
	x.h.db.View(func(s *store.State) { local = s.Servers[0].ID })
	mk := func(name, dir string) *httptest.ResponseRecorder {
		return x.do("POST", "/api/projects", a, map[string]any{"name": name, "serverId": local,
			"source": map[string]any{"kind": "git", "repo": "https://example.com/o/r.git", "branch": "main", "checkoutDir": dir}})
	}
	if rec := mk("a", "/srv/apps/a/"); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	var saved string
	x.h.db.View(func(s *store.State) { saved = s.Projects[0].Source.CheckoutDir })
	if saved != "/srv/apps/a" {
		t.Fatalf("stored %q", saved)
	}
	for _, d := range []string{"/srv/apps/a", "/srv/apps/a/sub", "/srv/apps"} {
		if rec := mk("b", d); rec.Code != 400 || !strings.Contains(rec.Body.String(), "overlaps") {
			t.Fatalf("%s: overlapping folder accepted: %d %s", d, rec.Code, rec.Body)
		}
	}
	if rec := mk("b", ""); rec.Code != 200 {
		t.Fatalf("default folder: %d %s", rec.Code, rec.Body)
	}
}

func TestRequiredFilesValidation(t *testing.T) {
	ok := []store.File{{Src: " /etc/app/sa.json ", Dest: ""}, {Src: "/etc/app/key.pem", Dest: "./certs//key.pem"}}
	if err := validFiles(ok); err != nil {
		t.Fatal(err)
	}
	if ok[0].Src != "/etc/app/sa.json" || ok[0].Dest != "sa.json" || ok[1].Dest != "certs/key.pem" {
		t.Fatalf("cleaned: %+v", ok)
	}
	for _, f := range []store.File{{Src: "rel/key.pem"}, {Src: "/etc/../key.pem"}, {Src: "/k", Dest: "/abs"},
		{Src: "/k", Dest: "../up"}, {Src: "/k", Dest: ".git/x"}, {Src: "/k", Dest: ".env"}, {Src: "/etc/"}} {
		if err := validFiles([]store.File{f}); err == nil {
			t.Errorf("%+v accepted", f)
		}
	}
	if err := validFiles([]store.File{{Src: "/a/k.pem"}, {Src: "/b/k.pem"}}); err == nil {
		t.Error("two files to one destination accepted")
	}
}
