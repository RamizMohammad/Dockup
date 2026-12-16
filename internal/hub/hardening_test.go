package hub

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

func localServer(x *th) string {
	var id string
	x.h.db.View(func(s *store.State) {
		for _, sv := range s.Servers {
			if sv.Local {
				id = sv.ID
			}
		}
	})
	return id
}

func pathProject(name, server string) map[string]any {
	return map[string]any{"name": name, "serverId": server, "source": map[string]any{"kind": "path", "path": "/opt/stacks/" + name}}
}

// Two names that map to one compose project would share containers: a deploy
// of one (--remove-orphans) would remove the other's.
func TestComposeNameCollisionRejected(t *testing.T) {
	x := newTH(t, Config{})
	a, sv := x.session("admin"), localServer(x)
	if rec := x.do("POST", "/api/projects", a, pathProject("My App", sv)); rec.Code != 200 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	rec := x.do("POST", "/api/projects", a, pathProject("my.app", sv))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "compose name") {
		t.Fatalf("a clashing compose name was accepted: %d %s", rec.Code, rec.Body.String())
	}
	var n int
	x.h.db.View(func(s *store.State) { n = len(s.Projects) })
	if n != 1 {
		t.Fatalf("a rejected project was still stored: %d projects", n)
	}
}

// Renaming keeps the compose project name, so the running stack is not orphaned.
func TestRenameKeepsStack(t *testing.T) {
	x := newTH(t, Config{})
	a, sv := x.session("admin"), localServer(x)
	// a project saved before Stack existed
	x.h.db.Update(func(s *store.State) {
		s.Projects = append(s.Projects, &store.Project{ID: "old0000000000000", Name: "Billing API", ServerID: sv,
			Source: store.Source{Kind: "path", Path: "/opt/stacks/billing"}})
	})
	if rec := x.do("PUT", "/api/projects/old0000000000000", a, pathProject("Payments", sv)); rec.Code != 200 {
		t.Fatalf("rename: %d %s", rec.Code, rec.Body.String())
	}
	var p store.Project
	x.h.db.View(func(s *store.State) { p = *s.Projects[0] })
	if p.Name != "Payments" || p.StackName(runner.ComposeName) != "billing-api" {
		t.Fatalf("rename changed the compose name: name=%q stack=%q", p.Name, p.StackName(runner.ComposeName))
	}
	j, err := x.h.jobFor(store.Build{ID: store.NewID(), Action: "deploy"}, p)
	if err != nil || j.ComposeProject != "billing-api" {
		t.Fatalf("job compose project %q (%v)", j.ComposeProject, err)
	}
	// and the freed-up name is still taken on this server
	if rec := x.do("POST", "/api/projects", a, pathProject("billing api", sv)); rec.Code != 400 {
		t.Fatalf("a new project reused a live compose name: %d", rec.Code)
	}
}

func TestRollbackOnlyToDeployedCommits(t *testing.T) {
	x := newTH(t, Config{})
	op := x.session("operator")
	good, other := strings.Repeat("a", 40), strings.Repeat("b", 40)
	sv := &store.Server{ID: store.NewID(), Name: "offline"} // keeps builds queued
	x.h.db.Update(func(s *store.State) {
		s.Servers = append(s.Servers, sv)
		s.Projects = append(s.Projects, &store.Project{ID: "p1", Name: "p", ServerID: sv.ID, Source: store.Source{Kind: "git", Repo: "https://example.com/r.git", Branch: "main"}})
		s.Builds = append(s.Builds,
			&store.Build{ID: store.NewID(), ProjectID: "p1", Number: 1, Action: "deploy", Status: "success", Commit: good},
			&store.Build{ID: store.NewID(), ProjectID: "p1", Number: 2, Action: "deploy", Status: "failed", Commit: other})
	})
	for _, c := range []string{other, strings.Repeat("c", 40), good[:7], "main", "HEAD~1"} {
		if rec := x.do("POST", "/api/projects/p1/builds", op, map[string]string{"action": "rollback", "commit": c}); rec.Code != 400 {
			t.Fatalf("rollback to %q accepted: %d", c, rec.Code)
		}
	}
	if rec := x.do("POST", "/api/projects/p1/builds", op, map[string]string{"action": "deploy", "commit": other}); rec.Code != 400 {
		t.Fatal("a pinned deploy of a never-deployed commit was accepted")
	}
	if rec := x.do("POST", "/api/projects/p1/builds", op, map[string]string{"action": "rollback", "commit": strings.ToUpper(good)}); rec.Code != 200 {
		t.Fatalf("rollback to a deployed commit refused: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPlaintextRepoRejected(t *testing.T) {
	x := newTH(t, Config{})
	a, sv := x.session("admin"), localServer(x)
	for _, repo := range []string{"http://git.example.com/r.git", "git://git.example.com/r.git", "HTTP://git.example.com/r.git"} {
		rec := x.do("POST", "/api/projects", a, map[string]any{"name": "r", "serverId": sv, "source": map[string]any{"kind": "git", "repo": repo}})
		if rec.Code != 400 {
			t.Fatalf("%s accepted: %d", repo, rec.Code)
		}
	}
	t.Setenv("DOCKUP_ALLOW_INSECURE", "1")
	rec := x.do("POST", "/api/projects", a, map[string]any{"name": "r", "serverId": sv, "source": map[string]any{"kind": "git", "repo": "http://git.lan/r.git"}})
	if rec.Code != 200 {
		t.Fatalf("DOCKUP_ALLOW_INSECURE=1 should allow it: %d %s", rec.Code, rec.Body.String())
	}
}

func TestWebhookUnknownProject(t *testing.T) {
	x := newTH(t, Config{})
	if rec := x.do("POST", "/hooks/0000000000000000?token=x", "", map[string]string{"ref": "refs/heads/main"}); rec.Code != 401 {
		t.Fatalf("unknown project: %d", rec.Code)
	}
}

// A cross-site form cannot set X-Dockup, so it cannot sign a visitor in to an
// attacker's account or out of their own.
func TestSignInEndpointsNeedHeader(t *testing.T) {
	x := newTH(t, Config{AdminUser: "admin", AdminPass: "admin-password-1"})
	for _, path := range []string{"/api/login", "/api/logout", "/api/setup"} {
		req := httptest.NewRequest("POST", path, strings.NewReader(`{"login":"admin","password":"admin-password-1"}`))
		req.Header.Set("Content-Type", "text/plain") // what a cross-site form can send
		rec := httptest.NewRecorder()
		x.h.secureHeaders(x.mux).ServeHTTP(rec, req)
		if rec.Code != 403 || rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s without X-Dockup: %d", path, rec.Code)
		}
	}
	if rec := x.do("POST", "/api/login", "", map[string]string{"login": "admin", "password": "admin-password-1"}); rec.Code != 200 {
		t.Fatalf("login from the app: %d", rec.Code)
	}
}

func TestInviteLimitedToProvider(t *testing.T) {
	x := newTH(t, Config{OAuth: map[string]*OAuthProvider{"google": {ID: "google"}, "oidc": {ID: "oidc"}}})
	a := x.session("admin")
	if rec := x.do("POST", "/api/users", a, map[string]string{"email": "ana@example.com", "role": "operator", "provider": "nope"}); rec.Code != 400 {
		t.Fatalf("unknown provider accepted: %d", rec.Code)
	}
	if rec := x.do("POST", "/api/users", a, map[string]string{"email": "ana@example.com", "role": "operator", "provider": "google"}); rec.Code != 200 {
		t.Fatalf("invite: %d %s", rec.Code, rec.Body.String())
	}
	prof := &oauthProfile{Sub: "x1", Email: "ana@example.com", Verified: true}
	if u, _ := x.h.resolveOAuthUser("oidc", prof); u != nil {
		t.Fatal("an invite limited to Google was claimed through OIDC")
	}
	u, _ := x.h.resolveOAuthUser("google", prof)
	if u == nil || u.Role != "operator" || u.Provider != "google" || u.InviteVia != "" {
		t.Fatalf("google could not claim its invite: %+v", u)
	}
}

func TestStartupWarnings(t *testing.T) {
	for url, want := range map[string]string{"": "DOCKUP_URL is not set", "http://deploy.lan": "plain http", "https://deploy.example.com": ""} {
		x := newTH(t, Config{PublicURL: url})
		got := strings.Join(x.h.startupWarnings(), " ")
		if (want == "" && got != "") || !strings.Contains(got, want) {
			t.Fatalf("%q: %q", url, got)
		}
	}
}

func TestGitHubHookNeedsSignatureFirst(t *testing.T) {
	x, _ := githubTH(t)
	connect(t, x, x.session("admin"))
	if rec := x.do("POST", "/hooks/github", "", map[string]string{"ref": "refs/heads/main"}, "X-GitHub-Event", "push"); rec.Code != 401 {
		t.Fatalf("unsigned delivery: %d", rec.Code)
	}
}
