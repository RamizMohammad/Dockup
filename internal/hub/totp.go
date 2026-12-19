package hub

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Authenticator apps (TOTP, RFC 6238): SHA-1, 6 digits, a new code every 30
// seconds, one step of clock drift either way. A code is accepted once. The
// secret is sealed like every other stored secret, recovery codes are kept
// only as hashes. After a password or provider sign-in the browser holds a
// short-lived "waiting for the code" cookie and gets a session only once a
// code is given. A passkey sign-in needs no code: the passkey already checks
// the device and the person's PIN, fingerprint or face.

const (
	totpPeriod    = 30
	mfaCookie     = "dockup_mfa"
	mfaWait       = 5 * time.Minute
	recoveryCount = 10
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

type totpPending struct {
	secret string // base32
	exp    time.Time
}

type mfaPending struct {
	uid    string
	method string
	exp    time.Time
	tries  int
}

func totpCode(key []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	m := hmac.New(sha1.New, key)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", v%1000000)
}

// totpMatch returns the time step that code belongs to, within one step of
// now and later than last, or 0 when it does not match.
func totpMatch(key []byte, code string, last int64, now time.Time) int64 {
	code = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, code)
	if len(code) != 6 {
		return 0
	}
	cur := now.Unix() / totpPeriod
	for _, st := range []int64{cur, cur - 1, cur + 1} {
		if st > last && subtle.ConstantTimeCompare([]byte(totpCode(key, st)), []byte(code)) == 1 {
			return st
		}
	}
	return 0
}

// recovery codes look like 3f9a-c210-7be4: 48 random bits each.
func newRecoveryCodes() (plain, hashes []string) {
	for i := 0; i < recoveryCount; i++ {
		raw := make([]byte, 6)
		rand.Read(raw)
		c := hex.EncodeToString(raw)
		plain = append(plain, c[:4]+"-"+c[4:8]+"-"+c[8:])
		hashes = append(hashes, store.Hash("recovery:"+c))
	}
	return
}

func normRecovery(v string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
			return r
		case r >= 'A' && r <= 'F':
			return r + 'a' - 'A'
		}
		return -1
	}, v)
}

func userByID(s *store.State, id string) *store.User {
	for _, u := range s.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

// useSecondFactor checks an authenticator code or a recovery code for uid
// and uses it up. left is how many recovery codes remain.
func (h *Hub) useSecondFactor(uid, code string) (ok, recovery bool, left int) {
	now := time.Now()
	h.db.Mutate(func(s *store.State) bool {
		u := userByID(s, uid)
		if u == nil || !u.HasTOTP() {
			return false
		}
		if sec, err := h.db.Open(u.TOTP.SecretEnc); err == nil {
			if key, err := b32.DecodeString(sec); err == nil {
				if st := totpMatch(key, code, u.TOTP.LastStep, now); st != 0 {
					u.TOTP.LastStep = st
					ok, left = true, len(u.TOTP.Recovery)
					return true
				}
			}
		}
		if rc := normRecovery(code); len(rc) == 12 {
			hash := store.Hash("recovery:" + rc)
			for i, x := range u.TOTP.Recovery {
				if subtle.ConstantTimeCompare([]byte(x), []byte(hash)) == 1 {
					u.TOTP.Recovery = append(u.TOTP.Recovery[:i:i], u.TOTP.Recovery[i+1:]...)
					ok, recovery, left = true, true, len(u.TOTP.Recovery)
					return true
				}
			}
		}
		return false
	})
	return
}

// ---------- setting it up on the Account page ----------

// POST /api/me/totp/setup: a new secret, shown as a QR code and as text. It
// is kept in memory for 10 minutes until a code from the app confirms it.
func (h *Hub) totpSetup(w http.ResponseWriter, r *http.Request, u *store.User) {
	if u.HasTOTP() {
		fail(w, 409, "the authenticator app is already on: turn it off first to set up a new one")
		return
	}
	raw := make([]byte, 20)
	rand.Read(raw)
	sec := b32.EncodeToString(raw)
	h.mu.Lock()
	h.totpPend[u.ID] = totpPending{secret: sec, exp: time.Now().Add(10 * time.Minute)}
	h.mu.Unlock()
	account := u.Login + " (" + h.instanceName(r) + ")"
	uri := "otpauth://totp/" + url.PathEscape("Dockup:"+account) + "?" + url.Values{
		"secret": {sec}, "issuer": {"Dockup"}, "algorithm": {"SHA1"}, "digits": {"6"}, "period": {"30"}}.Encode()
	img := ""
	if c, err := qr.Encode(uri, qr.M); err == nil {
		c.Scale = 6
		img = "data:image/png;base64," + base64.StdEncoding.EncodeToString(c.PNG())
	}
	grouped := []string{}
	for i := 0; i < len(sec); i += 4 {
		grouped = append(grouped, sec[i:min(i+4, len(sec))])
	}
	writeJSON(w, 200, map[string]any{"secret": strings.Join(grouped, " "), "uri": uri, "qr": img, "account": account})
}

// POST /api/me/totp {code}: turns the app on once its first code matches.
// Returns the recovery codes, shown once.
func (h *Hub) totpEnable(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ Code string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	if h.hit("totp|"+u.ID, 10, 15*time.Minute) {
		fail(w, 429, "too many attempts, try again in 15 minutes")
		return
	}
	h.mu.Lock()
	p, ok := h.totpPend[u.ID]
	h.mu.Unlock()
	if !ok || time.Now().After(p.exp) {
		fail(w, 400, "the setup timed out: start again")
		return
	}
	key, _ := b32.DecodeString(p.secret)
	st := totpMatch(key, b.Code, 0, time.Now())
	if st == 0 {
		fail(w, 400, "that code does not match: check the time on your phone and try the newest code")
		return
	}
	plain, hashes := newRecoveryCodes()
	enc := h.db.Seal(p.secret)
	cur := sessionID(r)
	var err error
	h.db.Update(func(s *store.State) {
		x := userByID(s, u.ID)
		if x == nil {
			err = errors.New("account not found")
			return
		}
		if x.HasTOTP() {
			err = errors.New("the authenticator app is already on")
			return
		}
		x.TOTP = &store.TOTP{SecretEnc: enc, Enabled: time.Now(), LastStep: st, Recovery: hashes}
		for _, se := range s.Sessions {
			if se.ID == cur {
				se.MFA = true
			}
		}
	})
	if err != nil {
		fail(w, 409, err.Error())
		return
	}
	h.mu.Lock()
	delete(h.totpPend, u.ID)
	h.mu.Unlock()
	h.clearHits("totp|" + u.ID)
	h.audit(r, u.Login, "user.totp.on", u.Login)
	writeJSON(w, 200, map[string]any{"ok": true, "recovery": plain})
}

// POST /api/me/totp/disable {code}: turns the app off. Needs a current code
// or a recovery code, so an unattended open browser cannot do it.
func (h *Hub) totpDisable(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !h.checkCodeBody(w, r, u) {
		return
	}
	h.db.Update(func(s *store.State) {
		if x := userByID(s, u.ID); x != nil {
			x.TOTP = nil
		}
	})
	h.audit(r, u.Login, "user.totp.off", u.Login)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /api/me/totp/recovery {code}: new recovery codes; the old ones stop
// working.
func (h *Hub) totpRecovery(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !h.checkCodeBody(w, r, u) {
		return
	}
	plain, hashes := newRecoveryCodes()
	h.db.Update(func(s *store.State) {
		if x := userByID(s, u.ID); x != nil && x.TOTP != nil {
			x.TOTP.Recovery = hashes
		}
	})
	h.audit(r, u.Login, "user.totp.recovery", u.Login)
	writeJSON(w, 200, map[string]any{"ok": true, "recovery": plain})
}

func (h *Hub) checkCodeBody(w http.ResponseWriter, r *http.Request, u *store.User) bool {
	var b struct{ Code string }
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return false
	}
	if !u.HasTOTP() {
		fail(w, 400, "the authenticator app is not on")
		return false
	}
	if h.limited("totp|"+u.ID, 10) {
		fail(w, 429, "too many attempts, try again in 15 minutes")
		return false
	}
	if ok, _, _ := h.useSecondFactor(u.ID, b.Code); !ok {
		h.hit("totp|"+u.ID, 10, 15*time.Minute)
		fail(w, 403, "that code does not match")
		return false
	}
	h.clearHits("totp|" + u.ID)
	return true
}

// ---------- the second step of signing in ----------

// startMFA remembers that uid passed the first step with method, and gives
// the browser a cookie for the code step.
func (h *Hub) startMFA(w http.ResponseWriter, r *http.Request, uid, method string) error {
	raw := make([]byte, 32)
	rand.Read(raw)
	tok := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	h.mu.Lock()
	if len(h.mfaPend) >= maxPendingLogins {
		for k, p := range h.mfaPend {
			if now.After(p.exp) {
				delete(h.mfaPend, k)
			}
		}
	}
	if len(h.mfaPend) >= maxPendingLogins {
		h.mu.Unlock()
		return errors.New("too many sign-ins in progress, try again in a few minutes")
	}
	h.mfaPend[store.Hash(tok)] = &mfaPending{uid: uid, method: method, exp: now.Add(mfaWait)}
	h.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: mfaCookie, Value: tok, Path: "/", MaxAge: int(mfaWait.Seconds()), HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: h.secureCookie(r)})
	return nil
}

// pendingMFA returns the sign-in waiting for a code in this browser.
func (h *Hub) pendingMFA(r *http.Request) (string, *mfaPending) {
	c, err := r.Cookie(mfaCookie)
	if err != nil || c.Value == "" {
		return "", nil
	}
	key := store.Hash(c.Value)
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.mfaPend[key]
	if p == nil || time.Now().After(p.exp) {
		return "", nil
	}
	cp := *p
	return key, &cp
}

// dropMFA forgets this browser's waiting sign-in.
func (h *Hub) dropMFA(w http.ResponseWriter, r *http.Request) {
	if key, _ := h.pendingMFA(r); key != "" {
		h.mu.Lock()
		delete(h.mfaPend, key)
		h.mu.Unlock()
	}
	if _, err := r.Cookie(mfaCookie); err == nil {
		http.SetCookie(w, &http.Cookie{Name: mfaCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
			SameSite: http.SameSiteLaxMode, Secure: h.secureCookie(r)})
	}
}

// mfaState is what the sign-in page needs to ask for the code.
func (h *Hub) mfaState(r *http.Request) map[string]any {
	_, p := h.pendingMFA(r)
	if p == nil {
		return nil
	}
	out := map[string]any{"expires": p.exp, "method": p.method}
	h.db.View(func(s *store.State) {
		if u := userByID(s, p.uid); u != nil {
			out["name"] = firstNonEmpty(u.Name, u.Login)
			out["avatar"] = u.Avatar
			out["recovery"] = u.TOTP != nil && len(u.TOTP.Recovery) > 0
		}
	})
	if prov := h.provider(p.method); prov != nil {
		out["methodLabel"] = prov.Label
	} else {
		out["methodLabel"] = "Password"
	}
	return out
}

// POST /api/login/mfa {code}: the authenticator or a recovery code finishes
// a sign-in that passed the first step.
func (h *Hub) handleMFA(w http.ResponseWriter, r *http.Request) {
	if h.hit("ip|"+h.clientIP(r), 30, 10*time.Minute) {
		fail(w, 429, "too many attempts, try later")
		return
	}
	key, p := h.pendingMFA(r)
	if p == nil {
		h.dropMFA(w, r)
		fail(w, 401, "the sign-in timed out: start again")
		return
	}
	var b struct{ Code string }
	if readJSON(r, &b) != nil || strings.TrimSpace(b.Code) == "" {
		fail(w, 400, "enter the code from your authenticator app")
		return
	}
	login := ""
	h.db.View(func(s *store.State) {
		if u := userByID(s, p.uid); u != nil {
			login = u.Login
		}
	})
	if h.limited("mfa|"+p.uid, 10) {
		fail(w, 429, "too many wrong codes: try again in 15 minutes")
		return
	}
	ok, rec, left := h.useSecondFactor(p.uid, b.Code)
	if !ok {
		h.hit("mfa|"+p.uid, 10, 15*time.Minute)
		h.audit(r, login, "login.failed", "authenticator code")
		h.mu.Lock()
		over := false
		if x := h.mfaPend[key]; x != nil {
			x.tries++
			if x.tries >= 5 {
				delete(h.mfaPend, key)
				over = true
			}
		}
		h.mu.Unlock()
		if over {
			h.dropMFA(w, r)
			fail(w, 401, "too many wrong codes: sign in again")
			return
		}
		fail(w, 403, "that code does not match")
		return
	}
	// the first step's method must still be allowed
	allowed := false
	h.db.View(func(s *store.State) {
		if u := userByID(s, p.uid); u != nil {
			allowed = u.Allows(p.method)
		}
	})
	h.mu.Lock()
	delete(h.mfaPend, key)
	h.mu.Unlock()
	h.dropMFA(w, r)
	if !allowed {
		fail(w, 401, "this way of signing in is no longer allowed for your account")
		return
	}
	h.clearHits("mfa|" + p.uid)
	h.openSession(w, r, p.uid, p.method, true)
	how := "authenticator code"
	if rec {
		how = fmt.Sprintf("recovery code, %d left", left)
	}
	h.audit(r, login, "login", p.method+" + "+how)
	writeJSON(w, 200, map[string]any{"ok": true, "recovery": rec, "left": left})
}

// POST /api/login/mfa/cancel: back to the first step.
func (h *Hub) cancelMFA(w http.ResponseWriter, r *http.Request) {
	h.dropMFA(w, r)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
