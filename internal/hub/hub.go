// Package hub is the Dockup control plane: HTTP API, auth, build queue,
// scheduler and the link to remote agents.
package hub

import (
	"context"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

type Config struct {
	Addr          string
	DataDir       string
	PublicURL     string // e.g. https://deploy.example.com (used for OAuth callbacks & agent commands)
	Version       string
	AdminUser     string
	AdminPass     string
	AdminEmail    string // invite this email as admin (OAuth) on first start
	AdminProvider string // optional: only this provider (github | google | oidc) may claim that invite
	OAuth         map[string]*OAuthProvider
	TrustProxy    bool
	WebFS         fs.FS
	SessionDays   int
	// Idle holds how long a session lasts without activity, by role.
	// Missing roles get the defaults: admin 1 hour, operator 30 minutes,
	// viewer 15 minutes.
	Idle map[string]time.Duration
	// ResetMFA names an account (login or email) whose authenticator app and
	// passkeys are removed at start: the way back in when nobody can.
	ResetMFA string
	// DevMode (DOCKUP_DEV_MODE=1) is for a hub on your own machine: a
	// password reset does not ask for the authenticator code. Admins are
	// warned when the hub is reached at a real address with it on.
	DevMode bool
}

type Hub struct {
	backupMu  sync.Mutex // one backup or restore at a time
	packs     map[string]*packWait
	stackReqs map[string]*stackWait   // running-stack lists asked of agents
	unpacks   map[string]*unpackState // serverID -> latest write-back of saved files
	cfg       Config
	db        *store.Store
	local     *runner.Runner

	mu        sync.Mutex
	running   map[string]context.CancelFunc // local builds
	cancelReq map[string]bool
	timedOut  map[string]timeoutMark // running builds stopped by their deploy timeout
	cronSeen  string
	agents    map[string]*agentConn
	logs      *logHub
	logins    map[string]*loginBucket
	oauthSt   map[string]oauthState
	setupCode string
	totpPend  map[string]totpPending // userID -> authenticator being set up
	mfaPend   map[string]*mfaPending // sha256(cookie) -> sign-in waiting for a code
	wanChal   map[string]wanChallenge
	resetPend map[string]*resetPending // sha256(code) -> password reset waiting to be used
	resetTix  map[string]*resetTicket  // sha256(ticket) -> password step opened by a code
	ghAPI     string                   // GitHub REST API base (tests point it at a fake)
	ghWeb     string                   // GitHub web base, for the manifest flow and app sign-in
	ghStates  map[string]ghState
	agentRun  map[string]map[string]bool      // serverID -> build IDs the agent reports as running
	agentUpd  map[string]string               // serverID -> "" if the agent can update itself, else why not
	updates   map[string]*agentUpdate         // serverID -> latest self-update request
	autoTried map[string]string               // serverID -> hub version an automatic update was tried for
	scaleMu   sync.Mutex                      // guards scaleStat only, so views can read it under the state lock
	scaleStat map[string][]runner.ScaleStatus // serverID -> its agent's autoscaler readings
	httpSrv   *http.Server
	watchMu   sync.Mutex  // guards watch only; never held while taking the state lock
	watch     *watchState // offline alerts: pings, container states, pending outages
}

func New(cfg Config) (*Hub, error) {
	db, err := store.Open(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	if cfg.SessionDays == 0 {
		cfg.SessionDays = 14
	}
	idle := map[string]time.Duration{"admin": time.Hour, "operator": 30 * time.Minute, "viewer": 15 * time.Minute}
	for k, v := range cfg.Idle {
		if v > 0 {
			idle[k] = v
		}
	}
	cfg.Idle = idle
	h := &Hub{
		cfg:       cfg,
		db:        db,
		local:     &runner.Runner{WorkDir: cfg.DataDir + "/work"},
		running:   map[string]context.CancelFunc{},
		cancelReq: map[string]bool{},
		timedOut:  map[string]timeoutMark{},
		agents:    map[string]*agentConn{},
		logs:      newLogHub(db),
		logins:    map[string]*loginBucket{},
		oauthSt:   map[string]oauthState{},
		totpPend:  map[string]totpPending{},
		mfaPend:   map[string]*mfaPending{},
		wanChal:   map[string]wanChallenge{},
		resetPend: map[string]*resetPending{},
		resetTix:  map[string]*resetTicket{},
		agentRun:  map[string]map[string]bool{},
		agentUpd:  map[string]string{},
		updates:   map[string]*agentUpdate{},
		autoTried: map[string]string{},
		scaleStat: map[string][]runner.ScaleStatus{},
		ghAPI:     "https://api.github.com",
		ghWeb:     "https://github.com",
		ghStates:  map[string]ghState{},
		packs:     map[string]*packWait{},
		stackReqs: map[string]*stackWait{},
		unpacks:   map[string]*unpackState{},
		watch:     newWatchState(),
	}
	h.logs.onStage = h.stageEvent
	if err := db.CheckKey(); err != nil {
		return nil, err
	}
	os.MkdirAll(cfg.DataDir+"/work", 0o750)
	h.bootstrap()
	h.syncBoot()
	h.checkMoved()
	h.resetMFA()
	h.clearResetFiles()
	h.initSetupCode()
	return h, nil
}

func (h *Hub) bootstrap() {
	host, osn, dv := runner.Info()
	h.db.Update(func(s *store.State) {
		var local *store.Server
		for _, sv := range s.Servers {
			if sv.Local {
				local = sv
			}
		}
		if local == nil {
			local = &store.Server{ID: store.NewID(), Name: "local", Local: true, Created: time.Now()}
			s.Servers = append(s.Servers, local)
		}
		local.Hostname, local.OS, local.Docker, local.Version = host, osn, dv, h.cfg.Version
		local.LastSeen = time.Now()
		h.migrateAlerts(s)
		if len(s.Users) == 0 && h.cfg.AdminUser != "" && h.cfg.AdminPass != "" {
			s.Users = append(s.Users, &store.User{ID: store.NewID(), Login: h.cfg.AdminUser, Name: h.cfg.AdminUser,
				Provider: "local", Role: "admin", PassHash: hashPassword(h.cfg.AdminPass), CreatedAt: time.Now()})
		}
		if len(s.Users) == 0 && h.cfg.AdminEmail != "" {
			// invited admin: binds on first OAuth sign-in with this verified email
			s.Users = append(s.Users, &store.User{ID: store.NewID(), Login: strings.Split(h.cfg.AdminEmail, "@")[0],
				Email: h.cfg.AdminEmail, InviteVia: h.cfg.AdminProvider, Role: "admin", CreatedAt: time.Now()})
		}
		// builds left "running"/"queued" by a crash are failed on boot
		for _, b := range s.Builds {
			if b.Status == "running" {
				b.Status, b.Finished, b.Reason = "failed", time.Now(), "hub restarted while the build was running"
				for i := range b.Stages {
					if b.Stages[i].Status == "running" {
						b.Stages[i].Status, b.Stages[i].End = "failed", b.Finished
					}
				}
			}
		}
	})
}

func (h *Hub) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	h.routes(mux)
	h.httpSrv = &http.Server{Addr: h.cfg.Addr, Handler: h.secureHeaders(mux), ReadHeaderTimeout: 15 * time.Second}
	h.local.ResumeScalers()
	go h.pumpLoop(ctx)
	go h.cronLoop(ctx)
	go h.approvalLoop(ctx)
	go h.previewLoop(ctx)
	go h.janitor(ctx)
	go h.syncLoop(ctx)
	go h.watchLoop(ctx)
	errc := make(chan error, 1)
	go func() { errc <- h.httpSrv.ListenAndServe() }()
	log.Printf("dockup %s listening on %s (data: %s)", h.cfg.Version, h.cfg.Addr, h.cfg.DataDir)
	for _, w := range h.startupWarnings() {
		log.Printf("WARNING: %s", w)
	}
	select {
	case <-ctx.Done():
		sc, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		h.httpSrv.Shutdown(sc)
		h.mu.Lock()
		for _, c := range h.running {
			c()
		}
		h.mu.Unlock()
		time.Sleep(500 * time.Millisecond)
		h.db.Flush()
		h.db.Close()
		return nil
	case err := <-errc:
		return err
	}
}

func (h *Hub) secureHeaders(n http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Referrer-Policy", "same-origin")
		hd.Set("Cross-Origin-Opener-Policy", "same-origin")
		hd.Set("Cross-Origin-Resource-Policy", "same-origin")
		hd.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		hd.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://*.googleusercontent.com; "+
			"font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self' "+h.ghWeb+"; frame-ancestors 'none'")
		if h.secureCookie(r) {
			hd.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			hd.Set("Cache-Control", "no-store")
			if etagOK(r) { // page reads revalidate with an ETag (webcache.go)
				serveETag(n, w, r)
				return
			}
		}
		n.ServeHTTP(w, r)
	})
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v)
}

func (h *Hub) baseURL(r *http.Request) string {
	if h.cfg.PublicURL != "" {
		return strings.TrimRight(h.cfg.PublicURL, "/")
	}
	sch := "http"
	if r.TLS != nil || (h.cfg.TrustProxy && r.Header.Get("X-Forwarded-Proto") == "https") {
		sch = "https"
	}
	host := r.Host
	if h.cfg.TrustProxy && r.Header.Get("X-Forwarded-Host") != "" {
		host = r.Header.Get("X-Forwarded-Host")
	}
	return sch + "://" + host
}

// audit records who did what. r may be nil for system actions.
func (h *Hub) audit(r *http.Request, user, action, target string) {
	ip := h.clientIP(r)
	if user == "" {
		user = "system"
	}
	h.db.AddAudit(store.Audit{Time: time.Now(), User: user, Action: action, Target: target, IP: ip})
}

// startupWarnings lists configuration that works but is unsafe to expose.
func (h *Hub) startupWarnings() []string {
	var out []string
	switch u := strings.ToLower(h.cfg.PublicURL); {
	case u == "":
		out = append(out, "DOCKUP_URL is not set: links, OAuth callbacks, agent install commands and the cookie's Secure flag "+
			"follow whatever Host header a request carries. Set DOCKUP_URL=https://your.domain before exposing the hub.")
	case strings.HasPrefix(u, "http://"):
		out = append(out, "DOCKUP_URL is plain http://: passwords, session cookies and agent secrets cross the network unencrypted. Put the hub behind HTTPS.")
	}
	if h.cfg.DevMode {
		if h.cfg.PublicURL != "" && !localURL(h.cfg.PublicURL) {
			out = append(out, "DOCKUP_DEV_MODE=1 while DOCKUP_URL is a real address ("+h.cfg.PublicURL+"): password resets skip the "+
				"authenticator code. Remove DOCKUP_DEV_MODE from your compose file and recreate the container.")
		} else {
			out = append(out, "DOCKUP_DEV_MODE=1: password resets skip the authenticator code. Use it only for a hub on your own machine.")
		}
	}
	return out
}
