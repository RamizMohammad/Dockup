package hub

// GitHub App integration.
//
// Every Dockup instance gets its OWN GitHub App, created with GitHub's
// manifest flow: an admin clicks "Connect GitHub", Dockup posts a pre-filled
// app definition to GitHub, the admin confirms it there, and GitHub hands the
// app's credentials (app ID, private key, webhook secret, OAuth client) back
// to this instance only. They are sealed with the instance key in state.json
// and never leave the hub.
//
// Nothing secret is compiled into the binary: a key shipped in a public
// image could be extracted by anyone and used against every installation.
//
// Builds never see the app's private key either. Each build gets a fresh
// installation token (valid for one hour) that can only read the one
// repository it deploys.

import (
	"bytes"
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
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

type ghState struct {
	userID string
	exp    time.Time
}

// ghCreds is the decrypted GitHub App, only ever held in memory.
type ghCreds struct {
	store.GitHubApp
	clientSecret, privateKey, webhookSecret string
}

var (
	reGHOrg  = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)
	reGHCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)
	reGHName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

// ghApp returns the connected GitHub App with its secrets opened, or nil.
func (h *Hub) ghApp() *ghCreds {
	var a *store.GitHubApp
	h.db.View(func(s *store.State) {
		if s.GitHub != nil {
			c := *s.GitHub
			a = &c
		}
	})
	if a == nil {
		return nil
	}
	cs, err1 := h.db.Open(a.ClientSecret)
	pk, err2 := h.db.Open(a.PrivateKey)
	ws, err3 := h.db.Open(a.WebhookSecret)
	if err1 != nil || err2 != nil || err3 != nil {
		return nil
	}
	return &ghCreds{GitHubApp: *a, clientSecret: cs, privateKey: pk, webhookSecret: ws}
}

// appJWT signs the short-lived (RS256) token that authenticates as the app.
func appJWT(privPEM, issuer string, now time.Time) (string, error) {
	blk, _ := pem.Decode([]byte(privPEM))
	if blk == nil {
		return "", errors.New("the app's private key is not PEM")
	}
	var key *rsa.PrivateKey
	if k, err := x509.ParsePKCS1PrivateKey(blk.Bytes); err == nil {
		key = k
	} else if k, err := x509.ParsePKCS8PrivateKey(blk.Bytes); err == nil {
		rk, ok := k.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("the app's private key is not RSA")
		}
		key = rk
	} else {
		return "", errors.New("cannot parse the app's private key")
	}
	enc := base64.RawURLEncoding.EncodeToString
	head, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	// iat is back-dated to absorb clock drift; GitHub allows at most 10 minutes
	claims, _ := json.Marshal(map[string]any{"iat": now.Add(-60 * time.Second).Unix(), "exp": now.Add(9 * time.Minute).Unix(), "iss": issuer})
	msg := enc(head) + "." + enc(claims)
	sum := sha256.Sum256([]byte(msg))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return msg + "." + enc(sig), nil
}

func (c *ghCreds) jwt() (string, error) {
	iss := c.ClientID
	if iss == "" {
		iss = strconv.FormatInt(c.AppID, 10)
	}
	return appJWT(c.privateKey, iss, time.Now())
}

// ghDo calls the GitHub REST API. auth is a full Authorization header value.
func (h *Hub) ghDo(method, path, auth string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, h.ghAPI+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "dockup")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		json.Unmarshal(b, &e)
		if e.Message == "" {
			e.Message = resp.Status
		}
		return fmt.Errorf("GitHub answered %d: %s", resp.StatusCode, e.Message)
	}
	if out != nil && len(b) > 0 {
		return json.Unmarshal(b, out)
	}
	return nil
}

// ghRepo splits https://github.com/owner/name(.git) into owner and name.
func (h *Hub) ghRepo(repo string) (owner, name string, ok bool) {
	u, err := url.Parse(repo)
	web, _ := url.Parse(h.ghWeb)
	if err != nil || web == nil || u.Scheme != "https" || !strings.EqualFold(u.Host, web.Host) || u.User != nil || u.RawQuery != "" {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 2 {
		return "", "", false
	}
	owner, name = parts[0], strings.TrimSuffix(parts[1], ".git")
	if !reGHName.MatchString(owner) || !reGHName.MatchString(name) {
		return "", "", false
	}
	return owner, name, true
}

// validateGitHubSource checks a project source that uses the GitHub App and
// normalises its repository URL.
func (h *Hub) validateGitHubSource(src *store.Source) error {
	if h.ghApp() == nil {
		return errors.New("connect the GitHub App first (System Settings)")
	}
	if src.Kind != "git" {
		return errors.New("the GitHub App can only be used with a git source")
	}
	owner, name, ok := h.ghRepo(src.Repo)
	if !ok {
		return errors.New("with the GitHub App the repository must be an " + h.ghWeb + "/owner/name URL")
	}
	// the installation must belong to the repository's owner, otherwise the
	// minted token is for another account's repository of the same name
	if src.Installation <= 0 {
		return errors.New("invalid GitHub App installation")
	}
	a := h.ghApp()
	jwt, err := a.jwt()
	if err != nil {
		return err
	}
	var inst struct {
		Account struct {
			Login string `json:"login"`
		} `json:"account"`
	}
	if err := h.ghDo("GET", fmt.Sprintf("/app/installations/%d", src.Installation), "Bearer "+jwt, nil, &inst); err != nil {
		return fmt.Errorf("cannot check the GitHub App installation: %w", err)
	}
	if !strings.EqualFold(inst.Account.Login, owner) {
		return fmt.Errorf("the selected GitHub App installation belongs to %s, but the repository belongs to %s: pick the installation on %s", inst.Account.Login, owner, owner)
	}
	src.Repo = h.ghWeb + "/" + owner + "/" + name + ".git"
	src.CredentialID = "" // access comes from the installation
	return nil
}

// installationToken mints a one-hour token that can only read repo.
func (h *Hub) installationToken(inst int64, repo string) (string, error) {
	return h.installationTokenFor(inst, repo, false)
}

// installationTokenFor mints a one-hour token for repo alone: read only, or
// with write access to its contents (sync targets). Write needs the app to
// have Contents: Read and write on GitHub.
func (h *Hub) installationTokenFor(inst int64, repo string, write bool) (string, error) {
	a := h.ghApp()
	if a == nil {
		return "", errors.New("the GitHub App is not connected (System Settings)")
	}
	_, name, ok := h.ghRepo(repo)
	if !ok {
		return "", errors.New("repository is not a GitHub URL")
	}
	jwt, err := a.jwt()
	if err != nil {
		return "", err
	}
	contents := "read"
	if write {
		contents = "write"
	}
	var out struct {
		Token string `json:"token"`
	}
	err = h.ghDo("POST", fmt.Sprintf("/app/installations/%d/access_tokens", inst), "Bearer "+jwt, map[string]any{
		"repositories": []string{name},
		"permissions":  map[string]string{"contents": contents, "metadata": "read"},
	}, &out)
	if err != nil {
		if write && strings.Contains(err.Error(), "422") {
			return "", fmt.Errorf("the GitHub App may only read code: on GitHub open the app's settings, set Permissions > Contents to Read and write, then accept the new permission on the installation (%w)", err)
		}
		return "", err
	}
	if out.Token == "" {
		return "", errors.New("GitHub returned no installation token")
	}
	return out.Token, nil
}

// ---------------- manifest flow ----------------

func (h *Hub) manifestFor(base string) map[string]any {
	host := strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://")
	name := "Dockup " + host
	if len(name) > 34 { // GitHub's limit; the admin can rename it on GitHub's page
		name = name[:34]
	}
	return map[string]any{
		"name":            name,
		"url":             base,
		"description":     "Push-to-deploy for Docker Compose, self-hosted at " + base,
		"hook_attributes": map[string]any{"url": base + "/hooks/github", "active": true},
		"redirect_url":    base + "/github/manifest/callback",
		"callback_urls":   []string{base + "/auth/github/callback"},
		"setup_url":       base + "/github/setup",
		"setup_on_update": true,
		"public":          false,
		"default_permissions": map[string]string{
			"contents":        "read",
			"metadata":        "read",
			"email_addresses": "read", // sign-in binds accounts by verified email
			"pull_requests":   "read", // pull request previews
		},
		"default_events": []string{"push", "pull_request"},
	}
}

// POST /api/github/manifest {"org": ""}: what the browser posts to GitHub.
func (h *Hub) githubManifest(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct {
		Org string `json:"org"`
	}
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	if h.ghApp() != nil {
		fail(w, 409, "a GitHub App is already connected: disconnect it first")
		return
	}
	b.Org = strings.TrimSpace(b.Org)
	if b.Org != "" && !reGHOrg.MatchString(b.Org) {
		fail(w, 400, "invalid GitHub organization name")
		return
	}
	state := rnd(24)
	now := time.Now()
	h.mu.Lock()
	for k, st := range h.ghStates {
		if now.After(st.exp) {
			delete(h.ghStates, k)
		}
	}
	if len(h.ghStates) > 100 {
		h.mu.Unlock()
		fail(w, 429, "too many GitHub App setups in progress")
		return
	}
	h.ghStates[state] = ghState{userID: u.ID, exp: now.Add(time.Hour)}
	h.mu.Unlock()
	action := h.ghWeb + "/settings/apps/new?state=" + url.QueryEscape(state)
	if b.Org != "" {
		action = h.ghWeb + "/organizations/" + url.PathEscape(b.Org) + "/settings/apps/new?state=" + url.QueryEscape(state)
	}
	base := h.baseURL(r)
	m, _ := json.Marshal(h.manifestFor(base))
	h.audit(r, u.Login, "github.manifest", b.Org)
	writeJSON(w, 200, map[string]any{"action": action, "manifest": string(m), "https": strings.HasPrefix(base, "https://")})
}

// GET /github/manifest/callback?code=…&state=…: GitHub sends the admin back
// here after creating the app; the code is exchanged for the app's secrets.
func (h *Hub) githubManifestCallback(w http.ResponseWriter, r *http.Request) {
	back := func(q string) { http.Redirect(w, r, "/#/settings?"+q, http.StatusFound) }
	p := h.authenticate(r)
	if p == nil || p.user.HubRole() != "admin" {
		h.loginError(w, r, "sign in as an admin, then connect GitHub again from System Settings")
		return
	}
	state, code := r.URL.Query().Get("state"), r.URL.Query().Get("code")
	h.mu.Lock()
	st, ok := h.ghStates[state]
	delete(h.ghStates, state)
	h.mu.Unlock()
	if !ok || st.userID != p.user.ID || time.Now().After(st.exp) {
		back("github_error=" + url.QueryEscape("the GitHub setup link expired or was started by someone else: try again"))
		return
	}
	if !reGHCode.MatchString(code) {
		back("github_error=" + url.QueryEscape("GitHub did not return a code"))
		return
	}
	var conv struct {
		ID            int64  `json:"id"`
		Slug          string `json:"slug"`
		Name          string `json:"name"`
		HTMLURL       string `json:"html_url"`
		ClientID      string `json:"client_id"`
		ClientSecret  string `json:"client_secret"`
		WebhookSecret string `json:"webhook_secret"`
		PEM           string `json:"pem"`
		Owner         struct {
			Login string `json:"login"`
		} `json:"owner"`
	}
	if err := h.ghDo("POST", "/app-manifests/"+code+"/conversions", "", nil, &conv); err != nil {
		back("github_error=" + url.QueryEscape(err.Error()))
		return
	}
	if conv.ID == 0 || conv.PEM == "" || conv.ClientID == "" || !reGHName.MatchString(conv.Slug) {
		back("github_error=" + url.QueryEscape("GitHub returned an incomplete app"))
		return
	}
	creds := &ghCreds{privateKey: conv.PEM}
	creds.AppID, creds.ClientID = conv.ID, conv.ClientID
	if conv.WebhookSecret == "" {
		// make sure every delivery is signed: set a secret on the app's webhook
		conv.WebhookSecret = store.NewSecret(32)
		jwt, err := creds.jwt()
		if err == nil {
			err = h.ghDo("PATCH", "/app/hook/config", "Bearer "+jwt, map[string]string{"secret": conv.WebhookSecret}, nil)
		}
		if err != nil {
			back("github_error=" + url.QueryEscape("could not set the app's webhook secret: "+err.Error()))
			return
		}
	}
	exists := false
	h.db.Update(func(s *store.State) {
		if s.GitHub != nil {
			exists = true
			return
		}
		s.GitHub = &store.GitHubApp{AppID: conv.ID, Slug: conv.Slug, Name: conv.Name, Owner: conv.Owner.Login, HTMLURL: conv.HTMLURL,
			ClientID: conv.ClientID, ClientSecret: h.db.Seal(conv.ClientSecret), PrivateKey: h.db.Seal(conv.PEM),
			WebhookSecret: h.db.Seal(conv.WebhookSecret), Created: time.Now(), CreatedBy: p.user.Login}
	})
	if exists {
		back("github_error=" + url.QueryEscape("a GitHub App is already connected"))
		return
	}
	h.audit(r, p.user.Login, "github.connect", conv.Slug)
	// next: install it on the accounts/repositories to deploy from
	http.Redirect(w, r, h.ghWeb+"/apps/"+url.PathEscape(conv.Slug)+"/installations/new", http.StatusFound)
}

// GET /github/setup: where GitHub sends people after installing the app.
func (h *Hub) githubSetup(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/#/settings?github=installed", http.StatusFound)
}

// ---------------- admin API ----------------

type ghInstallation struct {
	ID          int64  `json:"id"`
	Account     string `json:"account"`
	AccountType string `json:"accountType"`
	Selection   string `json:"selection"` // all | selected
	HTMLURL     string `json:"htmlUrl"`
	Suspended   bool   `json:"suspended"`
	Projects    int    `json:"projects"`
}

func (h *Hub) listInstallations(a *ghCreds) ([]ghInstallation, error) {
	jwt, err := a.jwt()
	if err != nil {
		return nil, err
	}
	var raw []struct {
		ID      int64 `json:"id"`
		Account struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"account"`
		Selection   string  `json:"repository_selection"`
		HTMLURL     string  `json:"html_url"`
		SuspendedAt *string `json:"suspended_at"`
	}
	if err := h.ghDo("GET", "/app/installations?per_page=100", "Bearer "+jwt, nil, &raw); err != nil {
		return nil, err
	}
	uses := map[int64]int{}
	h.db.View(func(s *store.State) {
		for _, p := range s.Projects {
			if p.Source.Installation != 0 {
				uses[p.Source.Installation]++
			}
		}
	})
	out := []ghInstallation{}
	for _, x := range raw {
		out = append(out, ghInstallation{ID: x.ID, Account: x.Account.Login, AccountType: x.Account.Type, Selection: x.Selection,
			HTMLURL: x.HTMLURL, Suspended: x.SuspendedAt != nil, Projects: uses[x.ID]})
	}
	return out, nil
}

// GET /api/github
func (h *Hub) githubStatus(w http.ResponseWriter, r *http.Request, u *store.User) {
	base := h.baseURL(r)
	out := map[string]any{"connected": false, "https": strings.HasPrefix(base, "https://"), "publicUrl": h.cfg.PublicURL,
		"webhookUrl": base + "/hooks/github", "callbackUrl": base + "/auth/github/callback", "web": h.ghWeb,
		"envSignIn": h.cfg.OAuth["github"] != nil, "installations": []ghInstallation{}}
	a := h.ghApp()
	if a == nil {
		writeJSON(w, 200, out)
		return
	}
	out["connected"] = true
	out["app"] = map[string]any{"appId": a.AppID, "slug": a.Slug, "name": a.Name, "owner": a.Owner, "htmlUrl": a.HTMLURL,
		"created": a.Created, "createdBy": a.CreatedBy}
	out["installUrl"] = h.ghWeb + "/apps/" + url.PathEscape(a.Slug) + "/installations/new"
	if list, err := h.listInstallations(a); err != nil {
		out["error"] = err.Error()
	} else {
		if u.Limited { // only the installations its own projects use
			var lr limitedReach
			h.db.View(func(s *store.State) { lr = reachOf(s, u) })
			mine := []ghInstallation{}
			for _, x := range list {
				if lr.installs[x.ID] {
					x.Projects = 0
					mine = append(mine, x)
				}
			}
			list = mine
		}
		out["installations"] = list
	}
	writeJSON(w, 200, out)
}

// GET /api/github/installations/{id}/repos: repositories the app can read.
func (h *Hub) githubRepos(w http.ResponseWriter, r *http.Request, u *store.User) {
	inst, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	a := h.ghApp()
	if err != nil || inst <= 0 || a == nil {
		fail(w, 404, "no such installation")
		return
	}
	if u.Limited {
		var lr limitedReach
		h.db.View(func(s *store.State) { lr = reachOf(s, u) })
		if !lr.installs[inst] {
			fail(w, 404, "no such installation")
			return
		}
	}
	jwt, err := a.jwt()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	var tok struct {
		Token string `json:"token"`
	}
	// listing needs metadata only; this token is used here and thrown away
	if err := h.ghDo("POST", fmt.Sprintf("/app/installations/%d/access_tokens", inst), "Bearer "+jwt,
		map[string]any{"permissions": map[string]string{"metadata": "read"}}, &tok); err != nil {
		fail(w, 502, err.Error())
		return
	}
	type repo struct {
		FullName      string `json:"fullName"`
		CloneURL      string `json:"cloneUrl"`
		DefaultBranch string `json:"defaultBranch"`
		Private       bool   `json:"private"`
	}
	out := []repo{}
	for page := 1; page <= 10; page++ {
		var res struct {
			Total int `json:"total_count"`
			Repos []struct {
				FullName      string `json:"full_name"`
				CloneURL      string `json:"clone_url"`
				DefaultBranch string `json:"default_branch"`
				Private       bool   `json:"private"`
			} `json:"repositories"`
		}
		if err := h.ghDo("GET", fmt.Sprintf("/installation/repositories?per_page=100&page=%d", page), "token "+tok.Token, nil, &res); err != nil {
			fail(w, 502, err.Error())
			return
		}
		for _, x := range res.Repos {
			out = append(out, repo{x.FullName, x.CloneURL, x.DefaultBranch, x.Private})
		}
		if len(res.Repos) < 100 || len(out) >= res.Total {
			break
		}
	}
	writeJSON(w, 200, out)
}

// DELETE /api/github: forget the app here (it stays on GitHub until deleted there).
func (h *Hub) githubDisconnect(w http.ResponseWriter, r *http.Request, u *store.User) {
	var used []string
	var app *store.GitHubApp
	h.db.Update(func(s *store.State) {
		for _, p := range s.Projects {
			if p.Source.Installation != 0 {
				used = append(used, p.Name)
			}
		}
		if len(used) > 0 || s.GitHub == nil {
			return
		}
		app, s.GitHub = s.GitHub, nil
	})
	if len(used) > 0 {
		fail(w, 400, "projects still deploy through the GitHub App: "+strings.Join(used, ", "))
		return
	}
	if app == nil {
		fail(w, 404, "no GitHub App is connected")
		return
	}
	h.audit(r, u.Login, "github.disconnect", app.Slug)
	writeJSON(w, 200, map[string]string{"htmlUrl": app.HTMLURL})
}

// ---------------- webhook ----------------

// POST /hooks/github: deliveries for the GitHub App. A push deploys every
// project that builds that repository and branch through that installation.
func (h *Hub) githubHook(w http.ResponseWriter, r *http.Request) {
	a := h.ghApp()
	if a == nil {
		fail(w, 404, "no GitHub App is connected")
		return
	}
	// unsigned requests are turned away before any of the body is read
	sigHdr := r.Header.Get("X-Hub-Signature-256")
	if a.webhookSecret == "" || !strings.HasPrefix(sigHdr, "sha256=") || len(sigHdr) != len("sha256=")+64 {
		fail(w, 401, "invalid signature")
		return
	}
	if r.ContentLength > 25<<20 {
		fail(w, 413, "payload too large")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 25<<20))
	if err != nil {
		fail(w, 400, "bad request")
		return
	}
	mac := hmac.New(sha256.New, []byte(a.webhookSecret))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if a.webhookSecret == "" || !hmac.Equal([]byte(r.Header.Get("X-Hub-Signature-256")), []byte(want)) {
		fail(w, 401, "invalid signature")
		return
	}
	switch ev := r.Header.Get("X-GitHub-Event"); ev {
	case "ping":
		writeJSON(w, 200, map[string]string{"ok": "pong"})
		return
	case "pull_request":
		h.githubPRHook(w, body)
		return
	case "push":
	default:
		writeJSON(w, 200, map[string]string{"ignored": ev})
		return
	}
	var pl struct {
		Ref     string `json:"ref"`
		Deleted bool   `json:"deleted"`
		Repo    struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
		Installation struct {
			ID int64 `json:"id"`
		} `json:"installation"`
	}
	if json.Unmarshal(body, &pl) != nil || pl.Installation.ID == 0 {
		fail(w, 400, "bad payload")
		return
	}
	branch, isBranch := strings.CutPrefix(pl.Ref, "refs/heads/")
	if pl.Deleted || !isBranch && !strings.HasPrefix(pl.Ref, "refs/tags/") {
		writeJSON(w, 200, map[string]string{"skipped": "not a branch or tag push"})
		return
	}
	ps := parsePush(body)
	type hit struct {
		id string
		d  decision
	}
	var hits []hit
	var skips []hit
	h.db.View(func(s *store.State) {
		for _, p := range s.Projects {
			if p.Disabled || p.Source.Kind != "git" || p.Source.Installation != pl.Installation.ID {
				continue
			}
			owner, name, ok := h.ghRepo(p.Source.Repo)
			if !ok || !strings.EqualFold(owner+"/"+name, pl.Repo.FullName) {
				continue
			}
			// the trigger rules decide: the branch, tags and changed paths
			if d := decide(p, ps); d.Deploy {
				hits = append(hits, hit{p.ID, d})
			} else if d.Skip != "" {
				skips = append(skips, hit{p.ID, d})
			}
		}
	})
	for _, x := range skips {
		h.recordSkip(x.id, ps, "github", x.d.Skip)
	}
	if on, why := h.paused(); on && (len(hits) > 0 || isBranch && len(h.syncsFor(pl.Repo.FullName, branch)) > 0) {
		fail(w, 503, pausedMsg(why))
		return
	}
	queued := []int{}
	for _, x := range hits {
		if b, err := h.queuePush(x.id, "webhook", "github", x.d, ps); err == nil {
			queued = append(queued, b.Number)
		}
	}
	if !isBranch {
		writeJSON(w, 200, map[string]any{"ok": true, "queued": len(queued), "skipped": len(skips)})
		return
	}
	synced := h.pushedSyncs(pl.Repo.FullName, branch)
	writeJSON(w, 200, map[string]any{"ok": true, "queued": len(queued), "skipped": len(skips), "syncs": synced})
}
