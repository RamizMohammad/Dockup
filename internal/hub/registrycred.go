package hub

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/registry"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// registryInput is the form of a registry credential. The password (or the
// ECR secret access key) comes in credInput.Secret; empty keeps the saved one.
type registryInput struct {
	Provider   string   `json:"provider"`
	Host       string   `json:"host"`
	Username   string   `json:"username"`
	Region     string   `json:"region"`
	AllServers bool     `json:"allServers"`
	Servers    []string `json:"servers"`
}

// registryCred fills a registry credential: the registry and who signs in
// (kept in the clear), the servers that log in with it, and the password
// (sealed).
func (h *Hub) registryCred(b credInput, c, prev *store.Credential) error {
	in := b.Registry
	if in == nil {
		return errors.New("pick the registry")
	}
	host, region, err := registry.Host(in.Provider, in.Host, in.Region)
	if err != nil {
		return err
	}
	user := strings.TrimSpace(in.Username)
	if user == "" || len(user) > 200 || strings.ContainsAny(user, " :\n") {
		if in.Provider == "ecr" {
			return errors.New("enter the access key ID")
		}
		return errors.New("enter the user name (no spaces or colons)")
	}
	var servers []string
	if !in.AllServers {
		var unknown string
		h.db.View(func(s *store.State) {
			for _, id := range in.Servers {
				if h.serverByID(s, id) == nil {
					unknown = id
				} else if !slices.Contains(servers, id) {
					servers = append(servers, id)
				}
			}
		})
		if unknown != "" {
			return errors.New("one of the servers no longer exists: reload the page")
		}
	}
	c.Registry = &store.Registry{Provider: in.Provider, Host: host, Username: user, Region: region, AllServers: in.AllServers, Servers: servers}
	secret := strings.TrimSpace(b.Secret)
	if secret == "" {
		if prev == nil || prev.Registry == nil {
			if in.Provider == "ecr" {
				return errors.New("enter the secret access key")
			}
			return errors.New("enter the password or access token")
		}
	} else {
		c.Enc = h.db.Seal(secret)
	}
	c.Hint = registry.Providers[in.Provider] + " · " + user
	if in.Provider == "ecr" {
		c.Hint = "Amazon ECR · " + maskID(user)
	}
	return nil
}

// secretCred fills a secret-text credential, a single value hooks can use.
func (h *Hub) secretCred(b credInput, c, prev *store.Credential) error {
	if b.Secret == "" && prev != nil {
		return nil
	}
	if strings.TrimSpace(b.Secret) == "" {
		return errors.New("enter the secret")
	}
	if len(b.Secret) > 64<<10 {
		return errors.New("the secret is longer than 64 KB")
	}
	c.Enc, c.Hint = h.db.Seal(b.Secret), credHint("secret-text", b.Secret)
	return nil
}

// regUsers names where a registry credential logs in, for the
// Credentials page: every server, or the servers it names.
func regUsers(s *store.State, c *store.Credential) []string {
	if c.Registry == nil {
		return nil
	}
	if c.Registry.AllServers {
		return []string{"all servers"}
	}
	var out []string
	for _, id := range c.Registry.Servers {
		for _, sv := range s.Servers {
			if sv.ID == id {
				out = append(out, "server "+sv.Name)
			}
		}
	}
	return out
}

// projectCredUse reports whether a project logs in with c or hands it to
// its hooks.
func projectCredUse(p *store.Project, id string) bool {
	if slices.Contains(p.Registries, id) {
		return true
	}
	for _, x := range p.HookSecrets {
		if x.CredentialID == id {
			return true
		}
	}
	return false
}

var hookVar = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// checkProjectCreds checks the registry logins and hook secrets of a
// project's settings against the saved credentials. Inside the lock.
func checkProjectCreds(s *store.State, in *projectInput) error {
	var regs []string
	for _, id := range in.Registries {
		c := credByID(s, id)
		if c == nil || c.Kind != "registry" {
			return errors.New("one of the registry logins no longer exists: reload the page")
		}
		if !slices.Contains(regs, id) {
			regs = append(regs, id)
		}
	}
	in.Registries = regs
	seen := map[string]bool{}
	var out []store.HookSecret
	for _, x := range in.HookSecrets {
		x.Name = strings.TrimSpace(x.Name)
		if x.Name == "" && x.CredentialID == "" {
			continue
		}
		if !hookVar.MatchString(x.Name) || len(x.Name) > 100 {
			return fmt.Errorf("hook secret %q: use letters, digits and _ for the variable name, not starting with a digit", x.Name)
		}
		if envx.Reserved(x.Name) {
			return fmt.Errorf("hook secret %s: that name is reserved", x.Name)
		}
		if seen[strings.ToUpper(x.Name)] {
			return fmt.Errorf("hook secret %s is set twice", x.Name)
		}
		seen[strings.ToUpper(x.Name)] = true
		for _, p := range in.Params {
			if strings.EqualFold(p.Name, x.Name) {
				return fmt.Errorf("hook secret %s has the name of a deploy parameter", x.Name)
			}
		}
		c := credByID(s, x.CredentialID)
		if c == nil || c.Kind != "secret-text" {
			return fmt.Errorf("hook secret %s: pick a saved secret", x.Name)
		}
		out = append(out, x)
	}
	if len(out) > 50 {
		return errors.New("a project can hand at most 50 secrets to its hooks")
	}
	in.HookSecrets = out
	return nil
}

// ecrTok is an Amazon ECR password the hub minted, kept until an hour
// before it expires.
type ecrTok struct {
	enc, user, pass string
	exp             time.Time
}

var ecrCache = struct {
	sync.Mutex
	m map[string]ecrTok
}{m: map[string]ecrTok{}}

// registryLogin is the user name and password a registry credential signs
// in with; for ECR, a 12-hour password minted from the access key.
func (h *Hub) registryLogin(ctx context.Context, c store.Credential) (runner.RegistryAuth, error) {
	r := c.Registry
	secret, err := h.db.Open(c.Enc)
	if err != nil {
		return runner.RegistryAuth{}, errors.New("cannot decrypt the credential (secret key changed?)")
	}
	out := runner.RegistryAuth{Host: registry.Key(r.Host), Username: r.Username, Password: secret}
	if r.Provider != "ecr" {
		return out, nil
	}
	ecrCache.Lock()
	t, ok := ecrCache.m[c.ID]
	ecrCache.Unlock()
	if !ok || t.enc != c.Enc || time.Until(t.exp) < time.Hour {
		user, pass, exp, err := registry.ECRLogin(ctx, r.Username, secret, r.Region)
		if err != nil {
			return out, err
		}
		t = ecrTok{enc: c.Enc, user: user, pass: pass, exp: exp}
		ecrCache.Lock()
		ecrCache.m[c.ID] = t
		ecrCache.Unlock()
	}
	out.Username, out.Password = t.user, t.pass
	return out, nil
}

// jobLogins adds a job's registry logins and hook secrets: the logins of
// the build's server and of the project (the project's win for the same
// registry), and the saved secrets its hooks use. A server-wide login that
// fails is logged and left out; one the project picked fails the build.
func (h *Hub) jobLogins(j *runner.Job, it startItem) error {
	if j.CheckOnly {
		return nil
	}
	b, p := it.b, it.p
	sid := b.ServerID
	if sid == "" {
		sid = p.ServerID
	}
	hooks := b.Preview == 0 && (j.Action == "deploy" || j.Action == "rollback") && (p.PreCmd != "" || p.PostCmd != "")
	var server, own []store.Credential
	type sec struct{ name, enc string }
	var secrets []sec
	var missing string
	h.db.Update(func(s *store.State) {
		for _, c := range s.Credentials {
			if c.Kind != "registry" || c.Registry == nil {
				continue
			}
			mine := slices.Contains(p.Registries, c.ID)
			if !mine && !c.Registry.AllServers && !slices.Contains(c.Registry.Servers, sid) {
				continue
			}
			c.Used, c.UsedBy = time.Now(), fmt.Sprintf("%s #%d", p.Name, b.Number)
			if mine {
				own = append(own, *c)
			} else {
				server = append(server, *c)
			}
		}
		if !hooks {
			return
		}
		for _, x := range p.HookSecrets {
			c := credByID(s, x.CredentialID)
			if c == nil || c.Kind != "secret-text" {
				missing = x.Name
				return
			}
			c.Used, c.UsedBy = time.Now(), fmt.Sprintf("%s #%d", p.Name, b.Number)
			secrets = append(secrets, sec{x.Name, c.Enc})
		}
	})
	if missing != "" {
		return fmt.Errorf("the saved secret for hook variable %s no longer exists", missing)
	}
	if len(secrets) > 0 {
		j.HookEnv = map[string]string{}
		for _, x := range secrets {
			v, err := h.db.Open(x.enc)
			if err != nil {
				return fmt.Errorf("cannot decrypt the secret for hook variable %s (secret key changed?)", x.name)
			}
			j.HookEnv[x.name] = v
		}
	}
	if len(server)+len(own) > 0 && (j.Action == "deploy" || j.Action == "rollback" || j.Action == "pull" || j.Action == "restart") {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		byHost := map[string]runner.RegistryAuth{}
		var order []string
		add := func(c store.Credential, strict bool) error {
			a, err := h.registryLogin(ctx, c)
			if err != nil {
				if strict {
					return fmt.Errorf("registry login %s: %w", c.Name, err)
				}
				h.logs.Append(b.ID, "==> registry login "+c.Name+" left out: "+err.Error())
				return nil
			}
			if _, ok := byHost[a.Host]; !ok {
				order = append(order, a.Host)
			}
			byHost[a.Host] = a
			return nil
		}
		for _, c := range server {
			add(c, false)
		}
		for _, c := range own {
			if err := add(c, true); err != nil {
				return err
			}
		}
		for _, k := range order {
			j.Registries = append(j.Registries, byHost[k])
		}
	}
	if !it.sv.Local && (len(j.Registries) > 0 || len(j.HookEnv) > 0) {
		if older, ok := olderVersion(it.sv.Version, h.cfg.Version); ok && older {
			h.logs.Append(b.ID, "==> "+it.sv.Name+" runs agent "+it.sv.Version+": registry logins and hook secrets need the agent on "+h.cfg.Version+" (update it under Servers)")
		}
	}
	return nil
}

// POST /api/credentials/registry-check: sign in to a registry with a
// credential, saved or not, from the hub.
func (h *Hub) checkRegistry(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in credInput
	if err := readJSON(r, &in); err != nil || in.Kind != "registry" {
		fail(w, 400, "only registry credentials can be checked here")
		return
	}
	var prev *store.Credential
	if in.ID != "" {
		h.db.View(func(s *store.State) {
			if c := credByID(s, in.ID); c != nil && c.Kind == "registry" {
				cc := *c
				prev = &cc
			}
		})
	}
	c := &store.Credential{ID: in.ID, Kind: "registry", Name: in.Name}
	if prev != nil {
		cc := *prev
		c = &cc
	}
	if in.Registry != nil || prev == nil {
		if err := h.registryCred(in, c, prev); err != nil {
			fail(w, 400, err.Error())
			return
		}
	}
	if c.ID == "" {
		c.ID = "check" // keeps an unsaved ECR key out of the cache of a saved one
	}
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	a, err := h.registryLogin(ctx, *c)
	if err == nil {
		err = registry.Check(ctx, c.Registry.Host, a.Username, a.Password)
	}
	h.audit(r, u.Login, "credential.check", c.Name)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
