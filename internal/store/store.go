// Package store is Dockup's persistence layer: one JSON state file (atomic
// writes) for settings, a SQLite database for build history and the audit
// log (history.go), per-build log files, and AES-GCM sealing for secrets.
package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/repocfg"
)

type User struct {
	ID        string `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Avatar    string `json:"avatar,omitempty"` // profile picture URL from Google sign-in
	Provider  string `json:"provider"`         // local | github | google | oidc ("" = invited, not yet bound)
	ExtID     string `json:"extId,omitempty"`
	InviteVia string `json:"inviteVia,omitempty"` // invite only: the provider that may claim it ("" = any)
	Role      string `json:"role"`                // admin | operator | viewer
	PassHash  string `json:"passHash,omitempty"`
	// Methods lists the ways this account may sign in: "password" and
	// provider ids. nil keeps the old rule: only the way it was created with.
	Methods []string `json:"methods,omitempty"`
	// Links holds identities beyond Provider/ExtID: provider id -> subject.
	Links     map[string]string `json:"links,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
	LastLogin time.Time         `json:"lastLogin"`
	// TOTP is the authenticator app, asked for after a password or provider
	// sign-in. nil = not set up.
	TOTP *TOTP `json:"totp,omitempty"`
	// Passkeys sign in on their own, with no password and no code.
	Passkeys []*Passkey `json:"passkeys,omitempty"`
	// Limited keeps the account to the projects in Access, each with its
	// own role. false (every account from before this) means every project
	// with Role. A limited account's Role is kept at viewer and not used.
	Limited bool          `json:"limited,omitempty"`
	Access  []ProjectRole `json:"access,omitempty"`
	// Servers gives a limited account a role on every project of a server,
	// including projects added there later. Where a server role and a
	// project role both apply, the higher one counts.
	Servers []ServerRole `json:"servers,omitempty"`
	// ResetVia is where this person's password reset codes go: their own
	// chat with a saved Telegram bot, or their own email address through a
	// saved email credential. nil = the hub log and the reset file only.
	ResetVia *ResetVia `json:"resetVia,omitempty"`
}

// ResetVia is a personal way to receive password reset codes. It names one
// saved notification credential, and for Telegram one private chat, so a
// code never goes to a group or to the credential's usual recipients.
type ResetVia struct {
	CredID string `json:"credId"`
	ChatID string `json:"chatId,omitempty"` // telegram: the person's own chat with the bot
}

// ServerRole is one server a limited account may use, and its role on every
// project there.
type ServerRole struct {
	Server string `json:"server"`
	Role   string `json:"role"` // admin | operator | viewer
}

// Expand folds the server roles of a limited account into Access, using the
// projects as they are now, so a check on a project needs only Access. Call
// it on a copy of the stored account: it replaces Access with a new slice.
func (u *User) Expand(ps []*Project) {
	if !u.Limited || len(u.Servers) == 0 {
		return
	}
	srv := map[string]string{}
	for _, g := range u.Servers {
		srv[g.Server] = g.Role
	}
	role := map[string]string{}
	var order []string
	for _, a := range u.Access {
		if _, ok := role[a.Project]; !ok {
			order = append(order, a.Project)
		}
		role[a.Project] = a.Role
	}
	for _, p := range ps {
		r, ok := srv[p.ServerID]
		if !ok {
			continue
		}
		cur, had := role[p.ID]
		if !had {
			order = append(order, p.ID)
		}
		if roleRank[r] > roleRank[cur] {
			role[p.ID] = r
		}
	}
	out := make([]ProjectRole, 0, len(order))
	for _, id := range order {
		out = append(out, ProjectRole{Project: id, Role: role[id]})
	}
	u.Access = out
}

// ServerRoleOn is the role a limited account was given on server id ("" none).
func (u *User) ServerRoleOn(id string) string {
	for _, g := range u.Servers {
		if g.Server == id {
			return g.Role
		}
	}
	return ""
}

// ProjectRole is one project a limited account may use, and its role there.
type ProjectRole struct {
	Project string `json:"project"`
	Role    string `json:"role"` // admin | operator | viewer
}

var roleRank = map[string]int{"viewer": 1, "operator": 2, "admin": 3}

// RoleRank orders the roles: viewer 1, operator 2, admin 3, anything else 0.
func RoleRank(role string) int { return roleRank[role] }

// ProjectRole is the account's role on project pid: Role for an account
// with every project, the role granted for a limited one, "" for none.
func (u *User) ProjectRole(pid string) string {
	if !u.Limited {
		return u.Role
	}
	for _, a := range u.Access {
		if a.Project == pid {
			return a.Role
		}
	}
	return ""
}

// Can reports whether the account has at least role min on project pid.
func (u *User) Can(pid, min string) bool {
	return roleRank[u.ProjectRole(pid)] >= roleRank[min] && roleRank[min] > 0
}

// TopRole is the highest role the account holds anywhere. It sets how long
// a session may sit idle.
func (u *User) TopRole() string {
	if !u.Limited {
		return u.Role
	}
	top := "viewer"
	for _, a := range u.Access {
		if roleRank[a.Role] > roleRank[top] {
			top = a.Role
		}
	}
	for _, g := range u.Servers {
		if roleRank[g.Role] > roleRank[top] {
			top = g.Role
		}
	}
	return top
}

// HubRole is the account's role for the hub as a whole: servers, users,
// settings, credentials, backups, new projects. A limited account has none.
func (u *User) HubRole() string {
	if u.Limited {
		return ""
	}
	return u.Role
}

// TOTP is an authenticator app (RFC 6238: SHA-1, 6 digits, 30 seconds).
type TOTP struct {
	SecretEnc string    `json:"secretEnc"` // sealed base32 secret
	Enabled   time.Time `json:"enabled"`
	LastStep  int64     `json:"lastStep"` // last time step accepted; a code works once
	Recovery  []string  `json:"recovery"` // sha256 of each unused recovery code
}

// Passkey is a WebAuthn credential. Its public key is not secret.
type Passkey struct {
	ID        string    `json:"id"`     // NewID, used by the UI and API
	CredID    string    `json:"credId"` // credential id, base64url without padding
	Name      string    `json:"name"`
	PubKey    string    `json:"pubKey"` // SubjectPublicKeyInfo DER, base64
	Alg       int       `json:"alg"`    // COSE algorithm: -7 ES256, -8 EdDSA, -257 RS256
	SignCount uint32    `json:"signCount"`
	Created   time.Time `json:"created"`
	Used      time.Time `json:"used"`
	AAGUID    string    `json:"aaguid,omitempty"` // which kind of authenticator made it, when reported
}

// HasTOTP reports whether the authenticator app is turned on.
func (u *User) HasTOTP() bool { return u.TOTP != nil && u.TOTP.SecretEnc != "" }

// Passkey returns the passkey with id ("" id or none: nil).
func (u *User) Passkey(id string) *Passkey {
	for _, p := range u.Passkeys {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Allows reports whether the account may sign in with method m ("password"
// or a provider id).
func (u *User) Allows(m string) bool {
	if u.Methods != nil {
		for _, x := range u.Methods {
			if x == m {
				return true
			}
		}
		return false
	}
	switch u.Provider {
	case "local":
		return m == "password"
	case "": // an invite: any provider, or the one it was limited to
		return m != "password" && (u.InviteVia == "" || u.InviteVia == m)
	}
	return m == u.Provider
}

// Identity is the subject linked for provider prov ("" when not linked).
func (u *User) Identity(prov string) string {
	if prov == "" || prov == "local" {
		return ""
	}
	if u.Provider == prov {
		return u.ExtID
	}
	return u.Links[prov]
}

// Link records the provider identity sub on the account.
func (u *User) Link(prov, sub string) {
	if u.Provider == "" || u.Provider == prov {
		u.Provider, u.ExtID = prov, sub
		return
	}
	if u.Links == nil {
		u.Links = map[string]string{}
	}
	u.Links[prov] = sub
}

// Unlink forgets the identity for prov; the next sign-in with that provider
// links again (if the method is allowed).
func (u *User) Unlink(prov string) {
	if u.Provider == prov {
		u.ExtID = ""
		return
	}
	delete(u.Links, prov)
	if len(u.Links) == 0 {
		u.Links = nil
	}
}

// Linked lists the providers with an identity on this account.
func (u *User) Linked() []string {
	out := []string{}
	if u.Provider != "" && u.Provider != "local" && u.ExtID != "" {
		out = append(out, u.Provider)
	}
	for k, v := range u.Links {
		if v != "" {
			out = append(out, k)
		}
	}
	return out
}

// CanSignIn reports whether some allowed method works right now: a password
// is set, a provider identity is linked, or a passkey is registered.
func (u *User) CanSignIn() bool {
	if len(u.Passkeys) > 0 {
		return true
	}
	if u.Allows("password") && u.PassHash != "" {
		return true
	}
	for _, p := range u.Linked() {
		if u.Allows(p) {
			return true
		}
	}
	return false
}

type Session struct {
	ID      string    `json:"id"`
	Token   string    `json:"token"` // sha256 of the cookie value
	UserID  string    `json:"userId"`
	Created time.Time `json:"created"`
	Seen    time.Time `json:"seen"`
	IP      string    `json:"ip"`
	Agent   string    `json:"agent"`
	Expires time.Time `json:"expires"`          // absolute end, whatever the activity
	Method  string    `json:"method,omitempty"` // how it signed in: "password", a provider id or "passkey:<id>"
	// Active is the last time the person did something. The session ends
	// once it is older than the idle time of the user's role.
	Active time.Time `json:"active,omitempty"`
	MFA    bool      `json:"mfa,omitempty"` // an authenticator code was given
}

type APIToken struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Hash    string    `json:"hash"`
	UserID  string    `json:"userId"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"` // zero = never
	Used    time.Time `json:"used"`
}

type Server struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Local     bool      `json:"local"`
	TokenHash string    `json:"tokenHash,omitempty"`
	LastSeen  time.Time `json:"lastSeen"`
	Hostname  string    `json:"hostname,omitempty"`
	OS        string    `json:"os,omitempty"`
	Docker    string    `json:"docker,omitempty"`
	Version   string    `json:"version,omitempty"`
	Created   time.Time `json:"created"`
	// MachineID is the random ID the agent keeps in its data folder. Another
	// machine connecting with the same token takes the server over; the IDs
	// it replaced are kept in Retired and turned away.
	MachineID string    `json:"machineId,omitempty"`
	Retired   []string  `json:"retired,omitempty"`
	MovedFrom string    `json:"movedFrom,omitempty"` // hostname before the last machine change
	MovedAt   time.Time `json:"movedAt,omitempty"`
	// Files is when this server's files (env files, extra files, path-mode
	// folders) were last saved on the hub, for writing back after a move.
	Files time.Time `json:"files,omitempty"`
	// Slots is how many builds may run on this server at once; others wait
	// in the queue for a free slot. 0 = no limit. SCM polls do not use one.
	Slots int `json:"slots,omitempty"`
	// Watch sets the offline alerts for this server; nil = on, defaults.
	Watch *Watch `json:"watch,omitempty"`
}

// Watch sets offline alerts for a server (its agent stops reporting) or a
// project (a service of its stack stops). Nil or zero is on, with the
// default grace period.
type Watch struct {
	Off   bool `json:"off,omitempty"`   // no offline alerts
	Grace int  `json:"grace,omitempty"` // seconds down before it counts, 0 = default
	// CredIDs (servers only) are the saved notification credentials that
	// get the server's alerts, beside the alert channels of its projects
	// that send on "down" and "up".
	CredIDs []string `json:"credIds,omitempty"`
}

// Outage is a server or a service that stayed down past its grace period.
// Open outages (Until zero) are kept until they end; ended ones are kept as
// recent history for the Activity page.
type Outage struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // server | service
	ServerID  string    `json:"serverId"`
	ProjectID string    `json:"projectId,omitempty"`
	Service   string    `json:"service,omitempty"`
	Reason    string    `json:"reason"`
	Since     time.Time `json:"since"`
	Until     time.Time `json:"until,omitempty"`
	Sent      int       `json:"sent"`            // alerts sent when it began (0 = no channel picked or none worked)
	Ended     string    `json:"ended,omitempty"` // why it ended without coming back: alerts turned off, project or server removed
}

type Credential struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind"` // git-token | ssh-key | secret-text | telegram | discord | slack | email | s3 | gdrive | registry
	Enc     string    `json:"enc"`
	Hint    string    `json:"hint"` // non-secret fingerprint shown in the UI
	Created time.Time `json:"created"`
	Used    time.Time `json:"used"`
	UsedBy  string    `json:"usedBy"` // "project #N"
	// Notify is the non-secret part of a notification credential: where
	// it sends. Its keys (an AlertSecret as JSON) are sealed in Enc.
	Notify *Notify `json:"notify,omitempty"`
	// Storage is the non-secret part of a storage credential (s3, gdrive).
	// Its keys are sealed in Enc as JSON.
	Storage *Storage `json:"storage,omitempty"`
	// Registry is the non-secret part of a registry credential: the
	// registry, who signs in and the servers that log in with it. Its
	// password (or, for ECR, secret access key) is sealed in Enc as JSON.
	Registry *Registry `json:"registry,omitempty"`
}

// Registry is a Docker registry login. Deploys on the servers it names (or
// every server) and on the projects that pick it pull with it, without a
// docker login on the server.
type Registry struct {
	Provider   string   `json:"provider"`             // dockerhub | ghcr | ecr | generic
	Host       string   `json:"host"`                 // registry host, e.g. ghcr.io or 1234.dkr.ecr.eu-west-1.amazonaws.com
	Username   string   `json:"username"`             // ecr: access key ID
	Region     string   `json:"region,omitempty"`     // ecr
	AllServers bool     `json:"allServers,omitempty"` // every server logs in with it
	Servers    []string `json:"servers,omitempty"`    // server IDs that log in with it
}

// HookSecret hands a saved secret-text credential to the pre- and
// post-deploy commands as an environment variable, masked in the log.
type HookSecret struct {
	Name         string `json:"name"` // environment variable
	CredentialID string `json:"credentialId"`
}

// Storage is where a storage credential connects: the endpoint and region
// of an S3 service, and the account the keys belong to.
type Storage struct {
	Endpoint string `json:"endpoint,omitempty"` // s3: "" = Amazon S3
	Region   string `json:"region,omitempty"`   // s3
	Account  string `json:"account,omitempty"`  // s3 access key ID; gdrive service account email or OAuth client
	Mode     string `json:"mode,omitempty"`     // gdrive: service_account | oauth
}

// StorageKinds are the credential kinds a sync can upload archives with.
var StorageKinds = map[string]bool{"s3": true, "gdrive": true}

// Notify is where a notification credential sends to.
type Notify struct {
	ChatIDs  []string    `json:"chatIds,omitempty"`  // telegram
	Channels []string    `json:"channels,omitempty"` // slack, with a bot token
	Email    *AlertEmail `json:"email,omitempty"`
}

// NotifyKinds are the credential kinds a project alert can send through.
var NotifyKinds = map[string]bool{"telegram": true, "discord": true, "slack": true, "email": true}

type Source struct {
	Kind         string `json:"kind"` // path | git
	Path         string `json:"path"` // dir containing compose file (path mode)
	Repo         string `json:"repo"`
	Branch       string `json:"branch"`
	CredentialID string `json:"credentialId"`
	ComposeFile  string `json:"composeFile"` // relative to dir; default docker-compose.yml / compose.yaml auto-detected
	// CheckoutDir is where a git source is cloned on its server. Empty means
	// the default, <data dir>/checkouts/<project id>.
	CheckoutDir string `json:"checkoutDir,omitempty"`
	// MoreCompose are compose files layered after ComposeFile (one -f each,
	// in order), absolute or relative to the source folder. Set when a stack
	// that was started with several files is adopted.
	MoreCompose []string `json:"moreCompose,omitempty"`
	// ProjectDir is compose's --project-directory, for an adopted stack whose
	// project folder is not the folder of its first compose file.
	ProjectDir string `json:"projectDir,omitempty"`
	// Installation is the GitHub App installation that grants read access to
	// Repo. Each build mints a short-lived, repository-scoped token from it.
	Installation int64 `json:"installation,omitempty"`
}

// File is a file on the target server, such as a service-account .json or a
// TLS .pem, that Dockup copies beside the compose file before each deploy so
// the stack can use it from a relative path.
type File struct {
	Src  string `json:"src"`  // absolute path on the server
	Dest string `json:"dest"` // relative to the compose file's folder
}

type Param struct {
	Name    string `json:"name"`
	Default string `json:"default"`
	Choices string `json:"choices"` // comma separated, optional
	Secret  bool   `json:"secret"`  // masked in logs and the UI
	Help    string `json:"help"`
}

type Project struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Stack      string    `json:"stack,omitempty"` // docker compose project name (-p); fixed at creation so a rename never orphans containers
	Desc       string    `json:"desc"`
	Folder     string    `json:"folder"`
	ServerID   string    `json:"serverId"`
	Source     Source    `json:"source"`
	EnvFile    string    `json:"envFile"`          // path to an .env on the target server
	EnvEnc     string    `json:"envEnc"`           // sealed inline env (KEY=VAL lines)
	Files      []File    `json:"files,omitempty"`  // server files copied beside the compose file
	Params     []Param   `json:"params"`           // build parameters, exported as env at deploy
	Profiles   string    `json:"profiles"`         // compose --profile list, comma separated
	PreCmd     string    `json:"preCmd"`           // shell, runs before deploy
	PostCmd    string    `json:"postCmd"`          // shell, runs after successful deploy
	HealthURL  string    `json:"healthUrl"`        // polled after deploy
	HealthSecs int       `json:"healthSecs"`       // timeout
	Cron       string    `json:"cron"`             // schedule (5 field), empty = none
	PollSCM    bool      `json:"pollScm"`          // with Cron: only build if git HEAD changed
	Webhook    string    `json:"webhook"`          // secret token for /hooks/<id>
	NotifyURLs []string  `json:"notifyUrls"`       // slack/discord/generic webhooks
	NotifyOn   string    `json:"notifyOn"`         // always | failure | change
	Alerts     []Alert   `json:"alerts,omitempty"` // Telegram, Discord, Slack and email channels
	Keep       int       `json:"keep"`             // builds to retain (0 = 50)
	NoCache    bool      `json:"noCache"`
	Pull       bool      `json:"pull"`
	Disabled   bool      `json:"disabled"`
	LastCommit string    `json:"lastCommit"`
	Created    time.Time `json:"created"`
	Scale      *Scale    `json:"scale,omitempty"` // load balancer + autoscaling (preview)
	// Previews deploys each open pull request as a stack of its own.
	Previews *Previews `json:"previews,omitempty"`
	// Section is the Projects page section the project was moved to. Empty
	// lets the section whose Auto rule fits its last deploy hold it.
	Section string `json:"section,omitempty"`
	// Logo is the version (content hash) of the project's own icon, stored
	// beside state.json under logos/; empty shows the default icon.
	Logo     string `json:"logo,omitempty"`
	LogoType string `json:"logoType,omitempty"` // image/png, image/jpeg, image/gif, image/webp or image/svg+xml

	// HookSecrets are saved secrets the hooks get as env, masked in logs.
	HookSecrets []HookSecret `json:"hookSecrets,omitempty"`
	// Registries are registry credentials the project's deploys log in
	// with, beside those set up for its server.
	Registries []string `json:"registries,omitempty"`
	// RequireApproval makes every deploy and rollback wait until an admin
	// of the project approves it. SelfApprove lets the person who started a
	// deploy approve it too. ApprovalHours is how long a request waits
	// before it expires (0 = 24).
	RequireApproval bool `json:"requireApproval,omitempty"`
	SelfApprove     bool `json:"selfApprove,omitempty"`
	ApprovalHours   int  `json:"approvalHours,omitempty"`
	// Adopted is when the project was made from a stack already running on
	// its server, without a redeploy; zero for projects made in Dockup.
	Adopted time.Time `json:"adopted,omitempty"`
	// Dockerfile deploys a source with a Dockerfile and no compose file:
	// Dockup writes the compose file at deploy time. Nil or off = compose.
	Dockerfile *Dockerfile `json:"dockerfile,omitempty"`
	// LiveBranch is set while the running deploy came from a branch other
	// than Source.Branch (a one-off "Deploy branch"), by build LiveBuild.
	// SavedCommit is then the last commit deployed from Source.Branch, which
	// SCM polling compares with. A deploy of the saved branch clears all three.
	LiveBranch  string `json:"liveBranch,omitempty"`
	LiveBuild   int    `json:"liveBuild,omitempty"`
	SavedCommit string `json:"savedCommit,omitempty"`
	// NoAutoRollback turns off going back to the last good deploy when a
	// deploy fails its health check. Off by default, so rollback is on.
	NoAutoRollback bool `json:"noAutoRollback,omitempty"`
	// TimeoutMins stops a build that runs longer than this (0 = 30).
	TimeoutMins int `json:"timeoutMins,omitempty"`
	// After lists the projects whose successful deploys start a deploy of
	// this one (a deploy chain). Chains never loop: saving refuses a cycle.
	After []string `json:"after,omitempty"`
	// Triggers narrow which webhook pushes deploy (tags, changed paths).
	// Nil deploys every push to the branch. Rules in dockup.yml replace them.
	Triggers *Triggers `json:"triggers,omitempty"`
	// RepoConfig lets a dockup.yml in the source set some of the settings.
	RepoConfig *RepoConfig `json:"repoConfig,omitempty"`
	// RepoFile is what the last deploy that read dockup.yml found.
	RepoFile *RepoFile `json:"repoFile,omitempty"`
	// Skips are the newest pushes the trigger rules did not deploy.
	Skips []Skip `json:"skips,omitempty"`
	// Watch sets the service offline alerts; nil = on, defaults. Its
	// alert channels choose whether they send on "down" and "up".
	Watch *Watch `json:"watch,omitempty"`
}

// Triggers are a project's trigger rules; see repocfg.Triggers.
type Triggers = repocfg.Triggers

// RepoConfig is whether a project reads dockup.yml, and whether the file
// may set the pre and post deploy commands (they run on the server).
type RepoConfig struct {
	Enabled bool `json:"enabled"`
	Hooks   bool `json:"hooks,omitempty"`
}

// RepoFile records the dockup.yml read by deploy Build of Commit: its name
// ("" = the source had none), text, mistake and what it set. Triggers are
// the rules of the last file that read without a mistake.
type RepoFile struct {
	Name     string    `json:"name,omitempty"`
	Build    int       `json:"build"`
	Commit   string    `json:"commit,omitempty"`
	Read     time.Time `json:"read"`
	Err      string    `json:"err,omitempty"`
	Text     string    `json:"text,omitempty"`
	Applied  []string  `json:"applied,omitempty"`
	Ignored  []string  `json:"ignored,omitempty"`
	Triggers *Triggers `json:"triggers,omitempty"`
	Timeout  *int      `json:"timeout,omitempty"`  // minutes, from the last good file
	Rollback *bool     `json:"rollback,omitempty"` // auto rollback, from the last good file
}

// Skip is a push that reached the project but did not deploy because of its
// trigger rules.
type Skip struct {
	Time   time.Time `json:"time"`
	Ref    string    `json:"ref"`              // refs/heads/main, refs/tags/v1.2
	Commit string    `json:"commit,omitempty"` // the pushed commit, when known
	Via    string    `json:"via"`              // webhook | github | poll
	Reason string    `json:"reason"`
}

// Dockerfile is a project's Dockerfile mode: the compose file Dockup writes
// for a repository or folder that has a Dockerfile and no compose file. It
// lives in Dockup's work folder and is never written into the source.
type Dockerfile struct {
	Enabled    bool   `json:"enabled"`
	Context    string `json:"context"`    // build context, relative to the source folder (default .)
	Dockerfile string `json:"dockerfile"` // relative to the build context (default Dockerfile)
	Service    string `json:"service"`    // compose service name (default app)
	Port       int    `json:"port"`       // port the app listens on in its container; 0 publishes none
	Publish    int    `json:"publish"`    // host port (0 = same as Port)
	Restart    string `json:"restart"`    // unless-stopped (default) | always | on-failure | no
	// Compose is the compose file as edited by hand. Empty = written from
	// the fields above on every deploy.
	Compose string `json:"compose,omitempty"`
}

// Section groups projects on the Projects page. Auto places every project
// that was never moved by hand: "recent" (deployed in the last 30 days),
// "months" (in the last year) or "years" (longer ago).
type Section struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Auto string `json:"auto,omitempty"`
}

// DefaultSections are the sections a hub starts with.
func DefaultSections() []*Section {
	return []*Section{
		{ID: "active", Name: "Active", Auto: "recent"},
		{ID: "months", Name: "Every few months", Auto: "months"},
		{ID: "years", Name: "Rarely updated", Auto: "years"},
	}
}

// Scale is a project's opt-in load balancer and autoscaling (preview): one
// service runs as 1 to Max copies behind a small proxy on its server.
type Scale struct {
	Enabled bool   `json:"enabled"`
	Service string `json:"service"` // compose service to replicate
	Port    int    `json:"port"`    // port it listens on inside its container
	Publish int    `json:"publish"` // host port of the load balancer
	Max     int    `json:"max"`     // 2 or 3
	CPUUp   int    `json:"cpuUp"`   // average CPU % that adds a copy (default 70)
	CPUDown int    `json:"cpuDown"` // average CPU % that removes one (default 20)
}

// Previews is a project's opt-in pull request previews: every open pull
// request against the project's branch runs as its own short-lived stack on
// the project's server, and is removed when the pull request closes.
type Previews struct {
	Enabled  bool   `json:"enabled"`
	Service  string `json:"service"`            // compose service that gets the preview's host port
	Port     int    `json:"port"`               // its port inside the container
	PortFrom int    `json:"portFrom"`           // first host port: a preview uses PortFrom + its slot
	Max      int    `json:"max"`                // previews at once, 1-10 (0 = 3)
	URL      string `json:"url,omitempty"`      // link template with {pr}, {port}, {host}, {branch}; "" = http://{host}:{port}
	Forks    bool   `json:"forks,omitempty"`    // also deploy pull requests opened from forks
	Alerts   bool   `json:"alerts,omitempty"`   // send the project's alerts for preview builds too
	IdleDays int    `json:"idleDays,omitempty"` // remove a preview after this many days without a push (0 = only on close)
	EnvEnc   string `json:"envEnc,omitempty"`   // sealed KEY=VAL lines that override the project's env in previews
}

// Preview is one pull request's preview stack.
type Preview struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	PR        int       `json:"pr"`
	Title     string    `json:"title"`
	Branch    string    `json:"branch"` // the pull request's head branch
	Author    string    `json:"author"`
	Head      string    `json:"head"` // newest head commit GitHub reported
	Link      string    `json:"link"` // the pull request on GitHub
	Fork      bool      `json:"fork,omitempty"`
	Slot      int       `json:"slot"`   // 0..Max-1 while it holds a port, -1 while it waits for one
	Status    string    `json:"status"` // waiting | deploying | ready | failed | removing
	Build     string    `json:"build,omitempty"`
	Commit    string    `json:"commit,omitempty"` // last commit deployed
	Created   time.Time `json:"created"`
	Pushed    time.Time `json:"pushed"` // last push (or open)
}

// Alert is one notification channel of a project. Keys, webhook URLs and
// passwords live sealed in SecretEnc (JSON of AlertSecret) and never reach the UI.
type Alert struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // telegram | discord | slack | email
	Name    string   `json:"name,omitempty"`
	Enabled bool     `json:"enabled"`
	Events  []string `json:"events"`            // success | failed | health | recovered | cancelled | down | up
	CredIDs []string `json:"credIds,omitempty"` // saved notification credentials of the same kind
	// The fields below are from before alerts used saved credentials. They
	// are moved into credentials on start and stay empty after that.
	ChatIDs   []string    `json:"chatIds,omitempty"`  // telegram
	Channels  []string    `json:"channels,omitempty"` // slack, with a bot token
	Email     *AlertEmail `json:"email,omitempty"`
	SecretEnc string      `json:"secretEnc,omitempty"`
	Hint      string      `json:"hint,omitempty"` // non-secret summary of the saved keys
}

// AlertEmail is the non-secret part of an email channel.
type AlertEmail struct {
	Mode     string   `json:"mode"`     // app (provider preset + app password) | smtp
	Provider string   `json:"provider"` // gmail | outlook | yahoo | zoho | icloud (app mode)
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	Security string   `json:"security"` // starttls | tls | none
	Username string   `json:"username"`
	From     string   `json:"from"`
	To       []string `json:"to"`
}

// AlertSecret is sealed into Alert.SecretEnc.
type AlertSecret struct {
	BotToken string   `json:"botToken,omitempty"` // telegram, slack bot
	Webhooks []string `json:"webhooks,omitempty"` // discord, slack
	Password string   `json:"password,omitempty"` // email
}

// StackName is the project's docker compose project name. Projects saved
// before Stack existed used their (then) name, so that stays the fallback.
func (p *Project) StackName(compose func(string) string) string {
	if p.Stack != "" {
		return p.Stack
	}
	return compose(p.Name)
}

type Build struct {
	ID        string            `json:"id"`
	ProjectID string            `json:"projectId"`
	Number    int               `json:"number"`
	Action    string            `json:"action"` // deploy | restart | stop | down | pull
	Status    string            `json:"status"` // awaiting | queued | running | success | failed | cancelled
	Trigger   string            `json:"trigger"`
	By        string            `json:"by"`
	Commit    string            `json:"commit"`
	Branch    string            `json:"branch,omitempty"`    // deploys: a one-off branch instead of the project's saved one, "" uses the saved branch
	Tag       string            `json:"tag,omitempty"`       // deploys: a tag push that the trigger rules deploy
	TagCommit string            `json:"tagCommit,omitempty"` // the commit the tag pointed to when it was pushed, when the push said
	Params    map[string]string `json:"params,omitempty"`    // secret parameters hold "****"
	Cache     string            `json:"cache,omitempty"`     // deploys: "on" or "off" overrides the project's build cache setting, "" uses it
	SecretEnc string            `json:"secretEnc,omitempty"` // sealed JSON of the secret parameter values
	ServerID  string            `json:"serverId"`
	Queued    time.Time         `json:"queued"`
	Started   time.Time         `json:"started"`
	Finished  time.Time         `json:"finished"`
	Reason    string            `json:"reason,omitempty"` // failure reason
	Stages    []Stage           `json:"stages,omitempty"`
	Changes   *Changes          `json:"changes,omitempty"`  // git deploys: what changed since the previous good deploy
	Approval  *Approval         `json:"approval,omitempty"` // deploys of a project that requires approval
	Preview   int               `json:"preview,omitempty"`  // pull request number of a preview build, 0 for the project's own stack
	Config    *ConfigRef        `json:"config,omitempty"`   // deploys: the compose file and env snapshots it ran with
	Failure   *Failure          `json:"failure,omitempty"`  // failed builds: the likely cause, read from the log
	TimedOut  bool              `json:"timedOut,omitempty"` // stopped by the project's deploy timeout
	// AutoRollback, on a failed deploy, says what Dockup did about it: the
	// rollback build it started, or why it started none.
	AutoRollback *AutoRollback `json:"autoRollback,omitempty"`
	// RollbackOf, on an automatic rollback, is the failed build it undoes.
	RollbackOf   int       `json:"rollbackOf,omitempty"`
	RollbackOfID string    `json:"rollbackOfId,omitempty"`
	Wait         string    `json:"wait,omitempty"`  // queued builds: why it has not started yet, such as no free build slot
	Chain        *ChainRef `json:"chain,omitempty"` // deploys started by a deploy chain: the deploy that started it
}

// AutoRollback is the automatic rollback after a failed deploy.
type AutoRollback struct {
	Build  int    `json:"build,omitempty"`  // number of the rollback build, 0 = none started
	ID     string `json:"id,omitempty"`     // its id
	Commit string `json:"commit,omitempty"` // the last good commit it deploys
	Note   string `json:"note,omitempty"`   // why no rollback was started
}

// ChainRef names the successful deploy of another project that started a
// chained deploy. Depth counts the deploys before it in the chain.
type ChainRef struct {
	Project string `json:"project"` // project ID
	Name    string `json:"name"`
	Build   int    `json:"build"`
	Depth   int    `json:"depth"`
}

// ConfigRef names the snapshots of a deploy's compose file and env in the
// history database. Identical snapshots are stored once.
type ConfigRef struct {
	File    string `json:"file"`           // compose file, relative to the checkout or folder
	Compose string `json:"compose"`        // snapshot hash of its text
	Env     string `json:"env"`            // snapshot hash of the env and profiles (JSON)
	Cut     bool   `json:"cut,omitempty"`  // the compose file was longer than what was kept
	Vars    int    `json:"vars,omitempty"` // number of env variables
}

// Failure is the likely cause of a failed build, picked from its log by
// simple rules.
type Failure struct {
	Stage   string     `json:"stage,omitempty"`   // pipeline stage that failed
	Step    string     `json:"step,omitempty"`    // image build step, such as "[web 4/7]"
	Command string     `json:"command,omitempty"` // the failing command
	Exit    int        `json:"exit,omitempty"`    // its exit code, when the log shows one
	Cause   string     `json:"cause"`             // one line: the most telling error line
	Line    int        `json:"line,omitempty"`    // log line of Cause (as the console numbers lines)
	Lines   []FailLine `json:"lines,omitempty"`   // a few log lines around the error
}

// FailLine is one log line of a failure summary. N 0 marks a gap.
type FailLine struct {
	N   int    `json:"n"`
	S   string `json:"s"`
	Err bool   `json:"err,omitempty"`
}

// Approval is the approval step of a deploy to a project that requires one.
// While it is pending the build's status is "awaiting"; a rejected or
// expired request ends the build as cancelled.
type Approval struct {
	State   string    `json:"state"` // pending | approved | rejected | expired
	By      string    `json:"by,omitempty"`
	At      time.Time `json:"at,omitempty"`
	Note    string    `json:"note,omitempty"`
	Expires time.Time `json:"expires"`
}

// Changes is the deployed commit and the commits since the previous good
// deploy of the project (same shape as runner.Changes).
type Changes struct {
	Subject    string         `json:"subject,omitempty"`
	Author     string         `json:"author,omitempty"`
	Since      string         `json:"since,omitempty"`      // previous deploy's commit
	SinceBuild int            `json:"sinceBuild,omitempty"` // and its build number, when still kept
	Kind       string         `json:"kind"`                 // first | same | ahead | back | diverged | unknown
	Count      int            `json:"count"`
	Back       int            `json:"back,omitempty"`
	Commits    []ChangeCommit `json:"commits,omitempty"` // newest first, capped
}

type ChangeCommit struct {
	SHA     string `json:"sha"`
	Author  string `json:"author"`
	Subject string `json:"subject"`
}

// Stage is one pipeline step of a build (checkout, pull, build, up, health, post).
type Stage struct {
	Name   string    `json:"name"`
	Status string    `json:"status"` // running | success | failed | skipped
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type Audit struct {
	Time   time.Time `json:"time"`
	User   string    `json:"user"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	IP     string    `json:"ip,omitempty"`
}

type Settings struct {
	AllowSignup  bool     `json:"allowSignup"`  // auto-create viewer accounts for new OAuth users
	AllowedEmail []string `json:"allowedEmail"` // allowed emails/domains for OAuth ("@example.com")
	DefaultRole  string   `json:"defaultRole"`
	// NoAgentAutoUpdate stops the hub updating agents that run an older
	// version (on by default)
	NoAgentAutoUpdate bool `json:"noAgentAutoUpdate,omitempty"`
}

// Onboarding tracks the first-run guide shown to admins.
type Onboarding struct {
	Dismissed bool      `json:"dismissed"`
	At        time.Time `json:"at"`
}

// GitHubApp is this instance's own GitHub App, created through the manifest
// flow. Secrets are sealed with the instance key and never leave the hub.
type GitHubApp struct {
	AppID         int64     `json:"appId"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Owner         string    `json:"owner"`
	HTMLURL       string    `json:"htmlUrl"`
	ClientID      string    `json:"clientId"`
	ClientSecret  string    `json:"clientSecret"`  // sealed
	PrivateKey    string    `json:"privateKey"`    // sealed PEM
	WebhookSecret string    `json:"webhookSecret"` // sealed
	Created       time.Time `json:"created"`
	CreatedBy     string    `json:"createdBy"`
}

// Instance identifies this hub and remembers where it last ran, so a copied
// or restored hub notices that it moved.
type Instance struct {
	ID      string `json:"id"`
	Host    string `json:"host"`    // server hostname the hub last ran on
	DataDir string `json:"dataDir"` // data folder it last ran from
	URL     string `json:"url"`     // DOCKUP_URL it last ran with
	// Paused holds back scheduled and webhook builds: set after a move until
	// an admin finishes it, and on the old hub while it moves.
	Paused    bool      `json:"paused,omitempty"`
	PausedWhy string    `json:"pausedWhy,omitempty"` // copied | restored | moving
	MovedFrom string    `json:"movedFrom,omitempty"` // host before the move
	OldURL    string    `json:"oldUrl,omitempty"`    // DOCKUP_URL before the move
	MovedAt   time.Time `json:"movedAt,omitempty"`
	// MovedTo is set on the old hub once its agents were sent to the new one.
	MovedTo string `json:"movedTo,omitempty"`
}

// BackupRecord is one backup taken on this hub.
type BackupRecord struct {
	Time    time.Time `json:"time"`
	By      string    `json:"by"`
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	History bool      `json:"history"`
	Logs    bool      `json:"logs"`
	Files   bool      `json:"files"`
}

// Draft is a new project someone started filling in but has not created
// yet. Data is the form, sealed like other secrets, because it can hold
// environment values and webhook URLs. A draft never deploys.
type Draft struct {
	ID        string    `json:"id"`
	Owner     string    `json:"owner"` // user ID
	Name      string    `json:"name"`
	Summary   string    `json:"summary"` // repository or path, for the list
	DataEnc   string    `json:"dataEnc"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Sync copies a git branch somewhere else. Kind git keeps Target's branch
// the same as Source's; kind archive packs Source's branch into a zip or
// tar.gz and uploads it to every destination in Dests.
type Sync struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Kind      string     `json:"kind"` // git | archive
	Source    SyncRepo   `json:"source"`
	Target    SyncRepo   `json:"target,omitempty"`  // git
	Force     bool       `json:"force,omitempty"`   // git: overwrite commits only the target has (mirror)
	Format    string     `json:"format,omitempty"`  // archive: zip | tar.gz
	Dests     []SyncDest `json:"dests,omitempty"`   // archive
	Keep      int        `json:"keep,omitempty"`    // archive: archives kept per destination, 0 = all
	OnPush    bool       `json:"onPush,omitempty"`  // run when the source branch is pushed (GitHub App or the sync's webhook)
	Cron      string     `json:"cron,omitempty"`    // schedule; a scheduled run only works when the source moved
	Webhook   string     `json:"webhook,omitempty"` // secret for /hooks/sync/<id>
	Disabled  bool       `json:"disabled,omitempty"`
	Created   time.Time  `json:"created"`
	CreatedBy string     `json:"createdBy,omitempty"`
	// LastCommit is the source commit of the last run that worked.
	LastCommit string `json:"lastCommit,omitempty"`
	Next       int    `json:"next,omitempty"` // number of the next run
	// Runs is the run history, newest first, capped at SyncRunsKept.
	Runs []*SyncRun `json:"runs,omitempty"`
	// Uploads are the archives Dockup uploaded and has not removed yet,
	// oldest first: Keep removes the oldest of each destination.
	Uploads []SyncUpload `json:"uploads,omitempty"`
	// Alerts say which runs send an alert, and where to.
	Alerts *SyncAlerts `json:"alerts,omitempty"`
	// LastAlert is the last alert the sync sent, or tried to.
	LastAlert *SyncAlertNote `json:"lastAlert,omitempty"`
	// CommitAs, on a git sync, pushes the source's files as one new commit
	// by this person on top of the target's history, instead of copying the
	// source commits.
	CommitAs *SyncCommitAs `json:"commitAs,omitempty"`
	// LastMade is, with CommitAs, the target commit of the last run that
	// worked: a target that moved since was changed outside Dockup.
	LastMade string `json:"lastMade,omitempty"`
	// Folder, on an archive sync, is the folder under every destination the
	// first source's archives go to (empty: the destination itself).
	Folder string `json:"folder,omitempty"`
	// More are the sources after the first (Source), each landing in its
	// own target branch (git) or folder (archive). A sync with none is a
	// plain one-source sync, as before.
	More []SyncSource `json:"more,omitempty"`
}

// SyncSource is one more source of a sync. Repo.Branch is the branch read
// from it; Branch is the target branch it is pushed to (git) and Folder the
// folder under each destination its archives go to (archive).
type SyncSource struct {
	ID         string   `json:"id"`
	Repo       SyncRepo `json:"repo"`
	Branch     string   `json:"branch,omitempty"`
	Folder     string   `json:"folder,omitempty"`
	LastCommit string   `json:"lastCommit,omitempty"`
	LastMade   string   `json:"lastMade,omitempty"`
}

// SyncMaxSources is how many sources one sync can have.
const SyncMaxSources = 10

// Part is what one source of a sync looks like on its own: a copy of the
// sync with that source as Source, its target branch as Target.Branch, its
// folder under every destination, and its own last commits. sid "" is the
// first source. ok is false when there is no such source.
func (x Sync) Part(sid string) (Sync, bool) {
	p := x
	p.More = nil
	p.Dests = append([]SyncDest{}, x.Dests...)
	if x.CommitAs != nil {
		ca := *x.CommitAs
		p.CommitAs = &ca
	}
	folder := x.Folder
	if sid != "" {
		var m *SyncSource
		for i := range x.More {
			if x.More[i].ID == sid {
				m = &x.More[i]
			}
		}
		if m == nil {
			return p, false
		}
		p.Source, p.Target.Branch, folder = m.Repo, m.Branch, m.Folder
		p.LastCommit, p.LastMade = m.LastCommit, m.LastMade
	}
	for i := range p.Dests {
		p.Dests[i].Sub = folder
	}
	p.Folder = folder
	return p, true
}

// SourceIDs lists the sync's sources: "" for the first, then More.
func (x *Sync) SourceIDs() []string {
	out := []string{""}
	for _, m := range x.More {
		out = append(out, m.ID)
	}
	return out
}

// SetLast records a source's last commits after a run that worked.
func (x *Sync) SetLast(sid, commit string, made *string) {
	if sid == "" {
		x.LastCommit = commit
		if made != nil {
			x.LastMade = *made
		}
		return
	}
	for i := range x.More {
		if x.More[i].ID == sid {
			x.More[i].LastCommit = commit
			if made != nil {
				x.More[i].LastMade = *made
			}
		}
	}
}

// SyncCommitAs is who a Commit as sync's commits are by. An empty committer
// is the author. Message is a template ({subject}, {commit}, {sha},
// {branch}, {repo}, {date}); empty is the default.
type SyncCommitAs struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	CommitterName  string `json:"committerName,omitempty"`
	CommitterEmail string `json:"committerEmail,omitempty"`
	Message        string `json:"message,omitempty"`
}

// Who is the author as git writes it.
func (c *SyncCommitAs) Who() string {
	if c == nil {
		return ""
	}
	return c.Name + " <" + c.Email + ">"
}

// SyncAlerts are a sync's alerts: the run events that send one and the
// saved notification credentials (Telegram, Discord, Slack, email) they go to.
type SyncAlerts struct {
	Off     bool     `json:"off,omitempty"`
	Events  []string `json:"events,omitempty"` // started | success | failed | recovered | cancelled
	CredIDs []string `json:"credIds,omitempty"`
}

// SyncAlertNote is what happened to a sync's last alert.
type SyncAlertNote struct {
	Time  time.Time `json:"time"`
	Event string    `json:"event"`
	Run   int       `json:"run"`
	Head  string    `json:"head"`
	Sent  int       `json:"sent"`          // credentials that took it
	Err   string    `json:"err,omitempty"` // why the others did not
}

// SyncRunsKept is how many runs each sync keeps.
const SyncRunsKept = 40

// SyncRepo is one end of a git sync.
type SyncRepo struct {
	Repo         string `json:"repo"`
	Branch       string `json:"branch"`
	CredentialID string `json:"credentialId,omitempty"` // git-token or ssh-key
	Installation int64  `json:"installation,omitempty"` // GitHub App installation
}

// SyncDest is one place archives go.
type SyncDest struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"` // s3 | gdrive
	CredentialID string `json:"credentialId"`
	Bucket       string `json:"bucket,omitempty"` // s3
	Prefix       string `json:"prefix,omitempty"` // s3: folder in the bucket
	Folder       string `json:"folder,omitempty"` // gdrive: folder ID
	// Sub is, while a run of one source goes, the folder under this
	// destination its archives go to. It is never saved.
	Sub string `json:"-"`
}

// SyncRun is one run of a sync.
type SyncRun struct {
	ID       string     `json:"id"`
	Number   int        `json:"number"`
	Src      string     `json:"src,omitempty"` // the source it ran: "" the first, else a SyncSource ID
	Status   string     `json:"status"`        // queued | running | success | failed | cancelled
	Trigger  string     `json:"trigger"`       // manual | push | schedule | webhook
	By       string     `json:"by,omitempty"`
	Commit   string     `json:"commit,omitempty"`
	Subject  string     `json:"subject,omitempty"`
	Before   string     `json:"before,omitempty"` // git: target tip before the run
	Result   string     `json:"result,omitempty"` // git: same | created | fast-forward | forced | committed; archive: archived
	Ahead    int        `json:"ahead,omitempty"`
	Dropped  int        `json:"dropped,omitempty"`
	Saved    string     `json:"saved,omitempty"` // forced: hub ref that keeps the replaced commits
	As       string     `json:"as,omitempty"`    // commit as: the author, "Name <email>"
	Made     string     `json:"made,omitempty"`  // committed: the new commit on the target
	File     string     `json:"file,omitempty"`  // archive name
	Size     int64      `json:"size,omitempty"`
	Sent     []SyncSent `json:"sent,omitempty"` // archive: each destination's outcome
	Reason   string     `json:"reason,omitempty"`
	Queued   time.Time  `json:"queued"`
	Started  time.Time  `json:"started,omitempty"`
	Finished time.Time  `json:"finished,omitempty"`
}

// SyncSent is what happened at one destination.
type SyncSent struct {
	Dest string `json:"dest"`
	OK   bool   `json:"ok"`
	Ref  string `json:"ref,omitempty"` // object key or Drive file ID
	Err  string `json:"err,omitempty"`
}

// SyncUpload is an archive Dockup uploaded.
type SyncUpload struct {
	Dest string    `json:"dest"`
	Src  string    `json:"src,omitempty"` // the source it came from
	Ref  string    `json:"ref"`
	Name string    `json:"name"`
	Size int64     `json:"size"`
	Run  int       `json:"run"`
	Time time.Time `json:"time"`
}

type State struct {
	Users       []*User       `json:"users"`
	Sessions    []*Session    `json:"sessions"`
	Tokens      []*APIToken   `json:"tokens"`
	Servers     []*Server     `json:"servers"`
	Credentials []*Credential `json:"credentials"`
	Projects    []*Project    `json:"projects"`
	Sections    []*Section    `json:"sections,omitempty"`
	Drafts      []*Draft      `json:"drafts,omitempty"`
	Previews    []*Preview    `json:"previews,omitempty"`
	Syncs       []*Sync       `json:"syncs,omitempty"`
	// Builds is the live set of builds: every queued or running one and the
	// newest finished ones of each project. The whole history is in
	// history.db (see Store.Builds). state.json no longer holds builds or
	// the audit log; both fields stay for older files and for backups.
	Builds     []*Build        `json:"builds"`
	Audit      []*Audit        `json:"audit"`
	Settings   Settings        `json:"settings"`
	Onboarding Onboarding      `json:"onboarding"`
	GitHub     *GitHubApp      `json:"githubApp,omitempty"`
	NextNum    map[string]int  `json:"nextNum"`
	Instance   *Instance       `json:"instance,omitempty"`
	Backups    []*BackupRecord `json:"backups,omitempty"`
	Outages    []*Outage       `json:"outages,omitempty"`
}

type Store struct {
	mu   sync.RWMutex
	wmu  sync.Mutex // serialises writes of state.json and the history
	dir  string
	st   State // Builds holds only the live set; Audit stays empty
	key  []byte
	save chan struct{}
	hist *history
	// written is the hash of each live build as last saved to the history,
	// and saved the hash of state.json as last written (both under wmu).
	written map[string][32]byte
	saved   [32]byte
}

func Open(dir string) (*Store, error) {
	for _, sub := range []string{"logs", "logos"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o750); err != nil {
			return nil, err
		}
	}
	s := &Store{dir: dir, save: make(chan struct{}, 1)}
	st, hist, written, err := load(dir)
	if err != nil {
		return nil, err
	}
	k, err := loadKey(dir)
	if err != nil {
		hist.close()
		return nil, err
	}
	s.st, s.key, s.hist, s.written = st, k, hist, written
	go s.flusher()
	return s, nil
}

// load reads state.json and opens the history database. Builds and audit
// entries that an older state.json still holds are moved into the database
// first, and state.json is written again without them (the old file is
// kept once as state.json.pre-sqlite).
func load(dir string) (State, *history, map[string][32]byte, error) {
	st, err := readState(dir)
	if err != nil {
		return st, nil, nil, err
	}
	hist, err := openHistory(dir)
	if err != nil {
		return st, nil, nil, fmt.Errorf("open %s: %w", HistoryFile, err)
	}
	if len(st.Builds) > 0 || len(st.Audit) > 0 {
		if err := hist.importState(st.Builds, st.Audit); err != nil {
			hist.close()
			return st, nil, nil, fmt.Errorf("move build history into %s: %w", HistoryFile, err)
		}
		st.Builds, st.Audit = nil, nil
		b, err := json.MarshalIndent(&st, "", " ")
		if err != nil {
			hist.close()
			return st, nil, nil, err
		}
		keepPreSQLite(dir)
		if err := writeState(dir, b); err != nil {
			hist.close()
			return st, nil, nil, err
		}
	}
	st.Audit = nil
	st.Builds, err = hist.live()
	if err != nil {
		hist.close()
		return st, nil, nil, err
	}
	written := map[string][32]byte{}
	for _, b := range st.Builds {
		if js, err := json.Marshal(b); err == nil {
			written[b.ID] = buildHash(js)
		}
	}
	return st, hist, written, nil
}

// readState loads state.json from dir, or an empty state when there is none.
func readState(dir string) (State, error) {
	var st State
	st.NextNum = map[string]int{}
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		if err := json.Unmarshal(b, &st); err != nil {
			return st, err
		}
		if st.NextNum == nil {
			st.NextNum = map[string]int{}
		}
		for _, se := range st.Sessions { // sessions from 0.1.x had no ID
			if se.ID == "" {
				se.ID = NewID()
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return st, err
	}
	if len(st.Sections) == 0 {
		st.Sections = DefaultSections()
	}
	if st.Settings.DefaultRole == "" {
		st.Settings.DefaultRole = "viewer"
	}
	return st, nil
}

// Reload reads state.json and the key again, after a restore replaced them.
func (s *Store) Reload() error {
	k, err := loadKey(s.dir)
	if err != nil {
		return err
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.mu.Lock()
	old := s.hist
	s.hist = nil
	s.mu.Unlock()
	old.close() // a restore may have replaced the database file
	st, hist, written, err := load(s.dir)
	if err != nil {
		if h, herr := openHistory(s.dir); herr == nil {
			s.mu.Lock()
			s.hist = h
			s.mu.Unlock()
		}
		return err
	}
	s.mu.Lock()
	s.st, s.key, s.hist, s.written, s.saved = st, k, hist, written, [32]byte{}
	s.mu.Unlock()
	return nil
}

// Key returns the 32-byte key that seals secrets. Only backups need it.
func (s *Store) Key() []byte { return append([]byte(nil), s.key...) }

// Export returns state.json as a backup holds it: no sessions, and without
// build history and the audit log unless history is set.
func (s *Store) Export(history bool) ([]byte, error) {
	s.mu.RLock()
	st := s.st
	st.Sessions, st.Builds, st.Audit = nil, nil, nil
	b, err := json.Marshal(&st) // a deep copy: the lock is not held below
	s.mu.RUnlock()
	if err != nil {
		return nil, err
	}
	var out State
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	if history {
		// the same shape as before history.db, so any Dockup can restore it
		out.Builds, out.Audit = s.allHistory()
	}
	return json.MarshalIndent(&out, "", " ")
}

// CheckKey reports whether the key opens the secrets already in the state.
// A hub started with the wrong key (a copied data folder whose
// DOCKUP_SECRET_KEY was left behind) would otherwise run with every
// credential unreadable.
func (s *Store) CheckKey() error {
	var sample string
	s.View(func(st *State) {
		for _, c := range st.Credentials {
			if c.Enc != "" {
				sample = c.Enc
				return
			}
		}
		for _, p := range st.Projects {
			if p.EnvEnc != "" {
				sample = p.EnvEnc
				return
			}
		}
		for _, u := range st.Users {
			if u.TOTP != nil && u.TOTP.SecretEnc != "" {
				sample = u.TOTP.SecretEnc
				return
			}
		}
		if st.GitHub != nil && st.GitHub.PrivateKey != "" {
			sample = st.GitHub.PrivateKey
		}
	})
	if sample == "" {
		return nil
	}
	if _, err := s.Open(sample); err != nil {
		how := "the data folder's secret.key"
		if envx.Get("SECRET_KEY") != "" {
			how = "DOCKUP_SECRET_KEY"
		}
		return fmt.Errorf("the saved secrets cannot be opened with %s: this data was made with another key. "+
			"Bring the old secret.key (or set DOCKUP_SECRET_KEY to the old value) and start again; nothing was changed", how)
	}
	return nil
}

func loadKey(dir string) ([]byte, error) {
	if v := envx.Get("SECRET_KEY"); v != "" {
		h := sha256.Sum256([]byte(v))
		return h[:], nil
	}
	p := filepath.Join(dir, "secret.key")
	b, err := os.ReadFile(p)
	switch {
	case err == nil && len(b) == 32:
		return b, nil
	case err == nil:
		// never replace an existing key: every sealed secret depends on it
		return nil, fmt.Errorf("%s is %d bytes, want 32: restore it from a backup, or set DOCKUP_SECRET_KEY", p, len(b))
	case !errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	b = make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, os.WriteFile(p, b, 0o600)
}

func (s *Store) flusher() {
	for range s.save {
		time.Sleep(150 * time.Millisecond)
		s.Flush()
	}
}

// View runs fn with a read lock. fn must not retain pointers after return.
func (s *Store) View(fn func(*State)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(&s.st)
}

// Update runs fn with the write lock and schedules a flush.
func (s *Store) Update(fn func(*State)) {
	s.Mutate(func(st *State) bool { fn(st); return true })
}

// Mutate runs fn with the write lock; state is only persisted when fn reports a
// change. Volatile fields (heartbeats) can be updated without disk writes.
func (s *Store) Mutate(fn func(*State) bool) bool {
	s.mu.Lock()
	changed := fn(&s.st)
	s.mu.Unlock()
	if changed {
		select {
		case s.save <- struct{}{}:
		default:
		}
	}
	return changed
}

// Flush saves the live builds that changed to the history database and
// writes state.json, both synchronously (also used on shutdown). Then
// finished builds beyond the newest LiveFinished of each project leave
// memory; the database keeps them.
func (s *Store) Flush() {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.mu.RLock()
	st := s.st
	st.Builds, st.Audit = nil, nil
	b, err := json.MarshalIndent(&st, "", " ")
	var changed []savedBuild
	var hashes [][32]byte
	for _, x := range s.st.Builds {
		js, jerr := json.Marshal(x)
		if jerr != nil {
			continue
		}
		if h := buildHash(js); s.written[x.ID] != h {
			changed, hashes = append(changed, savedBuild{*x, js}), append(hashes, h)
		}
	}
	hist := s.hist
	s.mu.RUnlock()
	if hist != nil && len(changed) > 0 {
		if hist.put(changed) == nil {
			for i, c := range changed {
				s.written[c.b.ID] = hashes[i]
			}
		}
	}
	if err == nil {
		if h := sha256.Sum256(b); h != s.saved && writeState(s.dir, b) == nil {
			s.saved = h
		}
	}
	s.trim()
}

// trim lets finished builds beyond the newest LiveFinished of each project
// leave memory, once their latest version is in the database. Caller holds
// wmu.
func (s *Store) trim() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hist == nil {
		return
	}
	per := map[string][]*Build{}
	for _, b := range s.st.Builds {
		if !ActiveStatus(b.Status) {
			per[b.ProjectID] = append(per[b.ProjectID], b)
		}
	}
	drop := map[*Build]bool{}
	for _, bs := range per {
		if len(bs) <= LiveFinished {
			continue
		}
		sort.Slice(bs, func(i, j int) bool { return bs[i].Number > bs[j].Number })
		for _, b := range bs[LiveFinished:] {
			if js, err := json.Marshal(b); err == nil && s.written[b.ID] == buildHash(js) {
				drop[b] = true
			}
		}
	}
	if len(drop) == 0 {
		return
	}
	out := s.st.Builds[:0]
	for _, b := range s.st.Builds {
		if drop[b] {
			delete(s.written, b.ID)
			continue
		}
		out = append(out, b)
	}
	for i := len(out); i < len(s.st.Builds); i++ {
		s.st.Builds[i] = nil
	}
	s.st.Builds = out
}

// writeState writes state.json atomically: fsync, then rename.
func writeState(dir string, b []byte) error {
	tmp := filepath.Join(dir, "state.json.tmp")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(b)
	serr := f.Sync() // the rename must never expose a half-written file after a crash
	cerr := f.Close()
	if werr != nil || serr != nil || cerr != nil {
		os.Remove(tmp)
		return errors.Join(werr, serr, cerr)
	}
	return os.Rename(tmp, filepath.Join(dir, "state.json"))
}

// LogPath returns the console log of a build. IDs are always generated by
// NewID (hex); anything else maps to an impossible name so callers can never
// escape the logs directory.
func (s *Store) LogPath(buildID string) string {
	if !ValidID(buildID) {
		buildID = "invalid"
	}
	return filepath.Join(s.dir, "logs", buildID+".log")
}

// LogoPath returns where a project's logo is kept. The file is named by a
// hash of the project ID, so no ID (old formats included) can escape logos/.
func (s *Store) LogoPath(projectID string) string {
	return filepath.Join(s.dir, "logos", Hash("logo:" + projectID)[:32])
}

// ValidID reports whether v looks like an ID produced by NewID.
func ValidID(v string) bool {
	if len(v) != 16 {
		return false
	}
	for _, c := range v {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func (s *Store) Dir() string { return s.dir }

// Seal / Open protect credentials at rest.
func (s *Store) Seal(plain string) string {
	if plain == "" {
		return ""
	}
	blk, _ := aes.NewCipher(s.key)
	g, _ := cipher.NewGCM(blk)
	n := make([]byte, g.NonceSize())
	rand.Read(n)
	return base64.StdEncoding.EncodeToString(g.Seal(n, n, []byte(plain), nil))
}

func (s *Store) Open(enc string) (string, error) {
	if enc == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	blk, _ := aes.NewCipher(s.key)
	g, _ := cipher.NewGCM(blk)
	if len(raw) < g.NonceSize() {
		return "", errors.New("short ciphertext")
	}
	p, err := g.Open(nil, raw[:g.NonceSize()], raw[g.NonceSize():], nil)
	return string(p), err
}

func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func NewSecret(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func Hash(v string) string {
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:])
}
