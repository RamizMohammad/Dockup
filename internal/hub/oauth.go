package hub

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/store"
)

// OAuthProvider is a standard authorization-code (+PKCE) provider.
type OAuthProvider struct {
	ID, Label              string
	ClientID, ClientSecret string
	AuthURL, TokenURL      string
	UserURL, EmailsURL     string
	Scopes                 string
	Kind                   string // github | google | oidc
}

type oauthState struct {
	provider, verifier string
	exp                time.Time
	linkUser           string // set when a signed-in user links this provider to their account
}

// OAuthFromEnv builds providers from DOCKUP_* environment variables.
func OAuthFromEnv() map[string]*OAuthProvider {
	out := map[string]*OAuthProvider{}
	if id, sec := envx.Get("GITHUB_CLIENT_ID"), envx.Get("GITHUB_CLIENT_SECRET"); id != "" && sec != "" {
		out["github"] = &OAuthProvider{ID: "github", Label: "GitHub", ClientID: id, ClientSecret: sec, Kind: "github",
			AuthURL: "https://github.com/login/oauth/authorize", TokenURL: "https://github.com/login/oauth/access_token",
			UserURL: "https://api.github.com/user", EmailsURL: "https://api.github.com/user/emails", Scopes: "read:user user:email"}
	}
	if id, sec := envx.Get("GOOGLE_CLIENT_ID"), envx.Get("GOOGLE_CLIENT_SECRET"); id != "" && sec != "" {
		out["google"] = &OAuthProvider{ID: "google", Label: "Google", ClientID: id, ClientSecret: sec, Kind: "google",
			AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token",
			UserURL: "https://openidconnect.googleapis.com/v1/userinfo", Scopes: "openid email profile"}
	}
	if iss := strings.TrimRight(envx.Get("OIDC_ISSUER"), "/"); iss != "" {
		id, sec := envx.Get("OIDC_CLIENT_ID"), envx.Get("OIDC_CLIENT_SECRET")
		if id != "" && sec != "" {
			if p, err := discoverOIDC(iss); err == nil {
				p.ClientID, p.ClientSecret = id, sec
				if n := envx.Get("OIDC_NAME"); n != "" {
					p.Label = n
				}
				out["oidc"] = p
			} else {
				fmt.Fprintln(os.Stderr, "dockup: OIDC discovery failed:", err)
			}
		}
	}
	return out
}

func discoverOIDC(iss string) (*OAuthProvider, error) {
	c := &http.Client{Timeout: 10 * time.Second}
	resp, err := c.Get(iss + "/.well-known/openid-configuration")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var d struct {
		Auth     string `json:"authorization_endpoint"`
		Token    string `json:"token_endpoint"`
		UserInfo string `json:"userinfo_endpoint"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil || d.Auth == "" || d.Token == "" {
		return nil, errors.New("invalid discovery document")
	}
	return &OAuthProvider{ID: "oidc", Label: "SSO", Kind: "oidc", AuthURL: d.Auth, TokenURL: d.Token, UserURL: d.UserInfo,
		Scopes: "openid email profile"}, nil
}

func rnd(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// maxPendingLogins bounds the in-memory sign-in states: the login endpoint is
// public, so without a ceiling anyone could grow the hub's memory at will.
const maxPendingLogins = 10000

// provider returns the sign-in provider with this ID: one configured from the
// environment, or GitHub through this instance's GitHub App.
func (h *Hub) provider(id string) *OAuthProvider {
	if p := h.cfg.OAuth[id]; p != nil {
		return p
	}
	if id == "github" {
		if a := h.ghApp(); a != nil {
			return &OAuthProvider{ID: "github", Label: "GitHub", Kind: "github", ClientID: a.ClientID, ClientSecret: a.clientSecret, // opened, not the sealed field
				AuthURL: h.ghWeb + "/login/oauth/authorize", TokenURL: h.ghWeb + "/login/oauth/access_token",
				UserURL: h.ghAPI + "/user", EmailsURL: h.ghAPI + "/user/emails"}
		}
	}
	return nil
}

// providers lists every sign-in provider, sorted by ID.
func (h *Hub) providers() []*OAuthProvider {
	ids := sortedKeys(h.cfg.OAuth)
	if h.cfg.OAuth["github"] == nil && h.ghApp() != nil {
		ids = append(ids, "github")
		sort.Strings(ids)
	}
	out := []*OAuthProvider{}
	for _, id := range ids {
		if p := h.provider(id); p != nil {
			out = append(out, p)
		}
	}
	return out
}

func (h *Hub) oauthLogin(w http.ResponseWriter, r *http.Request) {
	p := h.provider(r.PathValue("provider"))
	if p == nil {
		http.NotFound(w, r)
		return
	}
	if h.hit("oauth|"+h.clientIP(r), 60, 10*time.Minute) {
		http.Error(w, "too many sign-in attempts, try again later", http.StatusTooManyRequests)
		return
	}
	// ?link=1 from Account: link this provider to the signed-in account
	// instead of signing in. Only a browser session can start it.
	linkUser := ""
	if r.URL.Query().Get("link") == "1" {
		pr := h.authenticate(r)
		if pr == nil || !pr.viaCookie {
			h.loginError(w, r, "sign in first, then link "+p.Label+" from your account page")
			return
		}
		if !pr.user.Allows(p.ID) {
			http.Redirect(w, r, "/#/account?link_error="+url.QueryEscape(p.Label+" sign-in is not enabled for your account. Ask an admin to turn it on."), http.StatusFound)
			return
		}
		linkUser = pr.user.ID
	}
	state, verifier := rnd(24), rnd(48)
	h.mu.Lock()
	now := time.Now()
	if len(h.oauthSt) >= maxPendingLogins {
		for k, st := range h.oauthSt {
			if now.After(st.exp) {
				delete(h.oauthSt, k)
			}
		}
	}
	if len(h.oauthSt) >= maxPendingLogins {
		h.mu.Unlock()
		http.Error(w, "too many sign-ins in progress, try again in a few minutes", http.StatusServiceUnavailable)
		return
	}
	h.oauthSt[state] = oauthState{provider: p.ID, verifier: verifier, exp: now.Add(10 * time.Minute), linkUser: linkUser}
	h.mu.Unlock()
	chal := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"client_id": {p.ClientID}, "response_type": {"code"}, "scope": {p.Scopes}, "state": {state},
		"redirect_uri":          {h.baseURL(r) + "/auth/" + p.ID + "/callback"},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(chal[:])},
		"code_challenge_method": {"S256"},
	}
	// bind the state to this browser
	http.SetCookie(w, &http.Cookie{Name: "dockup_oauth", Value: state, Path: "/", MaxAge: 600, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(h.baseURL(r), "https://")})
	http.Redirect(w, r, p.AuthURL+"?"+q.Encode(), http.StatusFound)
}

func (h *Hub) oauthCallback(w http.ResponseWriter, r *http.Request) {
	p := h.provider(r.PathValue("provider"))
	if p == nil {
		http.NotFound(w, r)
		return
	}
	state := r.URL.Query().Get("state")
	ck, err := r.Cookie("dockup_oauth")
	h.mu.Lock()
	st, ok := h.oauthSt[state]
	delete(h.oauthSt, state)
	h.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "dockup_oauth", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: h.secureCookie(r)})
	if err != nil || ck.Value != state || !ok || st.provider != p.ID || time.Now().After(st.exp) {
		h.loginError(w, r, "login session expired, try again")
		return
	}
	if e := r.URL.Query().Get("error"); e != "" {
		h.loginError(w, r, e)
		return
	}
	prof, err := h.oauthExchange(p, r.URL.Query().Get("code"), st.verifier, h.baseURL(r)+"/auth/"+p.ID+"/callback")
	if err != nil {
		h.loginError(w, r, "sign-in failed: "+err.Error())
		return
	}
	if st.linkUser != "" {
		h.linkIdentity(w, r, p, prof, st.linkUser)
		return
	}
	u, why := h.resolveOAuthUser(p.ID, prof)
	if u == nil {
		h.audit(r, prof.Email, "login.denied", p.ID)
		h.loginError(w, r, why)
		return
	}
	if u.HasTOTP() {
		// the sign-in page asks for the authenticator code next
		if err := h.startMFA(w, r, u.ID, p.ID); err != nil {
			h.loginError(w, r, err.Error())
			return
		}
		h.audit(r, u.Login, "login.step1", p.ID+" ok, waiting for the authenticator code")
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	h.newSession(w, r, u.ID, p.ID)
	h.audit(r, u.Login, "login", p.ID)
	http.Redirect(w, r, "/", http.StatusFound)
}

// linkIdentity finishes "Link GitHub/Google/…" from the account page: the
// browser that started it must still be signed in as the same user, the
// method must be allowed for the account, and the provider identity must not
// belong to anyone else.
func (h *Hub) linkIdentity(w http.ResponseWriter, r *http.Request, p *OAuthProvider, prof *oauthProfile, uid string) {
	back := func(q string) { http.Redirect(w, r, "/#/account?"+q, http.StatusFound) }
	pr := h.authenticate(r)
	if pr == nil || !pr.viaCookie || pr.user.ID != uid {
		back("link_error=" + url.QueryEscape("your session changed while linking; sign in and try again"))
		return
	}
	if prof.Sub == "" {
		back("link_error=" + url.QueryEscape(p.Label+" did not return an account id"))
		return
	}
	var why, login string
	h.db.Update(func(s *store.State) {
		var me *store.User
		for _, u := range s.Users {
			if u.ID != uid && u.Identity(p.ID) == prof.Sub {
				why = "that " + p.Label + " account is already linked to another Dockup user"
				return
			}
			if u.ID == uid {
				me = u
			}
		}
		switch {
		case me == nil:
			why = "account not found"
		case !me.Allows(p.ID):
			why = p.Label + " sign-in is not enabled for your account"
		default:
			me.Link(p.ID, prof.Sub)
			login = me.Login
		}
	})
	if why != "" {
		h.audit(r, pr.user.Login, "user.link.denied", p.ID)
		back("link_error=" + url.QueryEscape(why))
		return
	}
	h.audit(r, login, "user.link", p.ID)
	back("linked=" + url.QueryEscape(p.ID))
}

func (h *Hub) loginError(w http.ResponseWriter, r *http.Request, msg string) {
	http.Redirect(w, r, "/?error="+url.QueryEscape(msg), http.StatusFound)
}

type oauthProfile struct {
	Sub, Login, Name, Email string
	Picture                 string // Google only: profile picture URL
	Verified                bool
}

// googlePicture accepts only an https URL on Google's image host, so the
// panel never loads an avatar from anywhere else.
func googlePicture(v string) bool {
	if v == "" || len(v) > 1024 {
		return false
	}
	u, err := url.Parse(v)
	return err == nil && u.Scheme == "https" && (u.Host == "googleusercontent.com" || strings.HasSuffix(u.Host, ".googleusercontent.com"))
}

func (h *Hub) oauthExchange(p *OAuthProvider, code, verifier, redirect string) (*oauthProfile, error) {
	if code == "" {
		return nil, errors.New("no code")
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect},
		"client_id": {p.ClientID}, "client_secret": {p.ClientSecret}, "code_verifier": {verifier}}
	req, _ := http.NewRequest("POST", p.TokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	cl := &http.Client{Timeout: 15 * time.Second}
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if json.Unmarshal(b, &tok) != nil || tok.AccessToken == "" {
		return nil, fmt.Errorf("token exchange failed %s", tok.Error)
	}
	get := func(u string, v any) error {
		rq, _ := http.NewRequest("GET", u, nil)
		rq.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		rq.Header.Set("Accept", "application/json")
		rs, err := cl.Do(rq)
		if err != nil {
			return err
		}
		defer rs.Body.Close()
		if rs.StatusCode != 200 {
			return fmt.Errorf("%s returned %d", u, rs.StatusCode)
		}
		return json.NewDecoder(io.LimitReader(rs.Body, 1<<20)).Decode(v)
	}
	prof := &oauthProfile{}
	switch p.Kind {
	case "github":
		var u struct {
			ID    int64  `json:"id"`
			Login string `json:"login"`
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		if err := get(p.UserURL, &u); err != nil {
			return nil, err
		}
		prof.Sub, prof.Login, prof.Name = fmt.Sprint(u.ID), u.Login, u.Name
		var emails []struct {
			Email             string `json:"email"`
			Primary, Verified bool
		}
		if get(p.EmailsURL, &emails) == nil {
			for _, e := range emails {
				if e.Primary && e.Verified {
					prof.Email, prof.Verified = e.Email, true
				}
			}
		}
	default:
		var u struct {
			Sub      string   `json:"sub"`
			Name     string   `json:"name"`
			Email    string   `json:"email"`
			Verified flexBool `json:"email_verified"`
			Username string   `json:"preferred_username"`
			Picture  string   `json:"picture"`
		}
		if err := get(p.UserURL, &u); err != nil {
			return nil, err
		}
		prof.Sub, prof.Name, prof.Email, prof.Verified, prof.Login = u.Sub, u.Name, u.Email, bool(u.Verified), u.Username
		if p.Kind == "google" && googlePicture(u.Picture) {
			prof.Picture = u.Picture
		}
		if prof.Login == "" {
			prof.Login = strings.Split(u.Email, "@")[0]
		}
	}
	if prof.Sub == "" {
		return nil, errors.New("provider returned no user id")
	}
	return prof, nil
}

// flexBool accepts true/false and "true"/"false": some OIDC providers (AWS
// Cognito, older Azure AD) send email_verified as a string.
type flexBool bool

func (b *flexBool) UnmarshalJSON(v []byte) error {
	switch strings.Trim(string(v), `"`) {
	case "true", "1":
		*b = true
	default:
		*b = false
	}
	return nil
}

func emailAllowed(list []string, email string) bool {
	if len(list) == 0 || email == "" {
		return false
	}
	email = strings.ToLower(email)
	for _, a := range list {
		a = strings.ToLower(strings.TrimSpace(a))
		if a == email || (strings.HasPrefix(a, "@") && strings.HasSuffix(email, a)) {
			return true
		}
	}
	return false
}

// resolveOAuthUser binds or creates the account according to policy:
//  1. existing identity -> sign in, if the account still allows this method
//  2. an account that allows this provider but has no identity for it yet,
//     with this verified email (an invite, or an admin turning the method on
//     for an existing user) -> link and sign in
//  3. signup enabled and email on the allow-list -> default role
//
// There is deliberately no "first OAuth user becomes admin" rule: the first
// admin comes from the setup code, DOCKUP_ADMIN_USER/PASSWORD, or an
// invite created by DOCKUP_ADMIN_EMAIL.
func (h *Hub) resolveOAuthUser(prov string, p *oauthProfile) (*store.User, string) {
	var out *store.User
	why := "this account is not allowed. Ask an admin to invite " + p.Email
	label := prov
	if pp := h.provider(prov); pp != nil {
		label = pp.Label
	}
	h.db.Update(func(s *store.State) {
		if p.Sub == "" {
			return
		}
		for _, u := range s.Users {
			if u.Identity(prov) == p.Sub {
				if !u.Allows(prov) {
					why = "signing in with " + label + " is turned off for this account. Ask an admin, or use another way to sign in"
					return
				}
				if p.Picture != "" { // keep the Google picture current
					u.Avatar = p.Picture
				}
				c := *u
				out = &c
				return
			}
		}
		if p.Email != "" && p.Verified {
			for _, u := range s.Users {
				// only a method the admin allowed for this account, and never
				// over an identity that is already linked
				if strings.EqualFold(u.Email, p.Email) && u.Allows(prov) && u.Identity(prov) == "" {
					u.Link(prov, p.Sub)
					u.InviteVia = ""
					if u.Name == "" {
						u.Name = p.Name
					}
					if p.Picture != "" {
						u.Avatar = p.Picture
					}
					c := *u
					out = &c
					return
				}
			}
		}
		role := ""
		switch {
		case s.Settings.AllowSignup && len(s.Settings.AllowedEmail) > 0 && p.Verified && emailAllowed(s.Settings.AllowedEmail, p.Email):
			role = s.Settings.DefaultRole
			if role == "" {
				role = "viewer"
			}
		}
		if role == "" {
			return
		}
		login := p.Login
		for _, u := range s.Users {
			if strings.EqualFold(u.Login, login) {
				login = prov + ":" + login
			}
		}
		nu := &store.User{ID: store.NewID(), Login: login, Name: p.Name, Email: p.Email, Avatar: p.Picture, Provider: prov, ExtID: p.Sub, Role: role, CreatedAt: time.Now()}
		s.Users = append(s.Users, nu)
		c := *nu
		out = &c
	})
	if out == nil {
		return nil, why
	}
	return out, ""
}
