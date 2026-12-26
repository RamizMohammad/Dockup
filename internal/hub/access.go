package hub

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Project access. An account either uses every project with its one role
// (every account from before this, and the default), or is limited to some
// projects with a role on each. A limited account never gets the hub-wide
// pages: servers it has no project on, users, settings, credentials,
// backups, moves, the audit log or new projects. Every check is made here on
// the hub; the web page only hides what would be refused anyway.

const limitedMsg = "your account can only use the projects an admin gave it"

// gate decides whether u may make request r: 0 to go on, or a status and
// message to refuse with.
type gate func(u *store.User, r *http.Request) (int, string)

// authWith signs the caller in, applies the CSRF header rule and g, then
// runs fn.
func (h *Hub) authWith(g gate, fn authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := h.authenticate(r)
		if p == nil {
			fail(w, 401, "not signed in")
			return
		}
		if p.viaCookie && r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-Dockup") == "" && r.Header.Get("X-DH") == "" {
			fail(w, 403, "missing X-Dockup header")
			return
		}
		if code, msg := g(&p.user, r); code != 0 {
			fail(w, code, msg)
			return
		}
		// a change made by the person counts as activity; reads do not, so
		// a page left open and refreshing itself still times out
		if p.viaCookie && r.Method != "GET" && r.Method != "HEAD" {
			h.touchSession(p.sessionID)
		}
		fn(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, p.sessionID)), &p.user)
	}
}

// auth guards a hub-wide endpoint. A limited account passes only viewer
// endpoints, whose handlers show it just its own projects.
func (h *Hub) auth(min string, fn authed) http.HandlerFunc {
	return h.authWith(func(u *store.User, r *http.Request) (int, string) {
		if u.Limited {
			if min != "viewer" {
				return 403, limitedMsg
			}
			return 0, ""
		}
		if roleRank[u.Role] < roleRank[min] {
			return 403, "insufficient role"
		}
		return 0, ""
	}, fn)
}

// authProject guards an endpoint about the project in the {id} path value:
// the caller needs at least min on that project. For an account with every
// project that is its one role, as before.
func (h *Hub) authProject(min string, fn authed) http.HandlerFunc {
	return h.authWith(func(u *store.User, r *http.Request) (int, string) {
		return projectGate(u, r.PathValue("id"), min)
	}, fn)
}

// authBuild guards an endpoint about the build in the {id} path value: the
// caller needs at least min on the build's project.
func (h *Hub) authBuild(min string, fn authed) http.HandlerFunc {
	return h.authWith(func(u *store.User, r *http.Request) (int, string) {
		pid := ""
		h.db.View(func(s *store.State) {
			for _, b := range s.Builds {
				if b.ID == r.PathValue("id") {
					pid = b.ProjectID
				}
			}
		})
		if pid == "" && !u.Limited {
			return 0, "" // the handler answers not found
		}
		return projectGate(u, pid, min)
	}, fn)
}

// authProjectAdmin guards the helpers the project editor needs (saved
// credentials, GitHub repositories, checks, test alerts): a hub admin, or a
// limited account that is admin on at least one project. Handlers keep a
// limited account to what its own projects already use.
func (h *Hub) authProjectAdmin(fn authed) http.HandlerFunc {
	return h.authWith(func(u *store.User, r *http.Request) (int, string) {
		if u.Limited {
			for _, a := range u.Access {
				if a.Role == "admin" {
					return 0, ""
				}
			}
			return 403, limitedMsg
		}
		if u.Role != "admin" {
			return 403, "insufficient role"
		}
		return 0, ""
	}, fn)
}

func projectGate(u *store.User, pid, min string) (int, string) {
	role := u.ProjectRole(pid)
	if u.Limited && role == "" {
		return 404, "not found" // a project it was not given does not exist for it
	}
	if roleRank[role] < roleRank[min] {
		return 403, "insufficient role"
	}
	return 0, ""
}

// visible is the set of projects u may see; nil means every project.
func visible(u *store.User) map[string]bool {
	if !u.Limited {
		return nil
	}
	m := map[string]bool{}
	for _, a := range u.Access {
		m[a.Project] = true
	}
	return m
}

// sees reports whether project pid is in the set from visible.
func sees(vis map[string]bool, pid string) bool { return vis == nil || vis[pid] }

// limitedReach is what the projects of a limited account already use: their
// servers, saved credentials and GitHub App installations. A limited project
// admin may move its projects only among these, so it cannot reach another
// server, or a key that was set up for someone else's project.
type limitedReach struct {
	servers, creds map[string]bool
	installs       map[int64]bool
}

func reachOf(s *store.State, u *store.User) limitedReach {
	lr := limitedReach{servers: map[string]bool{}, creds: map[string]bool{}, installs: map[int64]bool{}}
	vis := visible(u)
	for _, p := range s.Projects {
		if !sees(vis, p.ID) {
			continue
		}
		lr.servers[p.ServerID] = true
		if p.Source.CredentialID != "" {
			lr.creds[p.Source.CredentialID] = true
		}
		if p.Source.Installation != 0 {
			lr.installs[p.Source.Installation] = true
		}
		for _, a := range p.Alerts {
			for _, id := range a.CredIDs {
				lr.creds[id] = true
			}
		}
	}
	return lr
}

// checkReach refuses project settings that reach past what the limited
// account's projects already use. An account with every project passes.
func checkReach(s *store.State, u *store.User, in *projectInput) error {
	if !u.Limited {
		return nil
	}
	lr := reachOf(s, u)
	if !lr.servers[in.ServerID] {
		return errors.New("you can only use the servers your projects already run on: ask an admin to move it")
	}
	if in.Source.Installation != 0 && !lr.installs[in.Source.Installation] {
		return errors.New("you can only use the GitHub installation your projects already use: ask an admin")
	}
	if c := in.Source.CredentialID; c != "" && in.Source.Installation == 0 && !lr.creds[c] {
		return errors.New("you can only use the saved credentials your projects already use: ask an admin to add another")
	}
	for _, a := range in.Alerts {
		for _, id := range a.CredIDs {
			if !lr.creds[id] {
				return errors.New("you can only use the saved notification credentials your projects already use: ask an admin to add another")
			}
		}
	}
	return nil
}

// cleanAccess checks a project list for a limited account: known projects,
// a real role each, no project twice.
func cleanAccess(s *store.State, in []store.ProjectRole) ([]store.ProjectRole, error) {
	out := []store.ProjectRole{}
	seen := map[string]bool{}
	for _, a := range in {
		if roleRank[a.Role] == 0 {
			return nil, errors.New("each project needs a role: admin, operator or viewer")
		}
		found := false
		for _, p := range s.Projects {
			found = found || p.ID == a.Project
		}
		if !found {
			return nil, errors.New("a chosen project no longer exists")
		}
		if seen[a.Project] {
			continue
		}
		seen[a.Project] = true
		out = append(out, store.ProjectRole{Project: a.Project, Role: a.Role})
	}
	if len(out) == 0 {
		return nil, errors.New("choose at least one project, or give access to all projects")
	}
	return out, nil
}

// dropAccess removes project pid from every limited account.
func dropAccess(s *store.State, pid string) {
	for _, u := range s.Users {
		out := u.Access[:0]
		for _, a := range u.Access {
			if a.Project != pid {
				out = append(out, a)
			}
		}
		u.Access = out
		if len(u.Access) == 0 {
			u.Access = nil
		}
	}
}

// accessNote is " (all projects)" or the limited projects and roles, for the
// audit log.
func accessNote(u *store.User) string {
	if !u.Limited {
		return ""
	}
	parts := make([]string, len(u.Access))
	for i, a := range u.Access {
		parts[i] = fmt.Sprintf("%s:%s", a.Project, a.Role)
	}
	return " limited to " + strings.Join(parts, ",")
}
