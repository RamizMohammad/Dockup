package hub

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Forgot password. "Forgot password?" on the sign-in page makes a one-time
// reset link for an account that signs in with a password:
//
//   - The link is written to a file in <data>/password-reset/ (folder 0700,
//     file 0600): only someone with access to the server can read it.
//   - It is also sent to the person's own reset channel when they set one on
//     their Account page (their private chat with a saved Telegram bot, or
//     their own email address through a saved email credential). It never
//     goes to a project's alert channels, which are often shared groups.
//   - With no channel, or when sending fails, it is printed in the hub log.
//   - If the account has an authenticator app, the reset page asks for its
//     code (or a recovery code) as well, unless DOCKUP_DEV_MODE=1.
//
// The link works once, for 15 minutes; only its SHA-256 is kept, in memory.
// A new request replaces the old link. The sign-in page answers the same
// way whether or not the account exists. A reset signs out every session of
// the account, is written to the audit log and is reported to the other
// admins.

const (
	resetTTL = 15 * time.Minute
	resetDir = "password-reset"
)

type resetPending struct {
	uid, login string
	file       string
	exp        time.Time
	via        string // how the link was delivered, shown on the reset page
	tries      int
}

// localHost reports whether host (with or without a port) is this machine.
func localHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// localURL reports whether u points at this machine.
func localURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && localHost(p.Host)
}

// resetBase is the address a reset link may start with. A link built from a
// request's Host header could point anywhere (reset poisoning), so without
// DOCKUP_URL only a local address is trusted.
func (h *Hub) resetBase(r *http.Request) string {
	if h.cfg.PublicURL != "" {
		return strings.TrimRight(h.cfg.PublicURL, "/")
	}
	if b := h.baseURL(r); localURL(b) {
		return b
	}
	return ""
}

func (h *Hub) resetFolder() string { return filepath.Join(h.cfg.DataDir, resetDir) }

// resetCommands are the ways to read the reset file, shown on the sign-in page.
func (h *Hub) resetCommands() []map[string]string {
	dir := h.resetFolder()
	return []map[string]string{
		{"label": "From the Docker host (container named dockup)", "cmd": "docker exec dockup sh -c 'cat " + dir + "/*.txt'"},
		{"label": "On the server itself (the default compose mounts the data folder at the same path)", "cmd": "sudo sh -c 'cat " + dir + "/*.txt'"},
	}
}

// clearResetFiles removes reset files left from before a restart: their
// links lived in memory and no longer work.
func (h *Hub) clearResetFiles() {
	files, _ := filepath.Glob(filepath.Join(h.resetFolder(), "*.txt"))
	for _, f := range files {
		os.Remove(f)
	}
}

// dropReset forgets a pending reset and removes its file. Call with h.mu held.
func (h *Hub) dropResetLocked(key string) {
	if p := h.resetPend[key]; p != nil {
		os.Remove(p.file)
		delete(h.resetPend, key)
	}
}

// cleanResets drops expired resets; the janitor calls it.
func (h *Hub) cleanResets(now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for k, p := range h.resetPend {
		if now.After(p.exp) {
			h.dropResetLocked(k)
		}
	}
}

func (h *Hub) forgotAnswer() map[string]any {
	return map[string]any{"ok": true, "minutes": int(resetTTL.Minutes()), "folder": h.resetFolder(), "commands": h.resetCommands()}
}

// POST /api/login/forgot {login}: makes a reset link. The answer is the
// same whether or not the account exists.
func (h *Hub) handleForgot(w http.ResponseWriter, r *http.Request) {
	var b struct{ Login string }
	if readJSON(r, &b) != nil || strings.TrimSpace(b.Login) == "" {
		fail(w, 400, "enter your username or email")
		return
	}
	if h.hit("forgot|"+h.clientIP(r), 10, 15*time.Minute) {
		fail(w, 429, "too many reset requests from here, try again in 15 minutes")
		return
	}
	name := strings.TrimSpace(b.Login)
	var u *store.User
	h.db.View(func(s *store.State) {
		for _, x := range s.Users {
			if (strings.EqualFold(x.Login, name) || (x.Email != "" && strings.EqualFold(x.Email, name))) &&
				x.Allows("password") && x.PassHash != "" {
				cp := *x
				u = &cp
				return
			}
		}
	})
	answer := h.forgotAnswer()
	if u == nil {
		log.Printf("password reset asked for %q: no account that signs in with a password matches", cut(name, 60))
		h.audit(r, "", "user.password.forgot", "no account matches "+cut(name, 60))
		writeJSON(w, 200, answer)
		return
	}
	// three links per account per 15 minutes; past that the answer stays
	// the same, so it tells nothing
	if h.hit("forgotacct|"+u.ID, 3, 15*time.Minute) {
		log.Printf("password reset for %s: too many requests, the last link still works", u.Login)
		writeJSON(w, 200, answer)
		return
	}
	raw := make([]byte, 32)
	rand.Read(raw)
	tok := base64.RawURLEncoding.EncodeToString(raw)
	base := h.resetBase(r)
	link := "/#/reset/" + tok
	if base != "" {
		link = base + link
	}
	if err := os.MkdirAll(h.resetFolder(), 0o700); err == nil {
		os.Chmod(h.resetFolder(), 0o700)
	}
	file := filepath.Join(h.resetFolder(), u.ID+".txt")
	exp := time.Now().Add(resetTTL)
	h.mu.Lock()
	for k, p := range h.resetPend { // one link per account: a new one replaces the old
		if p.uid == u.ID {
			h.dropResetLocked(k)
		}
	}
	h.resetPend[store.Hash(tok)] = &resetPending{uid: u.ID, login: u.Login, file: file, exp: exp, via: "the reset file on the server"}
	h.mu.Unlock()

	second := "none: this account has no authenticator app"
	switch {
	case u.HasTOTP() && h.cfg.DevMode:
		second = "skipped: DOCKUP_DEV_MODE=1 is set, so the authenticator code is not asked for"
	case u.HasTOTP():
		second = "the reset page asks for this account's authenticator code (or a recovery code)"
	}
	where := link
	if base == "" {
		where = "open your Dockup address followed by " + link + "\n" +
			"          (set DOCKUP_URL so Dockup can write the whole link)"
	}
	body := "Dockup password reset\n\n" +
		"Account:  " + u.Login + "\n" +
		"Expires:  " + exp.UTC().Format("2006-01-02 15:04 MST") + " (works once)\n" +
		"Link:     " + where + "\n" +
		"2-step:   " + second + "\n\n" +
		"Dockup deletes this file when the link is used or expires. Didn't ask for it? Ignore it;\n" +
		"your password stays as it is.\n"
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		log.Printf("password reset for %s: could not write %s: %v", u.Login, file, err)
	} else {
		os.Chmod(file, 0o600)
	}
	h.audit(r, u.Login, "user.password.forgot", "reset link made, valid 15 minutes")
	// deliver in the background, so the answer takes the same time for
	// every name
	go h.deliverReset(*u, store.Hash(tok), link, base != "", file, exp)
	writeJSON(w, 200, answer)
}

// deliverReset sends the link to the account's own reset channel, or prints
// it in the log when there is none or it fails.
func (h *Hub) deliverReset(u store.User, key, link string, full bool, file string, exp time.Time) {
	via, why := h.sendToOwn(u, "🔑", "Password reset for "+u.Login,
		"Someone asked to reset your Dockup password. The link works once, until "+exp.UTC().Format("15:04 MST")+
			". Didn't ask for it? Ignore this message.", link, full)
	if via == "" {
		if why != "" {
			why = " (" + why + ")"
		}
		log.Printf("password reset link for %s, works once for 15 minutes: %s   (also in %s)%s", u.Login, link, file, why)
		via = "the hub log"
		if why != "" {
			via += why
		}
	} else {
		log.Printf("password reset for %s: link sent by %s (also in %s)", u.Login, via, file)
	}
	h.mu.Lock()
	if p := h.resetPend[key]; p != nil {
		p.via = via + ", and the reset file on the server"
	}
	h.mu.Unlock()
}

var tgChatID = regexp.MustCompile(`^[0-9]{1,20}$`)

// ownTarget is the account's reset channel as a one-recipient alert, or why
// there is none.
func (h *Hub) ownTarget(u store.User) (store.Alert, string, string) {
	if u.ResetVia == nil || u.ResetVia.CredID == "" {
		return store.Alert{}, "", ""
	}
	var c *store.Credential
	h.db.View(func(s *store.State) {
		if x := credByID(s, u.ResetVia.CredID); x != nil {
			cp := *x
			c = &cp
		}
	})
	if c == nil {
		return store.Alert{}, "", "the saved credential for reset messages was removed"
	}
	a := credTarget(c)
	switch c.Kind {
	case "telegram":
		if !tgChatID.MatchString(u.ResetVia.ChatID) {
			return store.Alert{}, "", "no private Telegram chat is set"
		}
		a.ChatIDs = []string{u.ResetVia.ChatID}
		return a, "Telegram (your chat ···" + lastN(u.ResetVia.ChatID, 3) + " with " + c.Name + ")", ""
	case "email":
		if a.Email == nil || !validEmail(u.Email) {
			return store.Alert{}, "", "the account has no email address"
		}
		a.Email.To = []string{u.Email}
		return a, "email to " + maskEmail(u.Email), ""
	}
	return store.Alert{}, "", "reset messages only go by Telegram or email"
}

// sendToOwn sends a message with an optional link to the account's own reset
// channel. via is "" when nothing was sent; why says why.
func (h *Hub) sendToOwn(u store.User, emoji, head, summary, link string, full bool) (via, why string) {
	a, label, why := h.ownTarget(u)
	if label == "" {
		return "", why
	}
	sec, err := h.openAlert(a)
	if err != nil {
		return "", label + ": " + err.Error()
	}
	m := alertMsg{Event: "security", Emoji: emoji, Head: head, Summary: summary, When: time.Now()}
	if link != "" {
		if full {
			m.Link = link
		} else {
			m.Fields = []alertField{{Label: "Open your Dockup address followed by", Value: link, Code: true}}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := sendAlert(ctx, a, sec, m); err != nil {
		return "", label + " failed: " + cut(err.Error(), 160)
	}
	return label, ""
}

func lastN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// maskEmail keeps the first letter and the domain: r···@gmail.com
func maskEmail(e string) string {
	at := strings.LastIndex(e, "@")
	if at < 1 {
		return "···"
	}
	return e[:1] + "···" + e[at:]
}

// pendingReset returns a copy of the reset for token, if it still works.
func (h *Hub) pendingReset(tok string) (string, *resetPending) {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return "", nil
	}
	key := store.Hash(tok)
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.resetPend[key]
	if p == nil {
		return "", nil
	}
	if time.Now().After(p.exp) {
		h.dropResetLocked(key)
		return "", nil
	}
	cp := *p
	return key, &cp
}

const resetGone = "this reset link has expired or was already used: ask for a new one on the sign-in page"

// POST /api/login/reset/check {token}: what the reset page needs.
func (h *Hub) handleResetCheck(w http.ResponseWriter, r *http.Request) {
	if h.hit("resetchk|"+h.clientIP(r), 30, 15*time.Minute) {
		fail(w, 429, "too many attempts, try again in 15 minutes")
		return
	}
	var b struct{ Token string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	_, p := h.pendingReset(b.Token)
	if p == nil {
		fail(w, 404, resetGone)
		return
	}
	out := map[string]any{"login": p.login, "expires": p.exp, "via": p.via, "dev": h.cfg.DevMode}
	h.db.View(func(s *store.State) {
		if u := userByID(s, p.uid); u != nil {
			out["name"] = firstNonEmpty(u.Name, u.Login)
			out["code"] = u.HasTOTP() && !h.cfg.DevMode
			out["skipped"] = u.HasTOTP() && h.cfg.DevMode
			out["recovery"] = u.TOTP != nil && len(u.TOTP.Recovery) > 0
			out["passkeys"] = len(u.Passkeys)
		}
	})
	writeJSON(w, 200, out)
}

// POST /api/login/reset {token, password, code}: sets the new password.
func (h *Hub) handleReset(w http.ResponseWriter, r *http.Request) {
	if h.hit("ip|"+h.clientIP(r), 30, 10*time.Minute) {
		fail(w, 429, "too many attempts, try later")
		return
	}
	var b struct{ Token, Password, Code string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	key, p := h.pendingReset(b.Token)
	if p == nil {
		fail(w, 404, resetGone)
		return
	}
	if len(b.Password) < 10 {
		fail(w, 400, "use at least 10 characters")
		return
	}
	var u *store.User
	h.db.View(func(s *store.State) {
		if x := userByID(s, p.uid); x != nil && x.Allows("password") {
			cp := *x
			u = &cp
		}
	})
	if u == nil {
		h.mu.Lock()
		h.dropResetLocked(key)
		h.mu.Unlock()
		fail(w, 404, resetGone)
		return
	}
	second := "no authenticator on the account"
	if u.HasTOTP() {
		if h.cfg.DevMode {
			second = "authenticator skipped (DOCKUP_DEV_MODE)"
		} else {
			if strings.TrimSpace(b.Code) == "" {
				fail(w, 400, "enter the code from your authenticator app")
				return
			}
			if h.limited("mfa|"+u.ID, 10) {
				fail(w, 429, "too many wrong codes: try again in 15 minutes")
				return
			}
			ok, rec, left := h.useSecondFactor(u.ID, b.Code)
			if !ok {
				h.hit("mfa|"+u.ID, 10, 15*time.Minute)
				h.audit(r, u.Login, "user.password.reset.failed", "wrong authenticator code on the reset page")
				h.mu.Lock()
				over := false
				if x := h.resetPend[key]; x != nil {
					x.tries++
					if x.tries >= 5 {
						h.dropResetLocked(key)
						over = true
					}
				}
				h.mu.Unlock()
				if over {
					fail(w, 401, "too many wrong codes: this link no longer works, ask for a new one")
					return
				}
				fail(w, 403, "that code does not match")
				return
			}
			h.clearHits("mfa|" + u.ID)
			second = "authenticator code"
			if rec {
				second = fmt.Sprintf("recovery code, %d left", left)
			}
		}
	}
	nh := hashPassword(b.Password) // slow: outside the store lock
	h.mu.Lock()
	if h.resetPend[key] == nil { // used by another request meanwhile
		h.mu.Unlock()
		fail(w, 404, resetGone)
		return
	}
	h.dropResetLocked(key)
	for k, m := range h.mfaPend { // sign-ins waiting for a code
		if m.uid == u.ID {
			delete(h.mfaPend, k)
		}
	}
	name := strings.ToLower(u.Login)
	for k := range h.logins { // lift the lockout from the old password
		if k == "acct|"+name || strings.HasPrefix(k, "acctip|"+name+"|") {
			delete(h.logins, k)
		}
	}
	h.mu.Unlock()
	h.db.Update(func(s *store.State) {
		if x := userByID(s, u.ID); x != nil {
			x.PassHash = nh
		}
		out := s.Sessions[:0]
		for _, se := range s.Sessions {
			if se.UserID != u.ID {
				out = append(out, se)
			}
		}
		s.Sessions = out
	})
	h.audit(r, u.Login, "user.password.reset", u.Login+" · reset link, "+second)
	log.Printf("password of %s was reset with a reset link (%s); every session of it was signed out", u.Login, second)
	go h.tellAdmins(*u, second, h.clientIP(r))
	writeJSON(w, 200, map[string]any{"ok": true})
}

// tellAdmins reports a reset to every other admin through their own reset
// channel. Admins also see it in the panel (recentResets).
func (h *Hub) tellAdmins(who store.User, second, ip string) {
	var admins []store.User
	h.db.View(func(s *store.State) {
		for _, x := range s.Users {
			if x.ID != who.ID && x.HubRole() == "admin" && x.ResetVia != nil {
				admins = append(admins, *x)
			}
		}
	})
	for _, a := range admins {
		summary := who.Login + " reset their password with a reset link from " + orWord(ip, "an unknown address") + " (2-step: " + second +
			"). Every session of that account was signed out. Not expected? Check the audit log."
		if _, why := h.sendToOwn(a, "🛡️", "Security: "+who.Login+"'s password was reset", summary, "", false); why != "" {
			log.Printf("could not tell %s about the reset of %s: %s", a.Login, who.Login, why)
		}
	}
}

// recentResets are the password resets of the last 7 days, for the admin
// popup. Each is {time, login, how, ip}.
func (h *Hub) recentResets(self string) []map[string]any {
	since := time.Now().Add(-7 * 24 * time.Hour)
	out := []map[string]any{}
	for _, a := range h.db.ListAudit(func(a store.Audit) bool {
		return a.Action == "user.password.reset" && a.Time.After(since) && a.User != self
	}, 5) {
		login, how, _ := strings.Cut(a.Target, " · ")
		out = append(out, map[string]any{"time": a.Time, "login": login, "how": how, "ip": a.IP})
	}
	return out
}

// ---------- the reset channel on the Account page ----------

func (h *Hub) resetViaView(u *store.User) map[string]any {
	opts := []map[string]string{}
	var cur map[string]string
	h.db.View(func(s *store.State) {
		for _, c := range s.Credentials {
			if c.Kind == "telegram" || c.Kind == "email" {
				opts = append(opts, map[string]string{"id": c.ID, "name": c.Name, "kind": c.Kind})
			}
		}
		if x := userByID(s, u.ID); x != nil && x.ResetVia != nil {
			kind := ""
			if c := credByID(s, x.ResetVia.CredID); c != nil {
				kind = c.Kind
			}
			cur = map[string]string{"credId": x.ResetVia.CredID, "chatId": x.ResetVia.ChatID, "kind": kind}
		}
	})
	return map[string]any{"options": opts, "current": cur, "email": u.Email, "password": u.Allows("password") && u.PassHash != ""}
}

// GET /api/me/reset-via
func (h *Hub) getResetVia(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, 200, h.resetViaView(u))
}

// checkResetVia checks a picked credential and chat for u.
func (h *Hub) checkResetVia(u *store.User, credID, chat string) (*store.ResetVia, error) {
	if credID == "" {
		return nil, nil
	}
	var kind string
	h.db.View(func(s *store.State) {
		if c := credByID(s, credID); c != nil {
			kind = c.Kind
		}
	})
	switch kind {
	case "telegram":
		chat = strings.TrimSpace(chat)
		if strings.HasPrefix(chat, "-") {
			return nil, fmt.Errorf("that is a group or channel (its ID starts with -): use your own private chat with the bot, so nobody else can read the link")
		}
		if !tgChatID.MatchString(chat) {
			return nil, fmt.Errorf("enter your Telegram chat ID: the number the bot sees for your private chat with it")
		}
		return &store.ResetVia{CredID: credID, ChatID: chat}, nil
	case "email":
		if !validEmail(u.Email) {
			return nil, fmt.Errorf("your account has no email address: ask an admin to add one")
		}
		return &store.ResetVia{CredID: credID}, nil
	case "":
		return nil, fmt.Errorf("that credential no longer exists")
	}
	return nil, fmt.Errorf("reset messages can go by Telegram or email only")
}

// PUT /api/me/reset-via {credId, chatId, password}: choose where reset links
// go. It needs the current password, so an unattended open browser cannot
// point the account's resets somewhere else.
func (h *Hub) setResetVia(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ CredID, ChatID, Password string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	if u.Allows("password") && u.PassHash != "" {
		if h.hit("pw|"+u.ID, 10, 15*time.Minute) {
			fail(w, 429, "too many attempts, try later")
			return
		}
		if !checkPassword(b.Password, u.PassHash) {
			fail(w, 403, "your current password is wrong")
			return
		}
	}
	via, err := h.checkResetVia(u, b.CredID, b.ChatID)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	h.db.Update(func(s *store.State) {
		if x := userByID(s, u.ID); x != nil {
			x.ResetVia = via
		}
	})
	what := "off"
	if via != nil {
		what = "on"
	}
	h.audit(r, u.Login, "user.resetvia", "reset messages "+what)
	writeJSON(w, 200, h.resetViaView(u))
}

// POST /api/me/reset-via/test {credId, chatId}: a test message, before saving.
func (h *Hub) testResetVia(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ CredID, ChatID string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	if h.hit("resettest|"+u.ID, 5, 15*time.Minute) {
		fail(w, 429, "too many test messages, try again in 15 minutes")
		return
	}
	via, err := h.checkResetVia(u, b.CredID, b.ChatID)
	if err != nil || via == nil {
		if err == nil {
			err = fmt.Errorf("choose a credential")
		}
		fail(w, 400, err.Error())
		return
	}
	cp := *u
	cp.ResetVia = via
	label, why := h.sendToOwn(cp, "🔔", "Dockup reset messages work",
		"Password reset links for "+u.Login+" will come here.", "", false)
	if label == "" {
		fail(w, 400, "Not sent. "+why)
		return
	}
	writeJSON(w, 200, map[string]string{"via": label})
}
