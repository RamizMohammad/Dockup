package hub

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

func signInTH(t *testing.T) *th {
	return newTH(t, Config{OAuth: map[string]*OAuthProvider{
		"google": {ID: "google", Label: "Google", Kind: "google"},
		"oidc":   {ID: "oidc", Label: "Corporate SSO", Kind: "oidc"},
	}})
}

func addUser(x *th, u *store.User) string {
	u.ID = store.NewID()
	x.h.db.Update(func(s *store.State) { s.Users = append(s.Users, u) })
	return u.ID
}

func getUser(x *th, id string) store.User {
	var out store.User
	x.h.db.View(func(s *store.State) {
		for _, u := range s.Users {
			if u.ID == id {
				out = *u
			}
		}
	})
	return out
}

func login(x *th, user, pw string) int {
	r := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"login":"`+user+`","password":"`+pw+`"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Dockup", "1")
	w := httptest.NewRecorder()
	x.mux.ServeHTTP(w, r)
	return w.Code
}

// A password admin who is given Google as a second method keeps the password
// and gets Google linked on the first Google sign-in with the same verified
// email: no second account, no re-onboarding.
func TestPasswordUserGainsGoogle(t *testing.T) {
	x := signInTH(t)
	id := addUser(x, &store.User{Login: "ramiz", Email: "r@example.com", Role: "admin", Provider: "local", PassHash: hashPassword("password-123"),
		Methods: []string{"password", "google"}})
	u, why := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-1", Email: "r@example.com", Verified: true})
	if u == nil || u.ID != id {
		t.Fatalf("google sign-in should link to the existing account: %v %q", u, why)
	}
	if again, _ := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-1", Email: "other@example.com", Verified: true}); again == nil || again.ID != id {
		t.Fatal("the linked identity should keep signing in, whatever the email says now")
	}
	if got := getUser(x, id); got.Identity("google") != "g-1" || got.Provider != "local" {
		t.Fatalf("identity not linked beside the password: %+v", got)
	}
	if c := login(x, "ramiz", "password-123"); c != 200 {
		t.Fatalf("password sign-in should still work: %d", c)
	}
	var n int
	x.h.db.View(func(s *store.State) { n = len(s.Users) })
	if n != 1 {
		t.Fatalf("a second account was created: %d users", n)
	}
}

// Without the admin allowing it, an email match never links a provider to an
// existing password account.
func TestNoLinkUnlessAllowed(t *testing.T) {
	x := signInTH(t)
	addUser(x, &store.User{Login: "ramiz", Email: "r@example.com", Role: "admin", Provider: "local", PassHash: hashPassword("password-123")})
	if u, _ := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-1", Email: "r@example.com", Verified: true}); u != nil {
		t.Fatal("google was linked to a password-only account")
	}
	if u, _ := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-2", Email: "r@example.com", Verified: false}); u != nil {
		t.Fatal("an unverified email must never link")
	}
}

func TestTurnedOffMethodIsRefused(t *testing.T) {
	x := signInTH(t)
	id := addUser(x, &store.User{Login: "ana", Email: "a@example.com", Role: "viewer", Provider: "google", ExtID: "g-9", PassHash: hashPassword("password-123"),
		Methods: []string{"password"}})
	u, why := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-9", Email: "a@example.com", Verified: true})
	if u != nil || !strings.Contains(why, "turned off") {
		t.Fatalf("a turned-off method signed in: %v %q", u, why)
	}
	// and a session that came from it ends
	tok := store.NewSecret(16)
	x.h.db.Update(func(s *store.State) {
		s.Sessions = append(s.Sessions, &store.Session{ID: store.NewID(), Token: store.Hash(tok), UserID: id, Method: "google", Expires: time.Now().Add(time.Hour)})
	})
	if rec := x.do("GET", "/api/me", tok, nil); rec.Code != 401 {
		t.Fatalf("a session from a turned-off method still works: %d", rec.Code)
	}
	if c := login(x, "ana", "password-123"); c != 200 {
		t.Fatalf("the allowed method should work: %d", c)
	}
}

func TestPasswordNotAllowedRefused(t *testing.T) {
	x := signInTH(t)
	addUser(x, &store.User{Login: "bo", Email: "b@example.com", Role: "viewer", Provider: "local", PassHash: hashPassword("password-123"), Methods: []string{"google"}})
	if c := login(x, "bo", "password-123"); c != 401 {
		t.Fatalf("password sign-in worked although it is turned off: %d", c)
	}
}

func TestUpdateSignInMethods(t *testing.T) {
	x := signInTH(t)
	a := x.session("admin")
	id := addUser(x, &store.User{Login: "cy", Email: "c@example.com", Role: "viewer", Provider: "google", ExtID: "g-3"})
	put := func(body map[string]any) int { return x.do("PUT", "/api/users/"+id, a, body).Code }
	if c := put(map[string]any{"methods": []string{}}); c != 400 {
		t.Fatalf("no sign-in method at all was accepted: %d", c)
	}
	if c := put(map[string]any{"methods": []string{"github"}}); c != 400 {
		t.Fatalf("an unconfigured provider was accepted: %d", c)
	}
	if c := put(map[string]any{"methods": []string{"google", "password"}}); c != 400 {
		t.Fatalf("password turned on without a password: %d", c)
	}
	if c := put(map[string]any{"methods": []string{"google", "password"}, "password": "password-456"}); c != 200 {
		t.Fatalf("password + google: %d", c)
	}
	if c := login(x, "cy", "password-456"); c != 200 {
		t.Fatalf("new password sign-in: %d", c)
	}
	if c := put(map[string]any{"unlink": "google"}); c != 200 {
		t.Fatalf("unlink: %d", c)
	}
	if got := getUser(x, id); got.Identity("google") != "" || !got.Allows("google") {
		t.Fatalf("unlink should forget the identity and keep the method: %+v", got)
	}
}

func TestCannotLockOutLastAdmin(t *testing.T) {
	x := signInTH(t)
	var me string
	tok := store.NewSecret(16)
	x.h.db.Update(func(s *store.State) {
		me = store.NewID()
		s.Users = append(s.Users, &store.User{ID: me, Login: "root", Email: "root@example.com", Role: "admin", Provider: "local", PassHash: hashPassword("password-123")})
		s.Sessions = append(s.Sessions, &store.Session{ID: store.NewID(), Token: store.Hash(tok), UserID: me, Expires: time.Now().Add(time.Hour)})
	})
	// google is allowed but not linked yet: the admin could not sign in
	if rec := x.do("PUT", "/api/users/"+me, tok, map[string]any{"methods": []string{"google"}}); rec.Code != 400 {
		t.Fatalf("the only admin lost every working sign-in: %d", rec.Code)
	}
	if rec := x.do("PUT", "/api/users/"+me, tok, map[string]any{"methods": []string{"password", "google"}}); rec.Code != 200 {
		t.Fatalf("adding google beside the password: %d", rec.Code)
	}
}

func TestCreateUserWithMethods(t *testing.T) {
	x := signInTH(t)
	a := x.session("admin")
	if rec := x.do("POST", "/api/users", a, map[string]any{"login": "dee", "email": "d@example.com", "role": "operator", "password": "password-789", "methods": []string{"password", "google"}}); rec.Code != 200 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	if c := login(x, "dee", "password-789"); c != 200 {
		t.Fatalf("password: %d", c)
	}
	if u, _ := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-d", Email: "d@example.com", Verified: true}); u == nil {
		t.Fatal("google should link on first sign-in")
	}
	if u, _ := x.h.resolveOAuthUser("oidc", &oauthProfile{Sub: "o-d", Email: "d@example.com", Verified: true}); u != nil {
		t.Fatal("a provider that was not chosen linked")
	}
	if rec := x.do("POST", "/api/users", a, map[string]any{"login": "eve", "role": "viewer", "methods": []string{"google"}}); rec.Code != 400 {
		t.Fatalf("provider sign-in without an email: %d", rec.Code)
	}
}

func TestLinkFromAccount(t *testing.T) {
	x := signInTH(t)
	g := x.h.provider("google")
	link := func(tok, uid, sub string) string {
		r := httptest.NewRequest("GET", "/auth/google/callback", nil)
		r.Header.Set("Cookie", cookieName+"="+tok)
		w := httptest.NewRecorder()
		x.h.linkIdentity(w, r, g, &oauthProfile{Sub: sub, Email: "someone@else.com"}, uid)
		return w.Header().Get("Location")
	}
	mk := func(login string, methods []string) (string, string) {
		tok := store.NewSecret(16)
		id := addUser(x, &store.User{Login: login, Role: "viewer", Provider: "local", PassHash: "x", Methods: methods})
		x.h.db.Update(func(s *store.State) {
			s.Sessions = append(s.Sessions, &store.Session{ID: store.NewID(), Token: store.Hash(tok), UserID: id, Expires: time.Now().Add(time.Hour)})
		})
		return id, tok
	}
	aid, atok := mk("a1", []string{"password", "google"})
	bid, btok := mk("b1", []string{"password"})
	if loc := link(btok, bid, "g-b"); !strings.Contains(loc, "link_error") {
		t.Fatalf("linked a method the admin did not allow: %s", loc)
	}
	if loc := link(atok, aid, "g-a"); !strings.Contains(loc, "linked=google") {
		t.Fatalf("link: %s", loc)
	}
	if loc := link(btok, aid, "g-x"); !strings.Contains(loc, "link_error") {
		t.Fatalf("another user's session finished the link: %s", loc)
	}
	_, ctok := mk("c1", []string{"password", "google"})
	cid := ""
	x.h.db.View(func(s *store.State) {
		for _, u := range s.Users {
			if u.Login == "c1" {
				cid = u.ID
			}
		}
	})
	if loc := link(ctok, cid, "g-a"); !strings.Contains(loc, "already+linked") {
		t.Fatalf("one Google account linked to two users: %s", loc)
	}
	if u, _ := x.h.resolveOAuthUser("google", &oauthProfile{Sub: "g-a"}); u == nil || u.ID != aid {
		t.Fatal("the linked identity should sign in")
	}
}
