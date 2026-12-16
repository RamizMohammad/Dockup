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

var alertEvents = map[string]bool{"success": true, "failed": true, "health": true, "recovered": true, "cancelled": true}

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

// alertInput is a channel as the editor sends it. Secret nil keeps the saved keys.
type alertInput struct {
	store.Alert
	Secret *store.AlertSecret `json:"secret"`
}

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

// shapeAlerts checks what can be checked without the keys. It runs for the
// pre-deploy check too.
func shapeAlerts(in []alertInput) error {
	if len(in) > 20 {
		return errors.New("at most 20 alert channels")
	}
	ids := map[string]bool{}
	for i := range in {
		a := &in[i]
		a.SecretEnc, a.Hint = "", ""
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
			return fmt.Errorf("alert channel kind must be telegram, discord, slack or email")
		}
	}
	return nil
}

func shapeEmail(a *alertInput) error {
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
	return map[string]string{"telegram": "Telegram", "discord": "Discord", "slack": "Slack", "email": "Email"}[a.Kind] + " alert"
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

// resolveAlerts turns editor input into stored channels: new keys are checked
// and sealed, missing keys come from the channel saved under the same ID.
func (h *Hub) resolveAlerts(in []alertInput, old []store.Alert) ([]store.Alert, error) {
	var out []store.Alert
	for _, a := range in {
		var sec store.AlertSecret
		if a.Secret != nil {
			sec = *a.Secret
		} else {
			var prev *store.Alert
			for i := range old {
				if old[i].ID == a.ID && old[i].Kind == a.Kind {
					prev = &old[i]
				}
			}
			if prev == nil || prev.SecretEnc == "" {
				if a.Kind == "email" {
					sec = store.AlertSecret{}
				} else {
					return nil, fmt.Errorf("%s: enter the keys", alertLabel(a.Alert))
				}
			} else {
				s, err := h.openAlert(*prev)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", alertLabel(a.Alert), err)
				}
				sec = s
			}
		}
		if err := checkSecret(a.Alert, &sec); err != nil {
			return nil, err
		}
		st := a.Alert
		raw, _ := json.Marshal(sec)
		st.SecretEnc = h.db.Seal(string(raw))
		st.Hint = alertHint(st, sec)
		out = append(out, st)
	}
	return out, nil
}

// alertView is what the UI gets: no keys; non-admins see only kind and events.
func alertView(in []store.Alert, admin bool) []store.Alert {
	out := []store.Alert{}
	for _, a := range in {
		a.SecretEnc = ""
		a.Events = append([]string{}, a.Events...)
		if admin {
			a.ChatIDs = append([]string{}, a.ChatIDs...)
			a.Channels = append([]string{}, a.Channels...)
			if a.Email != nil {
				e := *a.Email
				e.To = append([]string{}, e.To...)
				a.Email = &e
			}
		} else {
			a.ChatIDs, a.Channels, a.Email, a.Hint = nil, nil, nil, ""
		}
		out = append(out, a)
	}
	return out
}

// ---------------- sending ----------------

type alertMsg struct {
	Title  string
	Lines  []string
	Link   string
	Status string
}

func (m alertMsg) text() string {
	t := m.Title
	if len(m.Lines) > 0 {
		t += "\n" + strings.Join(m.Lines, "\n")
	}
	if m.Link != "" {
		t += "\n" + m.Link
	}
	return t
}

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

func (h *Hub) buildMsg(p store.Project, b store.Build, ev map[string]bool) alertMsg {
	m := alertMsg{Status: b.Status}
	switch {
	case ev["health"]:
		m.Title = fmt.Sprintf("🩺 %s #%d failed its health check", p.Name, b.Number)
	case ev["failed"]:
		m.Title = fmt.Sprintf("❌ %s #%d failed", p.Name, b.Number)
	case ev["recovered"]:
		m.Title = fmt.Sprintf("✅ %s #%d is back to green", p.Name, b.Number)
	case ev["success"]:
		m.Title = fmt.Sprintf("✅ %s #%d succeeded", p.Name, b.Number)
	default:
		m.Title = fmt.Sprintf("⏹ %s #%d was cancelled", p.Name, b.Number)
	}
	line := b.Action
	if b.Trigger != "" {
		line += " · " + b.Trigger
	}
	if b.By != "" {
		line += " by " + b.By
	}
	m.Lines = append(m.Lines, "Action: "+line)
	if b.Commit != "" {
		c := b.Commit
		if len(c) > 12 {
			c = c[:12]
		}
		m.Lines = append(m.Lines, "Commit: "+c)
	}
	if !b.Started.IsZero() && !b.Finished.IsZero() {
		m.Lines = append(m.Lines, "Took: "+b.Finished.Sub(b.Started).Round(time.Second).String())
	}
	if b.Reason != "" && b.Status == "failed" {
		r := b.Reason
		if len(r) > 600 {
			r = r[:600] + "…"
		}
		m.Lines = append(m.Lines, "Reason: "+r)
	}
	if h.cfg.PublicURL != "" {
		m.Link = strings.TrimRight(h.cfg.PublicURL, "/") + "/#/builds/" + b.ID
	}
	return m
}

// sendAlerts fires every enabled channel that asked for one of the events.
func (h *Hub) sendAlerts(p store.Project, b store.Build, prev string) {
	if len(p.Alerts) == 0 {
		return
	}
	ev := buildEvents(b, prev)
	msg := h.buildMsg(p, b, ev)
	for _, a := range p.Alerts {
		if !a.Enabled {
			continue
		}
		hit := false
		for _, e := range a.Events {
			hit = hit || ev[e]
		}
		if !hit {
			continue
		}
		go func(a store.Alert) {
			sec, err := h.openAlert(a)
			if err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				err = sendAlert(ctx, a, sec, msg)
				cancel()
			}
			if err != nil {
				log.Printf("alert %s for %s #%d not sent: %v", alertLabel(a), p.Name, b.Number, err)
			}
		}(a)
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
	v := map[string]any{"text": m.text(), "disable_web_page_preview": true}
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
	color := map[string]int{"success": 0x22C55E, "failed": 0xEF4444}[m.Status]
	if color == 0 {
		color = 0x94A3B8
	}
	emb := map[string]any{"title": m.Title, "description": strings.Join(m.Lines, "\n"), "color": color}
	if m.Link != "" {
		emb["url"] = m.Link
	}
	body, code, err := postJSON(ctx, u, "", map[string]any{"username": "Dockup", "embeds": []any{emb}})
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
	body, code, err := postJSON(ctx, u, "", map[string]any{"text": m.text()})
	if err != nil {
		return err
	}
	if code >= 300 {
		return apiErr(code, body, "error")
	}
	return nil
}

func sendSlackBot(ctx context.Context, token, channel string, m alertMsg) error {
	body, code, err := postJSON(ctx, "https://slack.com/api/chat.postMessage", token, map[string]any{"channel": channel, "text": m.text(), "unfurl_links": false})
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
	subject := strings.NewReplacer("\r", " ", "\n", " ").Replace(m.Title)
	body := strings.Join(m.Lines, "\r\n")
	if m.Link != "" {
		body += "\r\n\r\n" + m.Link
	}
	var b strings.Builder
	b.WriteString("From: Dockup <" + e.From + ">\r\n")
	b.WriteString("To: " + strings.Join(e.To, ", ") + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("Message-ID: <" + store.NewSecret(12) + "@dockup>\r\n")
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(strings.ReplaceAll(body, "\r\n.", "\r\n.."), "\n.", "\n.") + "\r\n")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// ---------------- test from the editor ----------------

type alertTestInput struct {
	ProjectID string     `json:"projectId"`
	Name      string     `json:"name"`
	Alert     alertInput `json:"alert"`
}

func (h *Hub) testAlert(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in alertTestInput
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, "bad request")
		return
	}
	keepID := in.Alert.ID
	list := []alertInput{in.Alert}
	list[0].Enabled = false // events are not needed for a test
	if err := shapeAlerts(list); err != nil {
		fail(w, 400, err.Error())
		return
	}
	a := list[0]
	a.ID = keepID
	var sec store.AlertSecret
	if a.Secret != nil {
		sec = *a.Secret
	} else {
		found := false
		h.db.View(func(s *store.State) {
			if p := h.projectByID(s, in.ProjectID); p != nil {
				for _, x := range p.Alerts {
					if x.ID == keepID && x.Kind == a.Kind {
						a.SecretEnc, found = x.SecretEnc, true
					}
				}
			}
		})
		if !found && a.Kind != "email" {
			fail(w, 400, alertLabel(a.Alert)+": enter the keys")
			return
		}
		s, err := h.openAlert(a.Alert)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		sec = s
	}
	if err := checkSecret(a.Alert, &sec); err != nil {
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
	m := alertMsg{Title: "🔔 Test alert from Dockup for " + name, Status: "success",
		Lines: []string{"If you can read this, " + alertLabel(a.Alert) + " is set up. Real alerts tell you about the builds you chose."}}
	if h.cfg.PublicURL != "" {
		m.Link = strings.TrimRight(h.cfg.PublicURL, "/") + "/"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	err := sendAlert(ctx, a.Alert, sec, m)
	h.audit(r, u.Login, "project.alert.test", name+" "+a.Kind)
	if err != nil {
		fail(w, 400, "Not sent. "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
