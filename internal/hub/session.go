package hub

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Sessions end after a stretch without activity that depends on the role:
// by default 1 hour for admins, 30 minutes for operators and 15 minutes for
// viewers (DOCKUP_IDLE_ADMIN / _OPERATOR / _VIEWER, in minutes). Activity is
// something the person does: a change through the API, or the web page
// reporting a click or key press. Pages that refresh themselves do not count.
// The absolute cap (SessionDays) still applies on top.

// idleFor is how long a session of role lasts without activity.
func (h *Hub) idleFor(role string) time.Duration {
	if d := h.cfg.Idle[role]; d > 0 {
		return d
	}
	return 15 * time.Minute
}

// sessionEnd is when se ends for u: the idle time after its last activity,
// and never later than its absolute expiry.
func (h *Hub) sessionEnd(se *store.Session, u *store.User) time.Time {
	act := se.Active
	if act.IsZero() {
		act = se.Seen
	}
	end := act.Add(h.idleFor(u.TopRole()))
	if se.Expires.Before(end) {
		end = se.Expires
	}
	return end
}

// sessionMethodOK reports whether a session signed in with m still counts:
// its method is still allowed, or for a passkey, the passkey still exists.
func sessionMethodOK(u *store.User, m string) bool {
	if m == "" {
		return true
	}
	if id, ok := strings.CutPrefix(m, "passkey:"); ok {
		return u.Passkey(id) != nil
	}
	return u.Allows(m)
}

// touchSession records activity on session id, so it lasts another idle period.
// It is written to disk at most once a minute per session.
func (h *Hub) touchSession(id string) {
	if id == "" {
		return
	}
	now := time.Now()
	h.db.Mutate(func(s *store.State) bool {
		for _, se := range s.Sessions {
			if se.ID == id {
				changed := now.Sub(se.Active) > time.Minute
				se.Active = now
				return changed
			}
		}
		return false
	})
}

// sessionInfo tells the page when its session ends and how long the idle
// time is, so it can warn before signing out.
func (h *Hub) sessionInfo(id string) map[string]any {
	out := map[string]any{"idle": 0}
	if id == "" {
		return out
	}
	h.db.View(func(s *store.State) {
		for _, se := range s.Sessions {
			if se.ID != id {
				continue
			}
			for _, u := range s.Users {
				if u.ID == se.UserID {
					out["expires"] = h.sessionEnd(se, u)
					out["idle"] = int(h.idleFor(u.TopRole()).Seconds())
					out["mfa"] = se.MFA
					out["method"] = se.Method
				}
			}
		}
	})
	return out
}

// GET /api/me/session: when this session ends. Reading it is not activity.
func (h *Hub) getSession(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, 200, h.sessionInfo(sessionID(r)))
}

// POST /api/me/session: the page reports that the person is active (h.auth
// has already counted it), and gets the new end time back.
func (h *Hub) keepSession(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, 200, h.sessionInfo(sessionID(r)))
}

// resetMFA removes the authenticator app and passkeys of the account named by
// DOCKUP_RESET_2FA, for when the last admin has lost both.
func (h *Hub) resetMFA() {
	name := strings.TrimSpace(h.cfg.ResetMFA)
	if name == "" {
		return
	}
	found := ""
	h.db.Update(func(s *store.State) {
		for _, u := range s.Users {
			if !strings.EqualFold(u.Login, name) && !(u.Email != "" && strings.EqualFold(u.Email, name)) {
				continue
			}
			found = u.Login
			u.TOTP, u.Passkeys = nil, nil
			out := s.Sessions[:0]
			for _, se := range s.Sessions {
				if se.UserID != u.ID {
					out = append(out, se)
				}
			}
			s.Sessions = out
		}
	})
	if found == "" {
		log.Printf("WARNING: DOCKUP_RESET_2FA=%s matches no account; nothing was reset", name)
		return
	}
	h.audit(nil, "system", "user.security.reset", found+" (DOCKUP_RESET_2FA)")
	log.Printf("WARNING: removed the authenticator app and passkeys of %s (DOCKUP_RESET_2FA). Remove the variable and restart.", found)
}
