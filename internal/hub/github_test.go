package hub

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// fakeGitHub is just enough of api.github.com for the app flow. It checks
// that app calls carry a JWT signed with the app's real key.
type fakeGitHub struct {
	t      *testing.T
	key    *rsa.PrivateKey
	srv    *httptest.Server
	mu     sync.Mutex
	minted []map[string]any // access-token request bodies
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeGitHub{t: t, key: k}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeGitHub) pem() string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(f.key)}))
}

// verifyJWT checks the RS256 signature and the claims GitHub requires.
func (f *fakeGitHub) verifyJWT(auth string) bool {
	parts := strings.Split(strings.TrimPrefix(auth, "Bearer "), ".")
	if len(parts) != 3 {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(&f.key.PublicKey, crypto.SHA256, sum[:], sig) != nil {
		return false
	}
	raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var c struct {
		Iat, Exp int64
		Iss      string
	}
	json.Unmarshal(raw, &c)
	now := time.Now().Unix()
	return c.Iss == "Iv1.client" && c.Iat <= now && c.Exp > now && c.Exp-c.Iat <= 600
}

func (f *fakeGitHub) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == "POST" && r.URL.Path == "/app-manifests/good-code/conversions":
		json.NewEncoder(w).Encode(map[string]any{"id": 42, "slug": "dockup-test", "name": "Dockup test", "html_url": "https://github.com/apps/dockup-test",
			"client_id": "Iv1.client", "client_secret": "client-secret-value", "webhook_secret": "hook-secret", "pem": f.pem(),
			"owner": map[string]string{"login": "acme"}})
	case strings.HasPrefix(r.URL.Path, "/app/"):
		if !f.verifyJWT(r.Header.Get("Authorization")) {
			w.WriteHeader(401)
			w.Write([]byte(`{"message":"bad jwt"}`))
			return
		}
		switch {
		case r.URL.Path == "/app/installations":
			w.Write([]byte(`[{"id":7,"account":{"login":"acme","type":"Organization"},"repository_selection":"selected","html_url":"https://github.com/organizations/acme/settings/installations/7"}]`))
		case r.URL.Path == "/app/installations/7":
			w.Write([]byte(`{"id":7,"account":{"login":"acme","type":"Organization"}}`))
		case r.URL.Path == "/app/installations/8":
			w.Write([]byte(`{"id":8,"account":{"login":"someone-else","type":"User"}}`))
		case r.URL.Path == "/app/installations/7/access_tokens":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.minted = append(f.minted, body)
			f.mu.Unlock()
			w.Write([]byte(`{"token":"ghs_installation_token","expires_at":"2030-01-01T00:00:00Z"}`))
		default:
			w.WriteHeader(404)
		}
	case r.URL.Path == "/installation/repositories":
		if r.Header.Get("Authorization") != "token ghs_installation_token" {
			w.WriteHeader(401)
			return
		}
		w.Write([]byte(`{"total_count":1,"repositories":[{"full_name":"acme/shop","clone_url":"https://github.com/acme/shop.git","default_branch":"main","private":true}]}`))
	default:
		w.WriteHeader(404)
	}
}

func githubTH(t *testing.T) (*th, *fakeGitHub) {
	x := newTH(t, Config{PublicURL: "https://deploy.example.com"})
	f := newFakeGitHub(t)
	x.h.ghAPI = f.srv.URL
	return x, f
}

// connect runs the manifest flow end to end as the admin with cookie a.
func connect(t *testing.T, x *th, a string) {
	t.Helper()
	rec := x.do("POST", "/api/github/manifest", a, map[string]string{"org": "acme"})
	if rec.Code != 200 {
		t.Fatalf("manifest: %d %s", rec.Code, rec.Body.String())
	}
	var m struct{ Action, Manifest string }
	json.Unmarshal(rec.Body.Bytes(), &m)
	if !strings.HasPrefix(m.Action, "https://github.com/organizations/acme/settings/apps/new?state=") {
		t.Fatalf("action: %s", m.Action)
	}
	var man map[string]any
	json.Unmarshal([]byte(m.Manifest), &man)
	if man["redirect_url"] != "https://deploy.example.com/github/manifest/callback" || man["public"] != false {
		t.Fatalf("manifest: %v", man)
	}
	u, _ := url.Parse(m.Action)
	rec = x.do("GET", "/github/manifest/callback?code=good-code&state="+u.Query().Get("state"), a, nil)
	if rec.Code != 302 || rec.Header().Get("Location") != "https://github.com/apps/dockup-test/installations/new" {
		t.Fatalf("callback: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestGitHubManifestFlowSealsSecrets(t *testing.T) {
	x, f := githubTH(t)
	a := x.session("admin")
	connect(t, x, a)
	x.h.db.Flush()
	raw, _ := os.ReadFile(filepath.Join(x.dir, "state.json"))
	for _, secret := range []string{"client-secret-value", "hook-secret", "PRIVATE KEY", f.pem()[40:80]} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("state.json holds %q in clear text", secret)
		}
	}
	if a := x.h.ghApp(); a == nil || a.privateKey != f.pem() || a.clientSecret != "client-secret-value" {
		t.Fatal("app secrets do not round-trip")
	}
	// GitHub sign-in appears without any environment configuration
	rec := x.do("GET", "/api/boot", "", nil)
	if !strings.Contains(rec.Body.String(), `"id":"github"`) {
		t.Fatalf("github sign-in missing: %s", rec.Body.String())
	}
	// status lists installations (proves the JWT verifies) and never leaks secrets
	rec = x.do("GET", "/api/github", a, nil)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"account":"acme"`) || strings.Contains(body, "client-secret-value") || strings.Contains(body, "PRIVATE") {
		t.Fatalf("status: %d %s", rec.Code, body)
	}
	if rec := x.do("GET", "/api/github/installations/7/repos", a, nil); !strings.Contains(rec.Body.String(), "acme/shop") {
		t.Fatalf("repos: %s", rec.Body.String())
	}
	// a second app cannot replace the first
	if rec := x.do("POST", "/api/github/manifest", a, map[string]string{}); rec.Code != 409 {
		t.Fatalf("second app: %d", rec.Code)
	}
}

func TestGitHubCallbackNeedsItsOwnState(t *testing.T) {
	x, _ := githubTH(t)
	a, other := x.session("admin"), x.session("admin")
	rec := x.do("POST", "/api/github/manifest", a, map[string]string{})
	var m struct{ Action string }
	json.Unmarshal(rec.Body.Bytes(), &m)
	u, _ := url.Parse(m.Action)
	st := u.Query().Get("state")
	// another admin (or a forged link) cannot complete someone else's setup
	if rec := x.do("GET", "/github/manifest/callback?code=good-code&state="+st, other, nil); !strings.Contains(rec.Header().Get("Location"), "github_error") {
		t.Fatalf("foreign state accepted: %s", rec.Header().Get("Location"))
	}
	if x.h.ghApp() != nil {
		t.Fatal("app connected from a foreign state")
	}
	// viewers cannot start one
	if rec := x.do("POST", "/api/github/manifest", x.session("viewer"), map[string]string{}); rec.Code != 403 {
		t.Fatalf("viewer: %d", rec.Code)
	}
}

func TestGitHubProjectBuildAndPushHook(t *testing.T) {
	x, f := githubTH(t)
	a := x.session("admin")
	connect(t, x, a)
	// an offline agent: builds stay queued, so nothing really clones
	local := store.NewID()
	x.h.db.Update(func(s *store.State) { s.Servers = append(s.Servers, &store.Server{ID: local, Name: "offline"}) })
	// a non-GitHub URL is refused with the app
	rec := x.do("POST", "/api/projects", a, map[string]any{"name": "bad", "serverId": local,
		"source": map[string]any{"kind": "git", "repo": "https://gitlab.com/acme/shop.git", "installation": 7}})
	if rec.Code != 400 {
		t.Fatalf("gitlab repo with app: %d", rec.Code)
	}
	// an installation on another account is refused
	rec = x.do("POST", "/api/projects", a, map[string]any{"name": "shop", "serverId": local,
		"source": map[string]any{"kind": "git", "repo": "https://github.com/acme/shop", "branch": "main", "installation": 8}})
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "someone-else") {
		t.Fatalf("installation of another account accepted: %d %s", rec.Code, rec.Body.String())
	}
	rec = x.do("POST", "/api/projects", a, map[string]any{"name": "shop", "serverId": local,
		"source": map[string]any{"kind": "git", "repo": "https://github.com/acme/shop", "branch": "main", "installation": 7, "credentialId": "x"}})
	if rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	var p store.Project
	x.h.db.View(func(s *store.State) { p = *s.Projects[0] })
	if p.Source.Repo != "https://github.com/acme/shop.git" || p.Source.CredentialID != "" {
		t.Fatalf("source not normalised: %+v", p.Source)
	}
	// a build gets a fresh token scoped to this one repository, read-only
	j, err := x.h.jobFor(store.Build{ID: store.NewID(), Action: "deploy"}, p)
	if err != nil || j.GitToken != "ghs_installation_token" {
		t.Fatalf("job token: %q %v", j.GitToken, err)
	}
	f.mu.Lock()
	last := f.minted[len(f.minted)-1]
	f.mu.Unlock()
	if repos, _ := last["repositories"].([]any); len(repos) != 1 || repos[0] != "shop" {
		t.Fatalf("token not scoped to the repository: %v", last)
	}
	if perms, _ := last["permissions"].(map[string]any); perms["contents"] != "read" || len(perms) != 2 {
		t.Fatalf("token permissions: %v", last)
	}

	hook := func(event, secret string, payload any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(payload)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(b)
		req := httptest.NewRequest("POST", "/hooks/github", strings.NewReader(string(b)))
		req.Header.Set("X-GitHub-Event", event)
		req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		rr := httptest.NewRecorder()
		x.mux.ServeHTTP(rr, req)
		return rr
	}
	push := func(ref string, inst int) map[string]any {
		return map[string]any{"ref": ref, "repository": map[string]string{"full_name": "acme/shop"}, "installation": map[string]int{"id": inst}}
	}
	if rr := hook("push", "wrong", push("refs/heads/main", 7)); rr.Code != 401 {
		t.Fatalf("unsigned delivery accepted: %d", rr.Code)
	}
	queued := func() int {
		n := 0
		x.h.db.View(func(s *store.State) { n = len(s.Builds) })
		return n
	}
	hook("push", "hook-secret", push("refs/heads/dev", 7))  // other branch
	hook("push", "hook-secret", push("refs/heads/main", 8)) // other installation
	if n := queued(); n != 0 {
		t.Fatalf("unrelated pushes queued %d builds", n)
	}
	if rr := hook("push", "hook-secret", push("refs/heads/main", 7)); rr.Code != 200 || queued() != 1 {
		t.Fatalf("push did not deploy: %d %s", rr.Code, rr.Body.String())
	}
	// disconnecting is refused while projects depend on it
	if rec := x.do("DELETE", "/api/github", a, nil); rec.Code != 400 {
		t.Fatalf("disconnect in use: %d", rec.Code)
	}
}
