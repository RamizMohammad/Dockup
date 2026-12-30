package hub

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Passkeys (WebAuthn). The relying party is the hub's own address: its host
// name is the RP ID and its scheme, host and port the origin, both taken from
// DOCKUP_URL (or the request when that is unset). Browsers only offer
// passkeys on https:// pages, or http://localhost, and never for a bare IP
// address. Registration asks for no attestation: the browser reports the new
// key (getPublicKey) and Dockup checks that the authenticator data belongs to
// this hub, that the person was verified (PIN, fingerprint or face) and that
// the challenge is the one it handed out. Every sign-in is checked against
// the stored key with the standard library (ES256, EdDSA, RS256).

const (
	passkeyWait = 5 * time.Minute
	maxPasskeys = 20
	coseES256   = -7
	coseEdDSA   = -8
	coseRS256   = -257
)

var b64u = base64.RawURLEncoding

type wanChallenge struct {
	uid  string // registration: who asked; sign-in: ""
	kind string // "create" | "get"
	exp  time.Time
}

// rp returns the RP ID and origin for passkeys, or why they cannot work here.
func (h *Hub) rp(r *http.Request) (id, origin string, err error) {
	u, perr := url.Parse(h.baseURL(r))
	if perr != nil || u.Host == "" {
		return "", "", errors.New("set DOCKUP_URL to this hub's address to use passkeys")
	}
	host := u.Hostname()
	if net.ParseIP(host) != nil {
		return "", "", errors.New("passkeys need a domain name, not an IP address: open Dockup at its domain (DOCKUP_URL)")
	}
	if u.Scheme != "https" && host != "localhost" {
		return "", "", errors.New("passkeys need HTTPS: put Dockup behind TLS and set DOCKUP_URL=https://your.domain")
	}
	return host, u.Scheme + "://" + u.Host, nil
}

func (h *Hub) newChallenge(uid, kind string) (string, error) {
	raw := make([]byte, 32)
	rand.Read(raw)
	c := b64u.EncodeToString(raw)
	now := time.Now()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.wanChal) >= maxPendingLogins {
		for k, ch := range h.wanChal {
			if now.After(ch.exp) {
				delete(h.wanChal, k)
			}
		}
	}
	if len(h.wanChal) >= maxPendingLogins {
		return "", errors.New("too many passkey requests in progress, try again in a few minutes")
	}
	h.wanChal[c] = wanChallenge{uid: uid, kind: kind, exp: now.Add(passkeyWait)}
	return c, nil
}

// takeChallenge uses up challenge c; it must be of kind and, for a
// registration, belong to uid.
func (h *Hub) takeChallenge(c, kind, uid string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.wanChal[c]
	delete(h.wanChal, c)
	return ok && ch.kind == kind && ch.uid == uid && time.Now().Before(ch.exp)
}

// checkClientData verifies the browser's clientDataJSON and returns its
// challenge.
func checkClientData(raw []byte, typ, origin string) (string, error) {
	var cd struct {
		Type        string `json:"type"`
		Challenge   string `json:"challenge"`
		Origin      string `json:"origin"`
		CrossOrigin bool   `json:"crossOrigin"`
	}
	if json.Unmarshal(raw, &cd) != nil || cd.Type != typ {
		return "", errors.New("the browser sent an unexpected passkey response")
	}
	if cd.Origin != origin || cd.CrossOrigin {
		return "", errors.New("the passkey response came from " + cd.Origin + ", not " + origin + ": open Dockup at its DOCKUP_URL")
	}
	return cd.Challenge, nil
}

// checkAuthData verifies authenticator data for rpID: the person was present
// and verified. It returns the signature counter.
func checkAuthData(ad []byte, rpID string, attested bool) (uint32, error) {
	if len(ad) < 37 {
		return 0, errors.New("the passkey response is too short")
	}
	want := sha256.Sum256([]byte(rpID))
	if subtle.ConstantTimeCompare(ad[:32], want[:]) != 1 {
		return 0, errors.New("this passkey belongs to another site")
	}
	flags := ad[32]
	if flags&0x01 == 0 {
		return 0, errors.New("the passkey did not confirm you were there")
	}
	if flags&0x04 == 0 {
		return 0, errors.New("the passkey did not check your PIN, fingerprint or face: use one that does")
	}
	if attested && flags&0x40 == 0 {
		return 0, errors.New("the passkey response has no new key")
	}
	return binary.BigEndian.Uint32(ad[33:37]), nil
}

// parseKey checks that the public key matches its COSE algorithm.
func parseKey(der []byte, alg int) (crypto.PublicKey, error) {
	pk, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, errors.New("the passkey's public key could not be read")
	}
	ok := false
	switch k := pk.(type) {
	case *ecdsa.PublicKey:
		ok = alg == coseES256 && k.Curve == elliptic.P256()
	case ed25519.PublicKey:
		ok = alg == coseEdDSA
	case *rsa.PublicKey:
		ok = alg == coseRS256 && k.N.BitLen() >= 2048
	}
	if !ok {
		return nil, errors.New("the passkey uses a key type Dockup does not accept")
	}
	return pk, nil
}

func verifySig(der []byte, alg int, data, sig []byte) bool {
	pk, err := parseKey(der, alg)
	if err != nil {
		return false
	}
	sum := sha256.Sum256(data)
	switch k := pk.(type) {
	case *ecdsa.PublicKey:
		return ecdsa.VerifyASN1(k, sum[:], sig)
	case ed25519.PublicKey:
		return ed25519.Verify(k, data, sig)
	case *rsa.PublicKey:
		return rsa.VerifyPKCS1v15(k, crypto.SHA256, sum[:], sig) == nil
	}
	return false
}

func unb64(v string) []byte {
	b, err := b64u.DecodeString(strings.TrimRight(v, "="))
	if err != nil {
		return nil
	}
	return b
}

// ---------- registering on the Account page ----------

// POST /api/me/passkeys/options: options for navigator.credentials.create.
func (h *Hub) passkeyOptions(w http.ResponseWriter, r *http.Request, u *store.User) {
	rpID, _, err := h.rp(r)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if len(u.Passkeys) >= maxPasskeys {
		fail(w, 400, "you already have the most passkeys allowed: remove one first")
		return
	}
	if h.hit("passkey|"+u.ID, 60, 10*time.Minute) {
		fail(w, 429, "too many attempts, try again in a few minutes")
		return
	}
	c, err := h.newChallenge(u.ID, "create")
	if err != nil {
		fail(w, 503, err.Error())
		return
	}
	exclude := []map[string]any{}
	for _, p := range u.Passkeys {
		exclude = append(exclude, map[string]any{"type": "public-key", "id": p.CredID})
	}
	writeJSON(w, 200, map[string]any{
		"challenge": c,
		"rp":        map[string]string{"id": rpID, "name": "Dockup"},
		"user": map[string]string{"id": b64u.EncodeToString([]byte(u.ID)), "name": u.Login,
			"displayName": firstNonEmpty(u.Name, u.Login)},
		"pubKeyCredParams": []map[string]any{{"type": "public-key", "alg": coseES256}, {"type": "public-key", "alg": coseEdDSA},
			{"type": "public-key", "alg": coseRS256}},
		"timeout":     int(passkeyWait / time.Millisecond),
		"attestation": "none",
		"authenticatorSelection": map[string]any{"residentKey": "required", "requireResidentKey": true,
			"userVerification": "required"},
		"excludeCredentials": exclude,
		// save it in this device's own passkey store (Google Password Manager,
		// iCloud Keychain, Windows Hello) rather than a phone or security key
		"hints": []string{"client-device"},
	})
}

// POST /api/me/passkeys: stores the passkey the browser just created.
func (h *Hub) passkeyCreate(w http.ResponseWriter, r *http.Request, u *store.User) {
	rpID, origin, err := h.rp(r)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	var b struct {
		Name       string `json:"name"`
		ID         string `json:"id"`
		ClientData string `json:"clientDataJSON"`
		AuthData   string `json:"authenticatorData"`
		PublicKey  string `json:"publicKey"`
		Alg        int    `json:"alg"`
	}
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	credID, cdj, ad, der := unb64(b.ID), unb64(b.ClientData), unb64(b.AuthData), unb64(b.PublicKey)
	if len(credID) == 0 || len(credID) > 1023 || cdj == nil || ad == nil || der == nil {
		fail(w, 400, "the browser sent an incomplete passkey: update it and try again")
		return
	}
	chal, err := checkClientData(cdj, "webauthn.create", origin)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if !h.takeChallenge(chal, "create", u.ID) {
		fail(w, 400, "the passkey request timed out: try again")
		return
	}
	count, err := checkAuthData(ad, rpID, true)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	// the attested credential id inside the authenticator data must be the one reported
	if len(ad) < 55 {
		fail(w, 400, "the passkey response is too short")
		return
	}
	n := int(binary.BigEndian.Uint16(ad[53:55]))
	if len(ad) < 55+n || !bytes.Equal(ad[55:55+n], credID) {
		fail(w, 400, "the passkey response does not match its id")
		return
	}
	if _, err := parseKey(der, b.Alg); err != nil {
		fail(w, 400, err.Error())
		return
	}
	name := strings.TrimSpace(b.Name)
	if name == "" {
		name = "Passkey"
	}
	if len(name) > 60 {
		name = name[:60]
	}
	pk := &store.Passkey{ID: store.NewID(), CredID: b64u.EncodeToString(credID), Name: name,
		PubKey: base64.StdEncoding.EncodeToString(der), Alg: b.Alg, SignCount: count, Created: time.Now(),
		AAGUID: aaguidString(ad[37:53])}
	h.db.Update(func(s *store.State) {
		for _, x := range s.Users {
			for _, p := range x.Passkeys {
				if p.CredID == pk.CredID {
					err = errors.New("this passkey is already registered")
					return
				}
			}
		}
		x := userByID(s, u.ID)
		switch {
		case x == nil:
			err = errors.New("account not found")
		case len(x.Passkeys) >= maxPasskeys:
			err = errors.New("you already have the most passkeys allowed")
		default:
			x.Passkeys = append(x.Passkeys, pk)
		}
	})
	if err != nil {
		fail(w, 409, err.Error())
		return
	}
	h.audit(r, u.Login, "user.passkey.add", name)
	writeJSON(w, 200, passkeyView(pk))
}

func passkeyView(p *store.Passkey) map[string]any {
	return map[string]any{"id": p.ID, "name": p.Name, "created": p.Created, "used": p.Used, "savedIn": passkeyStores[p.AAGUID]}
}

// aaguidString formats the 16-byte authenticator id from the attested
// credential data, or "" when the browser hid it (all zeros).
func aaguidString(b []byte) string {
	if len(b) != 16 || bytes.Equal(b, make([]byte, 16)) {
		return ""
	}
	const hx = "0123456789abcdef"
	out := make([]byte, 0, 36)
	for i, c := range b {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out = append(out, '-')
		}
		out = append(out, hx[c>>4], hx[c&15])
	}
	return string(out)
}

// passkeyStores names where a passkey was saved, by authenticator id, so a
// person can tell which browser or password manager offers it.
var passkeyStores = map[string]string{
	"ea9b8d66-4d01-1d21-3ce4-b6b48cb575d4": "Google Password Manager",
	"adce0002-35bc-c60a-648b-0b25f1f05503": "Chrome on this Mac",
	"771b48fd-d3d4-4f74-9232-fc157ab0507a": "Edge on this Mac",
	"b5397666-4885-aa6b-cebf-e52262a439a2": "Chromium on this computer",
	"fbfc3007-154e-4ecc-8c0b-6e020557d7bd": "iCloud Keychain",
	"dd4ec289-e01d-41c9-bb89-70fa845d4bf2": "iCloud Keychain",
	"08987058-cadc-4b81-b6e1-30de50dcbe96": "Windows Hello",
	"9ddd1817-af5a-4672-a2b9-3e3dd95000a9": "Windows Hello",
	"6028b017-b1d4-4c02-b4b3-afcdafc96bb2": "Windows Hello",
	"bada5566-a7aa-401f-bd96-45619a55120d": "1Password",
	"d548826e-79b4-db40-a3d8-11116f7e8349": "Bitwarden",
	"531126d6-e717-415c-9320-3d9aa6981239": "Dashlane",
	"0ea242b4-43c4-4a1b-8b17-dd6d0b6baec6": "Keeper",
	"53414d53-554e-4700-0000-000000000000": "Samsung Pass",
}

// GET /api/me/passkeys
func (h *Hub) listPasskeys(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []map[string]any{}
	for _, p := range u.Passkeys {
		out = append(out, passkeyView(p))
	}
	_, _, err := h.rp(r)
	why := ""
	if err != nil {
		why = err.Error()
	}
	writeJSON(w, 200, map[string]any{"passkeys": out, "unavailable": why})
}

// PUT /api/me/passkeys/{id} {name}: rename.
func (h *Hub) renamePasskey(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ Name string }
	if readJSON(r, &b) != nil || strings.TrimSpace(b.Name) == "" {
		fail(w, 400, "name required")
		return
	}
	name := strings.TrimSpace(b.Name)
	if len(name) > 60 {
		name = name[:60]
	}
	id, found := r.PathValue("id"), false
	h.db.Update(func(s *store.State) {
		if x := userByID(s, u.ID); x != nil {
			if p := x.Passkey(id); p != nil {
				p.Name, found = name, true
			}
		}
	})
	if !found {
		fail(w, 404, "not found")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// DELETE /api/me/passkeys/{id}: removes it and signs out the sessions it
// started.
func (h *Hub) deletePasskey(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, name := r.PathValue("id"), ""
	var err error
	h.db.Update(func(s *store.State) {
		x := userByID(s, u.ID)
		if x == nil {
			return
		}
		out := x.Passkeys[:0:0]
		for _, p := range x.Passkeys {
			if p.ID == id {
				name = p.Name
				continue
			}
			out = append(out, p)
		}
		if name == "" {
			return
		}
		c := *x
		c.Passkeys = out
		if !c.CanSignIn() {
			name, err = "", errors.New("this passkey is your only way to sign in: ask an admin to set up another way first")
			return
		}
		x.Passkeys = out
		if len(x.Passkeys) == 0 {
			x.Passkeys = nil
		}
		so := s.Sessions[:0]
		for _, se := range s.Sessions {
			if se.Method != "passkey:"+id {
				so = append(so, se)
			}
		}
		s.Sessions = so
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if name == "" {
		fail(w, 404, "not found")
		return
	}
	h.audit(r, u.Login, "user.passkey.remove", name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- signing in ----------

// POST /api/login/passkey/options: a challenge for navigator.credentials.get.
// No account is named: the browser offers the passkeys it has for this site.
// The sign-in page asks for one as it opens, so a click can go straight to
// the browser's passkey prompt (Safari wants that within the click).
func (h *Hub) loginPasskeyOptions(w http.ResponseWriter, r *http.Request) {
	if h.hit("pkopt|"+h.clientIP(r), 60, 10*time.Minute) {
		fail(w, 429, "too many attempts, try later")
		return
	}
	rpID, _, err := h.rp(r)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	c, err := h.newChallenge("", "get")
	if err != nil {
		fail(w, 503, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"challenge": c, "rpId": rpID, "userVerification": "required",
		"timeout": int(passkeyWait / time.Millisecond), "allowCredentials": []any{}})
}

// POST /api/login/passkey: checks the signed challenge and signs in. No
// authenticator code is asked for afterwards.
func (h *Hub) loginPasskey(w http.ResponseWriter, r *http.Request) {
	ip := h.clientIP(r)
	if h.limited("ip|"+ip, 30) {
		fail(w, 429, "too many attempts, try later")
		return
	}
	rpID, origin, err := h.rp(r)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	var b struct {
		ID         string `json:"id"`
		ClientData string `json:"clientDataJSON"`
		AuthData   string `json:"authenticatorData"`
		Signature  string `json:"signature"`
	}
	if readJSON(r, &b) != nil {
		fail(w, 400, "bad request")
		return
	}
	cdj, ad, sig := unb64(b.ClientData), unb64(b.AuthData), unb64(b.Signature)
	credID := b64u.EncodeToString(unb64(b.ID))
	bad := func(msg string) {
		h.hit("ip|"+ip, 30, 10*time.Minute)
		h.audit(r, "unknown", "login.failed", "passkey: "+msg)
		fail(w, 401, msg)
	}
	if cdj == nil || ad == nil || sig == nil || credID == "" {
		bad("the browser sent an incomplete passkey response")
		return
	}
	chal, err := checkClientData(cdj, "webauthn.get", origin)
	if err != nil {
		bad(err.Error())
		return
	}
	if !h.takeChallenge(chal, "get", "") {
		bad("the passkey request timed out: try again")
		return
	}
	count, err := checkAuthData(ad, rpID, false)
	if err != nil {
		bad(err.Error())
		return
	}
	var uid, login string
	var pk store.Passkey
	h.db.View(func(s *store.State) {
		for _, u := range s.Users {
			for _, p := range u.Passkeys {
				if p.CredID == credID {
					uid, login, pk = u.ID, u.Login, *p
				}
			}
		}
	})
	if uid == "" {
		bad("this passkey is not registered on this Dockup: it may have been removed")
		return
	}
	der, _ := base64.StdEncoding.DecodeString(pk.PubKey)
	cdh := sha256.Sum256(cdj)
	if !verifySig(der, pk.Alg, append(append([]byte{}, ad...), cdh[:]...), sig) {
		bad("the passkey signature does not match")
		return
	}
	// a counter that goes backwards means the key may have been copied
	if (count != 0 || pk.SignCount != 0) && count <= pk.SignCount {
		bad("this passkey's counter went backwards, so it may have been copied: remove it and add it again")
		return
	}
	h.db.Update(func(s *store.State) {
		if x := userByID(s, uid); x != nil {
			if p := x.Passkey(pk.ID); p != nil {
				p.SignCount, p.Used = count, time.Now()
			}
		}
	})
	h.openSession(w, r, uid, "passkey:"+pk.ID, false)
	h.audit(r, login, "login", "passkey "+pk.Name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// POST /api/users/{id}/security {totp, passkeys}: an admin turns off a
// person's authenticator app or removes their passkeys, for when they lost
// their phone or security key.
func (h *Hub) resetSecurity(w http.ResponseWriter, r *http.Request, u *store.User) {
	var b struct{ TOTP, Passkeys bool }
	if readJSON(r, &b) != nil || (!b.TOTP && !b.Passkeys) {
		fail(w, 400, "say what to reset: totp, passkeys or both")
		return
	}
	id, login := r.PathValue("id"), ""
	var err error
	h.db.Update(func(s *store.State) {
		x := userByID(s, id)
		if x == nil {
			err = errors.New("not found")
			return
		}
		login = x.Login
		if b.Passkeys && len(x.Passkeys) > 0 {
			// they must still have another way in, or an admin who can sign in remains
			c := *x
			c.Passkeys = nil
			if isActiveAdmin(x) && !isActiveAdmin(&c) && activeAdmins(s) <= 1 {
				err = errors.New("this is the last admin who can sign in: removing the passkeys would lock everyone out")
				return
			}
		}
		if b.TOTP {
			x.TOTP = nil
		}
		if b.Passkeys {
			x.Passkeys = nil
			so := s.Sessions[:0]
			for _, se := range s.Sessions {
				if !(se.UserID == id && strings.HasPrefix(se.Method, "passkey:")) {
					so = append(so, se)
				}
			}
			s.Sessions = so
		}
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	what := []string{}
	if b.TOTP {
		what = append(what, "authenticator app")
	}
	if b.Passkeys {
		what = append(what, "passkeys")
	}
	h.audit(r, u.Login, "user.security.reset", login+": "+strings.Join(what, " + "))
	writeJSON(w, 200, map[string]bool{"ok": true})
}
