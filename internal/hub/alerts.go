package hub

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Alert channels: Telegram, Discord, Slack and email. The user only gives
// keys; endpoints are fixed (api.telegram.org, slack.com) or are the webhook
// URLs and SMTP host the user entered. Keys are sealed with the instance key
// and never sent back to the UI.

// down and up are server and service offline alerts (watch.go).
var alertEvents = map[string]bool{"success": true, "failed": true, "health": true, "recovered": true, "cancelled": true, "down": true, "up": true}

// smtpPresets fill host, port and security for the app password mode.
var smtpPresets = map[string]store.AlertEmail{
	"gmail":     {Host: "smtp.gmail.com", Port: 587, Security: "starttls"},
	"outlook":   {Host: "smtp-mail.outlook.com", Port: 587, Security: "starttls"},
	"office365": {Host: "smtp.office365.com", Port: 587, Security: "starttls"},
	"yahoo":     {Host: "smtp.mail.yahoo.com", Port: 465, Security: "tls"},
	"zoho":      {Host: "smtp.zoho.com", Port: 465, Security: "tls"},
	"icloud":    {Host: "smtp.mail.me.com", Port: 587, Security: "starttls"},
}

var (
	reTgToken   = regexp.MustCompile(`^[0-9]{3,15}:[A-Za-z0-9_-]{20,80}$`)
	reTgChat    = regexp.MustCompile(`^(-?[0-9]{1,20}|@[A-Za-z0-9_]{4,32})(:[0-9]{1,10})?$`)
	reSlackCh   = regexp.MustCompile(`^#?[A-Za-z0-9_.-]{1,80}$`)
	reHost      = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	reDiscord   = regexp.MustCompile(`^https://((ptb|canary)\.)?discord(app)?\.com/api/webhooks/[0-9]+/[A-Za-z0-9_-]+$`)
	reSlackHook = regexp.MustCompile(`^https://hooks\.slack\.com/(services|triggers|workflows)/[A-Za-z0-9_/-]+$`)
)

// alertInput is a project alert as the editor sends it: a kind, the events
// and the saved notification credentials it sends with.
type alertInput struct {
	store.Alert
}

var kindLabel = map[string]string{"telegram": "Telegram", "discord": "Discord", "slack": "Slack", "email": "Email", "s3": "S3 storage", "gdrive": "Google Drive"}

func cleanList(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func validEmail(v string) bool {
	if strings.ContainsAny(v, "\r\n<>,; ") {
		return false
	}
	a, err := mail.ParseAddress(v)
	return err == nil && a.Address == v
}

// shapeAlerts checks project alerts. It runs for the pre-deploy check too,
// so it does not look up the credentials: resolveAlerts does.
func shapeAlerts(in []alertInput) error {
	if len(in) > 20 {
		return errors.New("at most 20 alert channels")
	}
	ids := map[string]bool{}
	for i := range in {
		a := &in[i]
		a.ChatIDs, a.Channels, a.Email, a.SecretEnc, a.Hint = nil, nil, nil, "", ""
		a.Name = strings.TrimSpace(a.Name)
		if a.ID == "" || !store.ValidID(a.ID) {
			a.ID = store.NewID()
		}
		if ids[a.ID] {
			a.ID = store.NewID()
		}
		ids[a.ID] = true
		if len(a.Name) > 60 {
			return errors.New("alert channel names are limited to 60 characters")
		}
		if !store.NotifyKinds[a.Kind] {
			return errors.New("alert channel kind must be telegram, discord, slack or email")
		}
		label := alertLabel(a.Alert)
		ev := cleanList(a.Events)
		for _, e := range ev {
			if !alertEvents[e] {
				return fmt.Errorf("%s: unknown event %q", label, e)
			}
		}
		a.Events = ev
		if a.Enabled && len(ev) == 0 {
			return fmt.Errorf("%s: choose at least one event", label)
		}
		a.CredIDs = cleanList(a.CredIDs)
		if len(a.CredIDs) > 10 {
			return fmt.Errorf("%s: pick at most 10 credentials", label)
		}
		if a.Enabled && len(a.CredIDs) == 0 {
			return fmt.Errorf("%s: pick a saved %s credential to send with", label, kindLabel[a.Kind])
		}
	}
	return nil
}

// shapeNotify checks where a notification credential sends: chat IDs, Slack
// channels or the email settings.
func shapeNotify(a *store.Alert) error {
	label := alertLabel(*a)
	a.ChatIDs, a.Channels = cleanList(a.ChatIDs), cleanList(a.Channels)
	switch a.Kind {
	case "telegram":
		a.Channels, a.Email = nil, nil
		if len(a.ChatIDs) == 0 || len(a.ChatIDs) > 20 {
			return fmt.Errorf("%s: add 1 to 20 chat IDs", label)
		}
		for _, c := range a.ChatIDs {
			if !reTgChat.MatchString(c) {
				return fmt.Errorf("%s: chat ID %q should be a number such as -1001234567890, or @channelname", label, c)
			}
		}
	case "discord":
		a.ChatIDs, a.Channels, a.Email = nil, nil, nil
	case "slack":
		a.ChatIDs, a.Email = nil, nil
		if len(a.Channels) > 10 {
			return fmt.Errorf("%s: at most 10 channels", label)
		}
		for _, c := range a.Channels {
			if !reSlackCh.MatchString(c) {
				return fmt.Errorf("%s: channel %q should look like #deploys or C0123456789", label, c)
			}
		}
	case "email":
		a.ChatIDs, a.Channels = nil, nil
		if err := shapeEmail(a); err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
	default:
		return errors.New("kind must be telegram, discord, slack or email")
	}
	return nil
}

func shapeEmail(a *store.Alert) error {
	if a.Email == nil {
		return errors.New("email settings missing")
	}
	e := a.Email
	e.Username, e.From, e.Host = strings.TrimSpace(e.Username), strings.TrimSpace(e.From), strings.ToLower(strings.TrimSpace(e.Host))
	e.To = cleanList(e.To)
	switch e.Mode {
	case "app":
		pre, ok := smtpPresets[e.Provider]
		if !ok {
			return errors.New("choose a mail provider")
		}
		e.Host, e.Port, e.Security = pre.Host, pre.Port, pre.Security
		if !validEmail(e.Username) {
			return errors.New("enter the email address you sign in with")
		}
		if e.From == "" {
			e.From = e.Username
		}
	case "smtp":
		e.Provider = ""
		if !reHost.MatchString(e.Host) {
			return errors.New("enter the SMTP host, such as smtp.example.com")
		}
		switch e.Security {
		case "starttls", "tls", "none":
		default:
			return errors.New("security must be STARTTLS, TLS or none")
		}
		if e.Port == 0 {
			e.Port = map[string]int{"starttls": 587, "tls": 465, "none": 25}[e.Security]
		}
		if e.Port < 1 || e.Port > 65535 {
			return errors.New("port must be between 1 and 65535")
		}
		if e.Security == "none" && e.Username != "" {
			return errors.New("a password is never sent without TLS: choose STARTTLS or TLS, or leave the username empty")
		}
		if len(e.Username) > 200 || strings.ContainsAny(e.Username, "\r\n") {
			return errors.New("invalid username")
		}
	default:
		return errors.New("choose app password or SMTP host")
	}
	if !validEmail(e.From) {
		return errors.New("the From address is not a valid email address")
	}
	if len(e.To) == 0 || len(e.To) > 20 {
		return errors.New("add 1 to 20 recipients")
	}
	for _, t := range e.To {
		if !validEmail(t) {
			return fmt.Errorf("recipient %q is not a valid email address", t)
		}
	}
	return nil
}

func alertLabel(a store.Alert) string {
	if a.Name != "" {
		return a.Name
	}
	return kindLabel[a.Kind] + " alert"
}

// checkSecret validates the keys of a channel whose shape is valid.
func checkSecret(a store.Alert, s *store.AlertSecret) error {
	label := alertLabel(a)
	s.BotToken, s.Password = strings.TrimSpace(s.BotToken), strings.TrimSpace(s.Password)
	s.Webhooks = cleanList(s.Webhooks)
	switch a.Kind {
	case "telegram":
		s.Webhooks, s.Password = nil, ""
		if !reTgToken.MatchString(s.BotToken) {
			return fmt.Errorf("%s: the bot token from @BotFather looks like 123456789:AA…", label)
		}
	case "discord":
		s.BotToken, s.Password = "", ""
		if len(s.Webhooks) == 0 || len(s.Webhooks) > 10 {
			return fmt.Errorf("%s: add 1 to 10 webhook URLs", label)
		}
		for _, u := range s.Webhooks {
			if !reDiscord.MatchString(u) {
				return fmt.Errorf("%s: a webhook URL starts with https://discord.com/api/webhooks/", label)
			}
		}
	case "slack":
		s.Password = ""
		if len(s.Webhooks) > 10 {
			return fmt.Errorf("%s: at most 10 webhook URLs", label)
		}
		for _, u := range s.Webhooks {
			if !reSlackHook.MatchString(u) {
				return fmt.Errorf("%s: an incoming webhook URL starts with https://hooks.slack.com/", label)
			}
		}
		if s.BotToken != "" && (!strings.HasPrefix(s.BotToken, "xoxb-") || len(s.BotToken) > 200 || strings.ContainsAny(s.BotToken, " \r\n")) {
			return fmt.Errorf("%s: a bot token starts with xoxb-", label)
		}
		if s.BotToken != "" && len(a.Channels) == 0 {
			return fmt.Errorf("%s: add the channels the bot posts to", label)
		}
		if len(s.Webhooks) == 0 && s.BotToken == "" {
			return fmt.Errorf("%s: add a webhook URL or a bot token", label)
		}
	case "email":
		s.BotToken, s.Webhooks = "", nil
		if a.Email != nil && a.Email.Username != "" && s.Password == "" {
			return fmt.Errorf("%s: enter the password", label)
		}
		if len(s.Password) > 500 {
			return fmt.Errorf("%s: password too long", label)
		}
	}
	return nil
}

func alertHint(a store.Alert, s store.AlertSecret) string {
	plural := func(n int, w string) string {
		if n == 1 {
			return "1 " + w
		}
		return strconv.Itoa(n) + " " + w + "s"
	}
	switch a.Kind {
	case "telegram":
		t := s.BotToken
		if len(t) > 4 {
			t = t[len(t)-4:]
		}
		return "bot token ending " + t
	case "discord":
		return plural(len(s.Webhooks), "webhook")
	case "slack":
		parts := []string{}
		if len(s.Webhooks) > 0 {
			parts = append(parts, plural(len(s.Webhooks), "webhook"))
		}
		if s.BotToken != "" {
			parts = append(parts, "bot token")
		}
		return strings.Join(parts, " · ")
	case "email":
		if s.Password != "" {
			return "password saved"
		}
		return "no password"
	}
	return ""
}

func (h *Hub) openAlert(a store.Alert) (store.AlertSecret, error) {
	var s store.AlertSecret
	raw, err := h.db.Open(a.SecretEnc)
	if err != nil {
		return s, errors.New("cannot decrypt the saved keys")
	}
	if raw != "" {
		err = json.Unmarshal([]byte(raw), &s)
	}
	return s, err
}

// resolveAlerts checks that each alert's credentials exist and are of its
// kind. It runs inside the store's write lock.
func resolveAlerts(s *store.State, in []alertInput) ([]store.Alert, error) {
	var out []store.Alert
	for _, a := range in {
		for _, id := range a.CredIDs {
			c := credByID(s, id)
			if c == nil {
				return nil, fmt.Errorf("%s: a picked credential no longer exists", alertLabel(a.Alert))
			}
			if c.Kind != a.Kind {
				return nil, fmt.Errorf("%s: %s is not a %s credential", alertLabel(a.Alert), c.Name, kindLabel[a.Kind])
			}
		}
		out = append(out, a.Alert)
	}
	return out, nil
}

func credByID(s *store.State, id string) *store.Credential {
	for _, c := range s.Credentials {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// credTarget is a notification credential as a channel sendAlert can use.
func credTarget(c *store.Credential) store.Alert {
	a := store.Alert{ID: c.ID, Kind: c.Kind, Name: c.Name, SecretEnc: c.Enc, Hint: c.Hint}
	if n := c.Notify; n != nil {
		a.ChatIDs = append([]string{}, n.ChatIDs...)
		a.Channels = append([]string{}, n.Channels...)
		if n.Email != nil {
			e := *n.Email
			e.To = append([]string{}, e.To...)
			a.Email = &e
		}
	}
	return a
}

// notifyView is the non-secret part of a notification credential for the UI.
func notifyView(c *store.Credential) *store.Notify {
	if !store.NotifyKinds[c.Kind] {
		return nil
	}
	t := credTarget(c)
	return &store.Notify{ChatIDs: t.ChatIDs, Channels: t.Channels, Email: t.Email}
}

// alertView is what the UI gets: no keys; non-admins see only kind and events.
func alertView(in []store.Alert, admin bool) []store.Alert {
	out := []store.Alert{}
	for _, a := range in {
		a.SecretEnc, a.Hint, a.ChatIDs, a.Channels, a.Email = "", "", nil, nil, nil
		a.Events = append([]string{}, a.Events...)
		if admin {
			a.CredIDs = append([]string{}, a.CredIDs...)
		} else {
			a.CredIDs = nil
		}
		out = append(out, a)
	}
	return out
}

// credInput is a credential as the Credentials page sends it. Keys nil keeps
// the saved keys of a notification credential.
type credInput struct {
	ID     string             `json:"id"`
	Name   string             `json:"name"`
	Kind   string             `json:"kind"`
	Secret string             `json:"secret"` // git-token, ssh-key
	Notify *store.Notify      `json:"notify"`
	Keys   *store.AlertSecret `json:"keys"`
	// Storage is an s3 or gdrive credential: where it connects, and new keys
	// (nil keeps the saved ones).
	Storage *storageInput `json:"storage"`
	// Registry is a registry credential: where and who signs in, and the
	// servers that log in with it. The password comes in Secret.
	Registry *registryInput `json:"registry"`
}

// storageInput is the form of a storage credential.
type storageInput struct {
	Endpoint string       `json:"endpoint"` // s3
	Region   string       `json:"region"`   // s3
	Keys     *storageKeys `json:"keys"`
}

// storageKeys are a storage credential's secrets: an S3 key pair, or a
// Google Drive key (a service account JSON file, or OAuth client values).
type storageKeys struct {
	AccessKey    string `json:"accessKey,omitempty"`
	SecretKey    string `json:"secretKey,omitempty"`
	ServiceJSON  string `json:"serviceJson,omitempty"`
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	RefreshToken string `json:"refreshToken,omitempty"`
}

// notifyCred checks a notification credential and returns it as a channel
// with its keys: the new ones, or the ones saved in prev.
func (h *Hub) notifyCred(in credInput, prev *store.Credential) (store.Alert, store.AlertSecret, error) {
	var sec store.AlertSecret
	a := store.Alert{Kind: in.Kind, Name: strings.TrimSpace(in.Name)}
	if in.Notify != nil {
		a.ChatIDs, a.Channels = in.Notify.ChatIDs, in.Notify.Channels
		if in.Notify.Email != nil {
			e := *in.Notify.Email
			a.Email = &e
		}
	}
	if err := shapeNotify(&a); err != nil {
		return a, sec, err
	}
	switch {
	case in.Keys != nil:
		sec = *in.Keys
	case prev != nil && prev.Kind == in.Kind:
		a.SecretEnc = prev.Enc
		s, err := h.openAlert(a)
		if err != nil {
			return a, sec, fmt.Errorf("%s: %w", alertLabel(a), err)
		}
		sec = s
	case in.Kind != "email":
		return a, sec, fmt.Errorf("%s: enter the keys", alertLabel(a))
	}
	if err := checkSecret(a, &sec); err != nil {
		return a, sec, err
	}
	a.SecretEnc = ""
	return a, sec, nil
}

// migrateAlerts moves keys typed into project alerts, from before alerts
// used saved credentials, into notification credentials. Channels with the
// same keys and targets share one credential. It runs inside the write lock.
func (h *Hub) migrateAlerts(s *store.State) {
	seen := map[string]string{}
	names := map[string]bool{}
	for _, c := range s.Credentials {
		names[strings.ToLower(c.Kind+"/"+c.Name)] = true
	}
	for _, p := range s.Projects {
		for i := range p.Alerts {
			a := &p.Alerts[i]
			if len(a.CredIDs) > 0 || (a.SecretEnc == "" && a.Email == nil && len(a.ChatIDs) == 0) {
				continue
			}
			sec, err := h.openAlert(*a)
			if err != nil {
				log.Printf("alert %s of %s: keys not moved to credentials: %v", alertLabel(*a), p.Name, err)
				continue
			}
			raw, _ := json.Marshal(sec)
			n := store.Notify{ChatIDs: a.ChatIDs, Channels: a.Channels, Email: a.Email}
			nraw, _ := json.Marshal(n)
			key := a.Kind + "\x00" + string(raw) + "\x00" + string(nraw)
			id, ok := seen[key]
			if !ok {
				base := a.Name
				if base == "" {
					base = kindLabel[a.Kind]
				}
				name := base
				for k := 2; names[strings.ToLower(a.Kind+"/"+name)]; k++ {
					name = base + " " + strconv.Itoa(k)
				}
				names[strings.ToLower(a.Kind+"/"+name)] = true
				c := &store.Credential{ID: store.NewID(), Name: name, Kind: a.Kind, Enc: h.db.Seal(string(raw)),
					Hint: alertHint(*a, sec), Created: time.Now(), Notify: &n}
				s.Credentials = append(s.Credentials, c)
				id = c.ID
				seen[key] = id
				log.Printf("alert keys of %s moved to credential %q", p.Name, name)
			}
			a.CredIDs = []string{id}
			a.ChatIDs, a.Channels, a.Email, a.SecretEnc, a.Hint = nil, nil, nil, "", ""
		}
	}
}

// ---------------- message ----------------

// alertMsg is one notification, shaped once and drawn by each channel in its
// own format (Telegram HTML, Discord embed, Slack blocks, HTML email).
type alertMsg struct {
	Event    string // success | failed | health | recovered | cancelled | approval | test | down | up | started (syncs)
	Emoji    string
	Head     string // "api #42 deployed", without the emoji
	Summary  string // one plain sentence
	Fields   []alertField
	ListHead string // heading over Commits
	Commits  []alertCommit
	More     int    // commits left out of Commits
	Reason   string // failure reason, shown as a code block
	Link     string // the build in the hub, when a public URL is set
	When     time.Time
}

type alertField struct {
	Label, Value string
	Code         bool   // monospace
	URL          string // optional link on the value
}

type alertCommit struct{ SHA, URL, Subject, Author string }

func (m alertMsg) title() string { return strings.TrimSpace(m.Emoji + " " + m.Head) }

// color is the status colour used for Discord embeds, Slack bars and email.
func (m alertMsg) color() int {
	switch m.Event {
	case "success", "recovered", "test", "up":
		return 0x22C55E
	case "health", "approval":
		return 0xF59E0B
	case "failed", "down":
		return 0xEF4444
	case "started":
		return 0x3B82F6
	}
	return 0x94A3B8
}

func (m alertMsg) hex() string { return fmt.Sprintf("#%06X", m.color()) }

// text is the plain version: Slack fallback, email text part, generic webhooks.
func (m alertMsg) text() string {
	var b strings.Builder
	b.WriteString(m.title())
	if m.Summary != "" {
		b.WriteString("\n" + m.Summary)
	}
	if len(m.Fields) > 0 {
		b.WriteString("\n")
		for _, f := range m.Fields {
			b.WriteString("\n" + f.Label + ": " + f.Value)
		}
	}
	if len(m.Commits) > 0 {
		b.WriteString("\n\n" + m.ListHead + ":")
		for _, c := range m.Commits {
			b.WriteString("\n  " + c.SHA + "  " + c.Subject)
			if c.Author != "" {
				b.WriteString(" (" + c.Author + ")")
			}
		}
		if m.More > 0 {
			b.WriteString("\n  … and " + strconv.Itoa(m.More) + " more")
		}
	}
	if m.Reason != "" {
		b.WriteString("\n\nReason:\n" + m.Reason)
	}
	if m.Link != "" {
		b.WriteString("\n\nOpen in Dockup: " + m.Link)
	}
	return b.String()
}

// cut shortens s to n runes.
func cut(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func shortSHA(c string) string {
	if len(c) > 7 {
		return c[:7]
	}
	return c
}

func fmtDur(d time.Duration) string {
	d = d.Round(time.Second)
	switch {
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s"
	case d < time.Hour:
		return fmt.Sprintf("%dm %02ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh %02dm", int(d.Hours()), int(d.Minutes())%60)
}

func countWord(n int, w string) string {
	if n == 1 {
		return "1 " + w
	}
	return strconv.Itoa(n) + " " + w + "s"
}

var stageLabel = map[string]string{"checkout": "Checkout", "prepare": "Prepare", "pre-deploy": "Pre hook", "pull": "Pull", "build": "Build",
	"up": "Compose up", "restart": "Restart", "stop": "Stop", "down": "Down", "scale": "Load balancer", "health": "Health check", "post-deploy": "Post hook"}

var triggerLabel = map[string]string{"manual": "Manual", "webhook": "Git push", "schedule": "Schedule", "scm": "New commits (git poll)", triggerRollback: "Automatic rollback", "chain": "Deploy chain"}

// lastStage names the stage b reached last, as alerts write it.
func lastStage(b store.Build) string {
	if len(b.Stages) == 0 {
		return ""
	}
	n := b.Stages[len(b.Stages)-1].Name
	if l := stageLabel[n]; l != "" {
		return l
	}
	return n
}

var reRepoWeb = regexp.MustCompile(`^(?:https://(?:[^@/]+@)?|ssh://git@|git@)(github\.com|gitlab\.com|bitbucket\.org)[:/]([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+?)(?:\.git)?/?$`)

// commitURL links a commit on GitHub, GitLab or Bitbucket; other hosts get none.
func commitURL(repo, sha string) string {
	g := reRepoWeb.FindStringSubmatch(strings.TrimSpace(repo))
	if g == nil || sha == "" {
		return ""
	}
	path := "/commit/"
	switch g[1] {
	case "gitlab.com":
		path = "/-/commit/"
	case "bitbucket.org":
		path = "/commits/"
	}
	return "https://" + g[1] + "/" + g[2] + path + sha
}

// changesLine says how the deployed commit relates to the previous deploy.
func changesLine(c *store.Changes) string {
	if c == nil {
		return ""
	}
	since := shortSHA(c.Since)
	if c.SinceBuild > 0 {
		since = "#" + strconv.Itoa(c.SinceBuild)
	}
	switch c.Kind {
	case "first":
		return "First deploy"
	case "same":
		return "No new commits since " + since
	case "ahead":
		return countWord(c.Count, "new commit") + " since " + since
	case "back":
		return "Went back " + countWord(c.Back, "commit") + " from " + since
	case "diverged":
		return "History rewritten since " + since + ": " + countWord(c.Count, "new commit") + ", " + strconv.Itoa(c.Back) + " dropped"
	}
	return ""
}

func (h *Hub) buildMsg(p store.Project, b store.Build, ev map[string]bool) alertMsg {
	m := alertMsg{When: b.Finished}
	if m.When.IsZero() {
		m.When = time.Now()
	}
	n := p.Name + " #" + strconv.Itoa(b.Number)
	if b.Preview > 0 {
		n = p.Name + " PR #" + strconv.Itoa(b.Preview) + " preview"
	}
	sha := shortSHA(b.Commit)
	took := ""
	if !b.Started.IsZero() && !b.Finished.IsZero() {
		took = fmtDur(b.Finished.Sub(b.Started))
	}
	server := ""
	h.db.View(func(s *store.State) {
		if sv := h.serverByID(s, b.ServerID); sv != nil {
			server = sv.Name
		}
	})
	failedAt := ""
	for _, s := range b.Stages {
		if s.Status == "failed" {
			failedAt = stageLabel[s.Name]
			if failedAt == "" {
				failedAt = s.Name
			}
			break
		}
	}
	verb := map[string]string{"deploy": "deployed", "rollback": "rolled back", "restart": "restarted", "stop": "stopped", "down": "taken down", "pull": "pulled"}[b.Action]
	if verb == "" {
		verb = "finished"
	}
	in := func(s string) string {
		if took == "" {
			return s + "."
		}
		return s + " in " + took + "."
	}
	switch {
	case ev["health"]:
		m.Event, m.Emoji, m.Head = "health", "🩺", n+" failed its health check"
		m.Summary = "The stack started but did not answer its health check"
		if p.HealthURL != "" {
			m.Summary += " at " + p.HealthURL
		}
		m.Summary += "."
	case ev["failed"] && b.TimedOut:
		m.Event, m.Emoji, m.Head = "failed", "⏱️", n+" timed out"
		m.Summary = "Stopped by the deploy timeout of " + minutesText(deployTimeout(&p))
		if st := lastStage(b); st != "" {
			m.Summary += " during the " + st + " stage"
		}
		m.Summary += "."
	case ev["failed"]:
		m.Event, m.Emoji, m.Head = "failed", "❌", n+" failed"
		if failedAt != "" {
			m.Summary = "Stopped at the " + failedAt + " stage"
		} else {
			m.Summary = "The " + b.Action + " did not finish"
		}
		if took != "" {
			m.Summary += " after " + took
		}
		m.Summary += "."
	case ev["recovered"]:
		m.Event, m.Emoji, m.Head = "recovered", "💚", n+" is back to green"
		m.Summary = in("The last build failed; this one " + verb + " cleanly")
		if b.RollbackOf > 0 && sha != "" {
			m.Emoji, m.Head = "↩️", n+" rolled back"
			m.Summary = in("Rolled back automatically to " + sha + " on " + orWord(server, "the server") + " after build #" + strconv.Itoa(b.RollbackOf) + " failed")
		}
	case ev["success"]:
		m.Event, m.Emoji, m.Head = "success", "✅", n+" "+verb
		switch {
		case b.Action == "rollback" && sha != "" && b.RollbackOf > 0:
			m.Emoji, m.Summary = "↩️", in("Rolled back automatically to "+sha+" on "+orWord(server, "the server")+" after build #"+strconv.Itoa(b.RollbackOf)+" failed")
		case b.Action == "rollback" && sha != "":
			m.Emoji, m.Summary = "↩️", in("Rolled back to "+sha+" on "+orWord(server, "the server"))
		case sha != "" && b.Action == "deploy" && b.Branch != "":
			m.Summary = in("Deployed " + sha + " from branch " + b.Branch + " (one-off test) to " + orWord(server, "the server"))
		case sha != "" && (b.Action == "deploy"):
			m.Summary = in("Deployed " + sha + " to " + orWord(server, "the server"))
		default:
			m.Summary = in(strings.ToUpper(verb[:1]) + verb[1:] + " on " + orWord(server, "the server"))
		}
	case b.Approval != nil && b.Approval.State == "rejected":
		m.Event, m.Emoji, m.Head = "cancelled", "🚫", n+" was rejected"
		m.Summary = b.Approval.By + " rejected the " + b.Action + ", so it did not run."
		if b.Approval.Note != "" {
			m.Summary = b.Approval.By + " rejected the " + b.Action + ": " + cut(b.Approval.Note, 200)
		}
	case b.Approval != nil && b.Approval.State == "expired":
		m.Event, m.Emoji, m.Head = "cancelled", "⌛", n+" expired"
		m.Summary = "Nobody approved the " + b.Action + " in time, so it did not run."
	default:
		m.Event, m.Emoji, m.Head = "cancelled", "⏹️", n+" was cancelled"
		m.Summary = "Someone stopped the " + b.Action + " before it finished."
		if b.By != "" {
			m.Summary = b.By + " stopped the " + b.Action + " before it finished."
		}
	}

	if b.Status == "failed" {
		switch ar := b.AutoRollback; {
		case b.RollbackOf > 0:
			m.Summary += " This was the automatic rollback of build #" + strconv.Itoa(b.RollbackOf) + ", so Dockup will not roll back again: the stack needs a look."
		case ar != nil && ar.Build > 0:
			m.Summary += " Rolling back automatically to " + shortSHA(ar.Commit) + ", the last good deploy (build #" + strconv.Itoa(ar.Build) + ")."
		case ar != nil && ar.Note != "":
			m.Summary += " " + ar.Note
		}
	}

	add := func(label, value string, code bool, url string) {
		if value != "" {
			m.Fields = append(m.Fields, alertField{Label: label, Value: value, Code: code, URL: url})
		}
	}
	add("Project", p.Name, false, "")
	if b.Preview > 0 {
		h.previewAlertFields(p, b, add)
	}
	add("Server", server, false, "")
	if p.Source.Kind == "git" && b.Preview == 0 {
		if b.Branch != "" {
			add("Branch", b.Branch+" (one-off, saved branch is "+savedBranch(&p)+")", true, "")
		} else {
			add("Branch", savedBranch(&p), true, "")
		}
	}
	if sha != "" {
		v := sha
		if b.Changes != nil && b.Changes.Subject != "" {
			v += " · " + cut(b.Changes.Subject, 80)
		}
		add("Commit", v, false, commitURL(p.Source.Repo, b.Commit))
	}
	if b.Changes != nil {
		add("Author", b.Changes.Author, false, "")
	}
	by := triggerLabel[b.Trigger]
	if by == "" {
		by = b.Trigger
	}
	if b.By != "" {
		by += " by " + b.By
	}
	add("Triggered", by, false, "")
	add("Duration", took, false, "")
	if b.Changes != nil {
		add("Changes", changesLine(b.Changes), false, "")
		total := b.Changes.Count
		m.ListHead = "New commits"
		if b.Changes.Kind == "back" {
			total = b.Changes.Back
			m.ListHead = "Commits rolled back"
		}
		for i, c := range b.Changes.Commits {
			if i == 5 {
				break
			}
			m.Commits = append(m.Commits, alertCommit{SHA: shortSHA(c.SHA), URL: commitURL(p.Source.Repo, c.SHA), Subject: cut(c.Subject, 90), Author: c.Author})
		}
		if total > len(m.Commits) {
			m.More = total - len(m.Commits)
		}
	}
	if b.Reason != "" && b.Status == "failed" {
		m.Reason = cut(b.Reason, 600)
	}
	if b.Failure != nil && b.Status == "failed" {
		// where it failed and the lines that show why, from the log
		if at := failurePlace(b.Failure); at != "" {
			add("Failed at", at, false, "")
		}
		if t := failureText(b.Failure); t != "" && t != b.Reason {
			m.Reason = cut(strings.TrimSpace(m.Reason+"\n\n"+t), 1500)
		}
	}
	if h.cfg.PublicURL != "" {
		m.Link = strings.TrimRight(h.cfg.PublicURL, "/") + "/#/builds/" + b.ID
		if b.Failure != nil && b.Failure.Line > 0 && b.Status == "failed" {
			m.Link += "?line=" + strconv.Itoa(b.Failure.Line) // opens the log at the cause
		}
	}
	return m
}

func orWord(s, alt string) string {
	if s == "" {
		return alt
	}
	return s
}

// ---------------- sending ----------------

// buildEvents lists the events a finished build counts as.
func buildEvents(b store.Build, prev string) map[string]bool {
	ev := map[string]bool{}
	switch b.Status {
	case "success":
		ev["success"] = true
		if prev == "failed" {
			ev["recovered"] = true
		}
	case "failed":
		ev["failed"] = true
		for _, s := range b.Stages {
			if s.Name == "health" && s.Status == "failed" {
				ev["health"] = true
			}
		}
	case "cancelled":
		ev["cancelled"] = true
	}
	return ev
}

// sendAlerts fires every enabled channel that asked for one of the events,
// through each credential it picked.
func (h *Hub) sendAlerts(p store.Project, b store.Build, prev string) {
	if len(p.Alerts) == 0 {
		return
	}
	ev := buildEvents(b, prev)
	type target struct {
		label string
		a     store.Alert
	}
	var ts []target
	sent := map[string]bool{}
	h.db.View(func(s *store.State) {
		for _, a := range p.Alerts {
			hit := false
			for _, e := range a.Events {
				hit = hit || ev[e]
			}
			if !a.Enabled || !hit {
				continue
			}
			for _, id := range a.CredIDs {
				if c := credByID(s, id); c != nil && c.Kind == a.Kind && !sent[id] {
					sent[id] = true // two channels with one credential send once
					ts = append(ts, target{alertLabel(a) + " (" + c.Name + ")", credTarget(c)})
				}
			}
		}
	})
	if len(ts) == 0 {
		return
	}
	msg := h.buildMsg(p, b, ev)
	for _, t := range ts {
		go func(t target) {
			sec, err := h.openAlert(t.a)
			if err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				err = sendAlert(ctx, t.a, sec, msg)
				cancel()
			}
			if err != nil {
				log.Printf("alert %s for %s #%d not sent: %v", t.label, p.Name, b.Number, err)
				return
			}
			h.db.Update(func(s *store.State) {
				if c := credByID(s, t.a.ID); c != nil {
					c.Used, c.UsedBy = time.Now(), fmt.Sprintf("%s #%d", p.Name, b.Number)
				}
			})
		}(t)
	}
}

var alertHTTP = &http.Client{
	Timeout: 15 * time.Second,
	// webhooks answer directly; never follow a redirect somewhere else
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// postJSON posts v and returns the response body. Errors never carry the
// URL, because webhook URLs and the Telegram URL hold keys.
func postJSON(ctx context.Context, u, bearer string, v any) ([]byte, int, error) {
	body, _ := json.Marshal(v)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(body))
	if err != nil {
		return nil, 0, errors.New("invalid endpoint")
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "Dockup")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := alertHTTP.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, 0, err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return out, resp.StatusCode, nil
}

func sendAlert(ctx context.Context, a store.Alert, s store.AlertSecret, m alertMsg) error {
	var errs []string
	add := func(where string, err error) {
		if err != nil {
			errs = append(errs, where+": "+err.Error())
		}
	}
	switch a.Kind {
	case "telegram":
		for _, chat := range a.ChatIDs {
			add("chat "+chat, sendTelegram(ctx, s.BotToken, chat, m))
		}
	case "discord":
		for i, u := range s.Webhooks {
			add("webhook "+strconv.Itoa(i+1), sendDiscord(ctx, u, m))
		}
	case "slack":
		for i, u := range s.Webhooks {
			add("webhook "+strconv.Itoa(i+1), sendSlackHook(ctx, u, m))
		}
		if s.BotToken != "" {
			for _, c := range a.Channels {
				add("channel "+c, sendSlackBot(ctx, s.BotToken, c, m))
			}
		}
	case "email":
		if a.Email == nil {
			return errors.New("email settings missing")
		}
		add("email", sendEmail(ctx, *a.Email, s.Password, m))
	default:
		return errors.New("unknown channel")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func apiErr(code int, body []byte, field string) error {
	var r map[string]any
	msg := ""
	if json.Unmarshal(body, &r) == nil {
		if v, ok := r[field].(string); ok {
			msg = v
		}
	}
	if msg == "" {
		msg = strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
	}
	if msg == "" {
		return fmt.Errorf("HTTP %d", code)
	}
	return fmt.Errorf("HTTP %d: %s", code, msg)
}

func sendTelegram(ctx context.Context, token, chat string, m alertMsg) error {
	if !reTgToken.MatchString(token) {
		return errors.New("invalid bot token")
	}
	v := map[string]any{"text": m.telegramHTML(), "parse_mode": "HTML", "disable_web_page_preview": true}
	if len([]rune(m.telegramHTML())) > 4000 { // Telegram's limit: send plain text rather than cut a tag
		v = map[string]any{"text": cut(m.text(), 4000), "disable_web_page_preview": true}
	}
	id, thread, _ := strings.Cut(chat, ":")
	v["chat_id"] = id
	if thread != "" {
		v["message_thread_id"], _ = strconv.Atoi(thread)
	}
	body, code, err := postJSON(ctx, "https://api.telegram.org/bot"+token+"/sendMessage", "", v)
	if err != nil {
		return err
	}
	if code != 200 {
		return apiErr(code, body, "description")
	}
	return nil
}

func sendDiscord(ctx context.Context, u string, m alertMsg) error {
	if !reDiscord.MatchString(u) {
		return errors.New("not a Discord webhook URL")
	}
	body, code, err := postJSON(ctx, u, "", map[string]any{"username": "Dockup", "embeds": []any{m.discordEmbed()}})
	if err != nil {
		return err
	}
	if code >= 300 {
		return apiErr(code, body, "message")
	}
	return nil
}

func sendSlackHook(ctx context.Context, u string, m alertMsg) error {
	if !reSlackHook.MatchString(u) {
		return errors.New("not a Slack webhook URL")
	}
	body, code, err := postJSON(ctx, u, "", m.slackPayload())
	if err != nil {
		return err
	}
	if code >= 300 {
		return apiErr(code, body, "error")
	}
	return nil
}

func sendSlackBot(ctx context.Context, token, channel string, m alertMsg) error {
	v := m.slackPayload()
	v["channel"], v["unfurl_links"] = channel, false
	body, code, err := postJSON(ctx, "https://slack.com/api/chat.postMessage", token, v)
	if err != nil {
		return err
	}
	var r struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if code != 200 || json.Unmarshal(body, &r) != nil {
		return apiErr(code, body, "error")
	}
	if !r.OK {
		return errors.New(r.Error)
	}
	return nil
}

// loginAuth is SMTP AUTH LOGIN, which some providers (Microsoft) take
// instead of PLAIN. Like smtp.PlainAuth it refuses a connection without TLS.
type loginAuth struct{ user, pass, host string }

func (a loginAuth) Start(s *smtp.ServerInfo) (string, []byte, error) {
	if !s.TLS {
		return "", nil, errors.New("refusing to send the password without TLS")
	}
	if s.Name != a.host {
		return "", nil, errors.New("wrong host name")
	}
	return "LOGIN", nil, nil
}

func (a loginAuth) Next(from []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(from))) {
	case "username:":
		return []byte(a.user), nil
	case "password:":
		return []byte(a.pass), nil
	}
	return nil, errors.New("unexpected server challenge")
}

func sendEmail(ctx context.Context, e store.AlertEmail, password string, m alertMsg) error {
	addr := net.JoinHostPort(e.Host, strconv.Itoa(e.Port))
	d := &net.Dialer{Timeout: 15 * time.Second}
	var conn net.Conn
	var err error
	if e.Security == "tls" {
		conn, err = (&tls.Dialer{NetDialer: d, Config: &tls.Config{ServerName: e.Host, MinVersion: tls.VersionTLS12}}).DialContext(ctx, "tcp", addr)
	} else {
		conn, err = d.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	dl := time.Now().Add(40 * time.Second)
	if t, ok := ctx.Deadline(); ok && t.Before(dl) {
		dl = t
	}
	conn.SetDeadline(dl)
	c, err := smtp.NewClient(conn, e.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if err := c.Hello("dockup"); err != nil {
		return err
	}
	if e.Security == "starttls" {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("the server does not offer STARTTLS")
		}
		if err := c.StartTLS(&tls.Config{ServerName: e.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if e.Username != "" {
		_, mechs := c.Extension("AUTH")
		var auth smtp.Auth = smtp.PlainAuth("", e.Username, password, e.Host)
		if !strings.Contains(" "+strings.ToUpper(mechs)+" ", " PLAIN ") && strings.Contains(" "+strings.ToUpper(mechs)+" ", " LOGIN ") {
			auth = loginAuth{e.Username, password, e.Host}
		}
		if err := c.Auth(auth); err != nil {
			return fmt.Errorf("sign-in failed: %w", err)
		}
	}
	if err := c.Mail(e.From); err != nil {
		return err
	}
	for _, t := range e.To {
		if err := c.Rcpt(t); err != nil {
			return fmt.Errorf("recipient %s: %w", t, err)
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	subject := strings.NewReplacer("\r", " ", "\n", " ").Replace(m.title())
	var b strings.Builder
	b.WriteString("From: Dockup <" + e.From + ">\r\n")
	b.WriteString("To: " + strings.Join(e.To, ", ") + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("Message-ID: <" + store.NewSecret(12) + "@dockup>\r\n")
	// the SMTP data writer dot-stuffs lines itself
	b.WriteString(m.emailBody("dockup-" + store.NewSecret(12)))
	if _, err := io.WriteString(w, b.String()); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// ---------------- tests ----------------

type alertTestInput struct {
	ProjectID string     `json:"projectId"`
	Name      string     `json:"name"`
	Alert     alertInput `json:"alert"`
}

// testAlert sends a test through each credential a project alert picked.
func (h *Hub) testAlert(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in alertTestInput
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, "bad request")
		return
	}
	list := []alertInput{in.Alert}
	list[0].Enabled = false // events are not needed for a test
	if err := shapeAlerts(list); err != nil {
		fail(w, 400, err.Error())
		return
	}
	a := list[0].Alert
	if len(a.CredIDs) == 0 {
		fail(w, 400, alertLabel(a)+": pick a saved "+kindLabel[a.Kind]+" credential first")
		return
	}
	var ts []store.Alert
	var err error
	h.db.View(func(s *store.State) {
		lr := reachOf(s, u)
		for _, id := range a.CredIDs {
			if u.Limited && !lr.creds[id] {
				err = errors.New(alertLabel(a) + ": you can only use the saved credentials your projects already use")
				return
			}
			c := credByID(s, id)
			if c == nil || c.Kind != a.Kind {
				err = errors.New(alertLabel(a) + ": a picked credential no longer exists")
				return
			}
			ts = append(ts, credTarget(c))
		}
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "your project"
	}
	if len(name) > 80 {
		name = name[:80]
	}
	names := make([]string, len(ts))
	for i, t := range ts {
		names[i] = t.Name
	}
	m := h.testMsg("Test alert for "+name, "If you can read this, "+alertLabel(a)+" reaches you. Real alerts look like this one, with the build's details.",
		alertField{Label: "Project", Value: name}, alertField{Label: "Sent with", Value: strings.Join(names, ", ")},
		alertField{Label: "Events", Value: strings.Join(a.Events, ", ")})
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	var errs []string
	for _, t := range ts {
		sec, e := h.openAlert(t)
		if e == nil {
			e = sendAlert(ctx, t, sec, m)
		}
		if e != nil {
			errs = append(errs, t.Name+": "+e.Error())
		}
	}
	h.audit(r, u.Login, "project.alert.test", name+" "+a.Kind)
	if len(errs) > 0 {
		fail(w, 400, "Not sent. "+strings.Join(errs, "; "))
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// testCred sends a test through a notification credential from the
// Credentials page, saved or not.
func (h *Hub) testCred(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in credInput
	if err := readJSON(r, &in); err != nil || !store.NotifyKinds[in.Kind] {
		fail(w, 400, "only notification credentials can be tested")
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		in.Name = kindLabel[in.Kind]
	}
	var prev *store.Credential
	if in.ID != "" {
		h.db.View(func(s *store.State) {
			if c := credByID(s, in.ID); c != nil {
				cc := *c
				prev = &cc
			}
		})
	}
	a, sec, err := h.notifyCred(in, prev)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	m := h.testMsg("Test from Dockup", "If you can read this, "+a.Name+" is set up. Project alerts sent with it look like this one, with the build's details.",
		alertField{Label: "Credential", Value: a.Name}, alertField{Label: "Kind", Value: kindLabel[a.Kind]})
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	err = sendAlert(ctx, a, sec, m)
	h.audit(r, u.Login, "credential.test", a.Name)
	if err != nil {
		fail(w, 400, "Not sent. "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (h *Hub) testMsg(head, summary string, fields ...alertField) alertMsg {
	var fs []alertField
	for _, f := range fields {
		if f.Value != "" {
			fs = append(fs, f)
		}
	}
	m := alertMsg{Event: "test", Emoji: "🔔", Head: head, Summary: summary, Fields: fs, When: time.Now()}
	if h.cfg.PublicURL != "" {
		m.Link = strings.TrimRight(h.cfg.PublicURL, "/") + "/"
	}
	return m
}
