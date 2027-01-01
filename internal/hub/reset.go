package hub

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"math/big"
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
// reset code for an account that signs in with a password, and the same
// panel then asks for that code and the new password:
//
//   - The code is written to a file in <data>/password-reset/ (folder 0700,
//     file 0600): only someone with access to the server can read it.
//   - It is also sent to the person's own reset channel when they set one on
//     their Account page (their private chat with a saved Telegram bot, or
//     their own email address through a saved email credential). It never
//     goes to a project's alert channels, which are often shared groups.
//   - With no channel, or when sending fails, it is printed in the hub log.
//   - If the account has an authenticator app, the reset page asks for its
//     code (or a recovery code) as well, unless DOCKUP_DEV_MODE=1.
//
// The code works once, for 15 minutes, and only for the account it was made
// for; only its SHA-256 is kept, in memory. A new request replaces the old
// code. The sign-in page answers the same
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
	via        string // how the code was delivered, shown in the panel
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

// Reset codes look like K7QM-2XPA-9RTD: 12 characters from an alphabet
// without look-alikes (no 0/O, 1/I/L), about 59 random bits.
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func newResetCode() string {
	b := make([]byte, 0, 14)
	for i := 0; i < 12; i++ {
		if i == 4 || i == 8 {
			b = append(b, '-')
		}
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		b = append(b, codeAlphabet[n.Int64()])
	}
	return string(b)
}

// normCode keeps the letters and digits of a typed code, in upper case.
func normCode(v string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'A' && r <= 'Z':
			return r
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		}
		return -1
	}, v)
}

func resetKey(code string) string { return store.Hash("reset:" + normCode(code)) }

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
// codes lived in memory and no longer work.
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
	for k, t := range h.resetTix {
		if now.After(t.exp) {
			delete(h.resetTix, k)
		}
	}
}

func (h *Hub) forgotAnswer() map[string]any {
	return map[string]any{"ok": true, "minutes": int(resetTTL.Minutes()), "folder": h.resetFolder(), "commands": h.resetCommands()}
}

// POST /api/login/forgot {login}: makes a reset code. The answer is the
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
	// three codes per account per 15 minutes; past that the answer stays
	// the same, so it tells nothing
	if h.hit("forgotacct|"+u.ID, 3, 15*time.Minute) {
		log.Printf("password reset for %s: too many requests, the last code still works", u.Login)
		writeJSON(w, 200, answer)
		return
	}
	code := newResetCode()
	if err := os.MkdirAll(h.resetFolder(), 0o700); err == nil {
		os.Chmod(h.resetFolder(), 0o700)
	}
	file := filepath.Join(h.resetFolder(), u.ID+".txt")
	exp := time.Now().Add(resetTTL)
	h.mu.Lock()
	for k, p := range h.resetPend { // one code per account: a new one replaces the old
		if p.uid == u.ID {
			h.dropResetLocked(k)
		}
	}
	h.resetPend[resetKey(code)] = &resetPending{uid: u.ID, login: u.Login, file: file, exp: exp, via: "the reset file on the server"}
	h.mu.Unlock()

	second := "none: this account has no authenticator app"
	switch {
	case u.HasTOTP() && h.cfg.DevMode:
		second = "skipped: DOCKUP_DEV_MODE=1 is set, so the authenticator code is not asked for"
	case u.HasTOTP():
		second = "the sign-in page asks for this account's authenticator code (or a recovery code) as well"
	}
	body := "Dockup password reset\n\n" +
		"Account:  " + u.Login + "\n" +
		"Code:     " + code + "\n" +
		"Expires:  " + exp.UTC().Format("2006-01-02 15:04 MST") + " (works once, only for this account)\n" +
		"2-step:   " + second + "\n\n" +
		"Type the code on the sign-in page, in the reset panel that opened after Forgot password.\n" +
		"Dockup deletes this file when the code is used or expires. Didn't ask for it? Ignore it;\n" +
		"your password stays as it is.\n"
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		log.Printf("password reset for %s: could not write %s: %v", u.Login, file, err)
	} else {
		os.Chmod(file, 0o600)
	}
	h.audit(r, u.Login, "user.password.forgot", "reset code made, valid 15 minutes")
	// deliver in the background, so the answer takes the same time for
	// every name
	go h.deliverReset(*u, resetKey(code), code, file, exp)
	writeJSON(w, 200, answer)
}

// deliverReset sends the code to the account's own reset channel, or prints
// it in the log when there is none or it fails.
func (h *Hub) deliverReset(u store.User, key, code string, file string, exp time.Time) {
	via, why := h.sendToOwn(u, "🔑", "Password reset code for "+u.Login,
		"Someone asked to reset your Dockup password. Type this code in the reset panel on the sign-in page. It works once, until "+
			exp.UTC().Format("15:04 MST")+". Didn't ask for it? Ignore this message.", code)
	if via == "" {
		if why != "" {
			why = " (" + why + ")"
		}
		log.Printf("password reset code for %s, works once for 15 minutes: %s   (also in %s)%s", u.Login, code, file, why)
		via = "the hub log"
		if why != "" {
			via += why
		}
	} else {
		log.Printf("password reset for %s: code sent by %s (also in %s)", u.Login, via, file)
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

// sendToOwn sends a message, with an optional reset code, to the account's
// own reset channel. via is "" when nothing was sent; why says why.
func (h *Hub) sendToOwn(u store.User, emoji, head, summary, code string) (via, why string) {
	a, label, why := h.ownTarget(u)
	if label == "" {
		return "", why
	}
	sec, err := h.openAlert(a)
	if err != nil {
		return "", label + ": " + err.Error()
	}
	m := alertMsg{Event: "security", Emoji: emoji, Head: head, Summary: summary, When: time.Now()}
	if code != "" {
		m.Fields = []alertField{{Label: "Reset code", Value: code, Code: true}}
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

const resetGone = "this reset has expired or was already used: start again with Forgot password"

// resetTicket is what the code step hands the panel: the right to set a new
// password for one account for 10 minutes, once.
type resetTicket struct {
	uid, login string
	method     string // reset code | authenticator code | recovery code, N left
	key        string // the reset code's key, when a reset code was used
	exp        time.Time
	tries      int // wrong authenticator codes on the password step
}

const ticketTTL = 10 * time.Minute

// POST /api/login/reset/check {login, code}: the code step. It takes the
// reset code from the server, or, for an account with an authenticator app,
// a current code from the app (or a recovery code). Either opens the
// password step; a wrong code looks the same whether or not the account
// exists or has an app.
func (h *Hub) handleResetCheck(w http.ResponseWriter, r *http.Request) {
	var b struct{ Login, Code string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	name := strings.ToLower(strings.TrimSpace(b.Login))
	code := strings.TrimSpace(b.Code)
	n := len(normCode(code))
	if name == "" || (n != 12 && n != 6) {
		fail(w, 400, "enter your username and the code: the 12-character reset code from the server, or the 6-digit code from your authenticator app")
		return
	}
	ip := h.clientIP(r)
	if h.limited("resetcode|"+name, 10) || h.limited("resetcodeip|"+ip, 20) {
		fail(w, 429, "too many wrong codes: try again in 15 minutes")
		return
	}
	var t *resetTicket
	via := ""
	if n == 12 {
		if key, p := h.findReset(name, code); p != nil {
			t = &resetTicket{uid: p.uid, login: p.login, method: "reset code", key: key}
			via = p.via
		}
	}
	if t == nil {
		// the authenticator app (or a recovery code) in place of the reset code
		var u *store.User
		h.db.View(func(s *store.State) {
			for _, x := range s.Users {
				if (strings.EqualFold(x.Login, name) || (x.Email != "" && strings.EqualFold(x.Email, name))) &&
					x.Allows("password") && x.PassHash != "" && x.HasTOTP() {
					cp := *x
					u = &cp
					return
				}
			}
		})
		// wrong codes here count on their own key, so a stranger cannot
		// lock the account's normal 2-step sign-in from this page
		if u != nil && !h.limited("mfa|"+u.ID, 10) && !h.limited("resetmfa|"+u.ID, 10) {
			if ok, rec, left := h.useSecondFactor(u.ID, code); ok {
				h.clearHits("resetmfa|" + u.ID)
				t = &resetTicket{uid: u.ID, login: u.Login, method: "authenticator code"}
				via = "your authenticator app, in place of the reset code"
				if rec {
					t.method = fmt.Sprintf("recovery code, %d left", left)
					via = "a recovery code, in place of the reset code"
				}
			} else {
				h.hit("resetmfa|"+u.ID, 10, 15*time.Minute)
			}
		}
	}
	if t == nil {
		h.hit("resetcode|"+name, 10, 15*time.Minute)
		h.hit("resetcodeip|"+ip, 20, 15*time.Minute)
		fail(w, 403, "that code does not match or has expired: a reset code works once, for 15 minutes, and an authenticator code only for an account that has the app turned on")
		return
	}
	h.clearHits("resetcode|" + name)
	raw := make([]byte, 32)
	rand.Read(raw)
	tok := base64.RawURLEncoding.EncodeToString(raw)
	t.exp = time.Now().Add(ticketTTL)
	h.mu.Lock()
	for k, x := range h.resetTix { // one open password step per account
		if x.uid == t.uid {
			delete(h.resetTix, k)
		}
	}
	h.resetTix[store.Hash(tok)] = t
	h.mu.Unlock()
	out := map[string]any{"ticket": tok, "login": t.login, "expires": t.exp, "via": via, "dev": h.cfg.DevMode, "method": t.method}
	h.db.View(func(s *store.State) {
		if u := userByID(s, t.uid); u != nil {
			usedApp := t.key == ""
			out["name"] = firstNonEmpty(u.Name, u.Login)
			out["code"] = u.HasTOTP() && !h.cfg.DevMode && !usedApp
			out["skipped"] = u.HasTOTP() && h.cfg.DevMode && !usedApp
			out["recovery"] = u.TOTP != nil && len(u.TOTP.Recovery) > 0
			out["passkeys"] = len(u.Passkeys)
		}
	})
	h.audit(r, t.login, "user.password.reset.code", "code step passed with "+t.method)
	writeJSON(w, 200, out)
}

// findReset returns the pending reset that code opens for the account named
// name (its login or email), if it still works.
func (h *Hub) findReset(name, code string) (string, *resetPending) {
	key := resetKey(code)
	var p *resetPending
	h.mu.Lock()
	if x := h.resetPend[key]; x != nil {
		if time.Now().After(x.exp) {
			h.dropResetLocked(key)
		} else {
			cp := *x
			p = &cp
		}
	}
	h.mu.Unlock()
	if p == nil {
		return "", nil
	}
	match := false
	h.db.View(func(s *store.State) {
		if u := userByID(s, p.uid); u != nil {
			match = strings.EqualFold(u.Login, name) || (u.Email != "" && strings.EqualFold(u.Email, name))
		}
	})
	if !match {
		return "", nil
	}
	return key, p
}

// POST /api/login/reset {ticket, password, totp}: sets the new password.
// After a reset code, an account with an authenticator app gives its code
// here as well; after the app's code, it is not asked again.
func (h *Hub) handleReset(w http.ResponseWriter, r *http.Request) {
	if h.hit("ip|"+h.clientIP(r), 30, 10*time.Minute) {
		fail(w, 429, "too many attempts, try later")
		return
	}
	var b struct{ Ticket, Password, TOTP string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	tkey := store.Hash(strings.TrimSpace(b.Ticket))
	h.mu.Lock()
	var t *resetTicket
	if x := h.resetTix[tkey]; x != nil && time.Now().Before(x.exp) && (x.key == "" || h.resetPend[x.key] != nil) {
		cp := *x
		t = &cp
	}
	h.mu.Unlock()
	if t == nil || strings.TrimSpace(b.Ticket) == "" {
		fail(w, 410, resetGone)
		return
	}
	if len(b.Password) < 10 {
		fail(w, 400, "use at least 10 characters")
		return
	}
	var u *store.User
	h.db.View(func(s *store.State) {
		if x := userByID(s, t.uid); x != nil && x.Allows("password") {
			cp := *x
			u = &cp
		}
	})
	if u == nil {
		h.mu.Lock()
		delete(h.resetTix, tkey)
		h.mu.Unlock()
		fail(w, 410, resetGone)
		return
	}
	how := t.method
	if t.key != "" { // a reset code: the authenticator app, when the account has one
		switch {
		case !u.HasTOTP():
			how += ", no authenticator on the account"
		case h.cfg.DevMode:
			how += ", authenticator skipped (DOCKUP_DEV_MODE)"
		default:
			if strings.TrimSpace(b.TOTP) == "" {
				fail(w, 400, "enter the code from your authenticator app")
				return
			}
			if h.limited("mfa|"+u.ID, 10) {
				fail(w, 429, "too many wrong codes: try again in 15 minutes")
				return
			}
			ok, rec, left := h.useSecondFactor(u.ID, b.TOTP)
			if !ok {
				h.hit("mfa|"+u.ID, 10, 15*time.Minute)
				h.audit(r, u.Login, "user.password.reset.failed", "wrong authenticator code in the reset panel")
				h.mu.Lock()
				over := false
				if x := h.resetTix[tkey]; x != nil {
					x.tries++
					if x.tries >= 5 {
						delete(h.resetTix, tkey)
						h.dropResetLocked(t.key)
						over = true
					}
				}
				h.mu.Unlock()
				if over {
					fail(w, 410, "too many wrong authenticator codes: this reset code no longer works, ask for a new one")
					return
				}
				fail(w, 403, "that authenticator code does not match")
				return
			}
			h.clearHits("mfa|" + u.ID)
			how += ", authenticator code"
			if rec {
				how += fmt.Sprintf(" (recovery code, %d left)", left)
			}
		}
	}
	nh := hashPassword(b.Password) // slow: outside the store lock
	h.mu.Lock()
	if h.resetTix[tkey] == nil { // used by another request meanwhile
		h.mu.Unlock()
		fail(w, 410, resetGone)
		return
	}
	delete(h.resetTix, tkey)
	for k, p := range h.resetPend { // every open reset code of the account ends
		if p.uid == u.ID {
			h.dropResetLocked(k)
		}
	}
	for k, m := range h.mfaPend { // sign-ins waiting for a code
		if m.uid == u.ID {
			delete(h.mfaPend, k)
		}
	}
	name := strings.ToLower(u.Login)
	for k := range h.logins { // lift the lockout from the old password
		if k == "acct|"+name || strings.HasPrefix(k, "acctip|"+name+"|") || k == "resetcode|"+name {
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
	h.audit(r, u.Login, "user.password.reset", u.Login+" · "+how)
	log.Printf("password of %s was reset (%s); every session of it was signed out", u.Login, how)
	go h.tellAdmins(*u, how, h.clientIP(r))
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
		summary := who.Login + " reset their password from " + orWord(ip, "an unknown address") + " (" + second +
			"). Every session of that account was signed out. Not expected? Check the audit log."
		if _, why := h.sendToOwn(a, "🛡️", "Security: "+who.Login+"'s password was reset", summary, ""); why != "" {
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
			return nil, fmt.Errorf("that is a group or channel (its ID starts with -): use your own private chat with the bot, so nobody else can read the code")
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

// PUT /api/me/reset-via {credId, chatId, password}: choose where reset codes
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
		"Password reset codes for "+u.Login+" will come here.", "")
	if label == "" {
		fail(w, 400, "Not sent. "+why)
		return
	}
	writeJSON(w, 200, map[string]string{"via": label})
}
