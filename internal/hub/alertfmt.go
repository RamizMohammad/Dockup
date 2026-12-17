package hub

import (
	"bytes"
	"fmt"
	"html"
	"mime/quotedprintable"
	"strconv"
	"strings"
)

// Channel renderers for alertMsg. Every value from a build (commit subjects,
// names, reasons) is escaped for the channel it goes to.

// ---------------- Telegram (HTML parse mode) ----------------

func (m alertMsg) telegramHTML() string {
	e := html.EscapeString
	var b strings.Builder
	b.WriteString("<b>" + e(m.title()) + "</b>")
	if m.Summary != "" {
		b.WriteString("\n<i>" + e(m.Summary) + "</i>")
	}
	if len(m.Fields) > 0 {
		b.WriteString("\n")
		for _, f := range m.Fields {
			v := e(f.Value)
			if f.Code {
				v = "<code>" + v + "</code>"
			}
			if f.URL != "" {
				v = `<a href="` + e(f.URL) + `">` + v + "</a>"
			}
			b.WriteString("\n<b>" + e(f.Label) + ":</b> " + v)
		}
	}
	if len(m.Commits) > 0 {
		b.WriteString("\n\n<b>" + e(m.ListHead) + "</b>")
		for _, c := range m.Commits {
			sha := "<code>" + e(c.SHA) + "</code>"
			if c.URL != "" {
				sha = `<a href="` + e(c.URL) + `">` + sha + "</a>"
			}
			b.WriteString("\n• " + sha + " " + e(c.Subject))
			if c.Author != "" {
				b.WriteString(" · <i>" + e(c.Author) + "</i>")
			}
		}
		if m.More > 0 {
			b.WriteString("\n<i>… and " + strconv.Itoa(m.More) + " more</i>")
		}
	}
	if m.Reason != "" {
		b.WriteString("\n\n<b>Reason</b>\n<pre>" + e(m.Reason) + "</pre>")
	}
	if m.Link != "" {
		b.WriteString("\n\n" + `<a href="` + e(m.Link) + `">Open in Dockup →</a>`)
	}
	return b.String()
}

// ---------------- Discord (embed) ----------------

var discordMD = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "`", "'", "|", `\|`, ">", `\>`, "[", `\[`, "]", `\]`, "#", `\#`)

func (m alertMsg) discordEmbed() map[string]any {
	esc := discordMD.Replace
	desc := esc(m.Summary)
	if m.Reason != "" {
		desc += "\n```\n" + strings.ReplaceAll(m.Reason, "```", "'''") + "\n```"
	}
	emb := map[string]any{"title": cut(m.title(), 250), "description": cut(desc, 4000), "color": m.color(),
		"footer": map[string]any{"text": "Dockup"}, "timestamp": m.When.UTC().Format("2006-01-02T15:04:05Z")}
	if m.Link != "" {
		emb["url"] = m.Link
	}
	var fields []any
	for _, f := range m.Fields {
		v := esc(f.Value)
		if f.Code {
			v = "`" + strings.ReplaceAll(f.Value, "`", "'") + "`"
		}
		if f.URL != "" {
			v = "[" + v + "](" + f.URL + ")"
		}
		// long values (commit subject, changes) get a full row
		fields = append(fields, map[string]any{"name": f.Label, "value": cut(v, 1000), "inline": len([]rune(f.Value)) <= 28})
	}
	if len(m.Commits) > 0 {
		var l []string
		for _, c := range m.Commits {
			sha := "`" + c.SHA + "`"
			if c.URL != "" {
				sha = "[" + sha + "](" + c.URL + ")"
			}
			line := sha + " " + esc(c.Subject)
			if c.Author != "" {
				line += " · *" + esc(c.Author) + "*"
			}
			l = append(l, line)
		}
		if m.More > 0 {
			l = append(l, "*… and "+strconv.Itoa(m.More)+" more*")
		}
		fields = append(fields, map[string]any{"name": m.ListHead, "value": cut(strings.Join(l, "\n"), 1020), "inline": false})
	}
	if len(fields) > 0 {
		emb["fields"] = fields
	}
	return emb
}

// ---------------- Slack (blocks in a coloured attachment) ----------------

var slackEsc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func (m alertMsg) slackPayload() map[string]any {
	esc := slackEsc.Replace
	blocks := []any{
		map[string]any{"type": "header", "text": map[string]any{"type": "plain_text", "text": cut(m.title(), 150), "emoji": true}},
	}
	if m.Summary != "" {
		blocks = append(blocks, map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": esc(m.Summary)}})
	}
	var fields []any
	for i, f := range m.Fields {
		if i == 10 { // Slack's limit per section
			break
		}
		v := esc(f.Value)
		if f.Code {
			v = "`" + strings.ReplaceAll(v, "`", "'") + "`"
		}
		if f.URL != "" {
			v = "<" + f.URL + "|" + v + ">"
		}
		fields = append(fields, map[string]any{"type": "mrkdwn", "text": cut("*"+esc(f.Label)+"*\n"+v, 1990)})
	}
	if len(fields) > 0 {
		blocks = append(blocks, map[string]any{"type": "section", "fields": fields})
	}
	if len(m.Commits) > 0 {
		l := []string{"*" + esc(m.ListHead) + "*"}
		for _, c := range m.Commits {
			sha := "`" + c.SHA + "`"
			if c.URL != "" {
				sha = "<" + c.URL + "|" + sha + ">"
			}
			line := "• " + sha + " " + esc(c.Subject)
			if c.Author != "" {
				line += " · _" + esc(c.Author) + "_"
			}
			l = append(l, line)
		}
		if m.More > 0 {
			l = append(l, "_… and "+strconv.Itoa(m.More)+" more_")
		}
		blocks = append(blocks, map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": cut(strings.Join(l, "\n"), 2990)}})
	}
	if m.Reason != "" {
		blocks = append(blocks, map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn",
			"text": "*Reason*\n```" + esc(strings.ReplaceAll(m.Reason, "```", "'''")) + "```"}})
	}
	if m.Link != "" {
		blocks = append(blocks, map[string]any{"type": "actions", "elements": []any{map[string]any{"type": "button",
			"text": map[string]any{"type": "plain_text", "text": "Open in Dockup"}, "url": m.Link}}})
	}
	ts := m.When.Unix()
	blocks = append(blocks, map[string]any{"type": "context", "elements": []any{map[string]any{"type": "mrkdwn",
		"text": fmt.Sprintf("Dockup · <!date^%d^{date_short_pretty} at {time}|%s>", ts, m.When.UTC().Format("Jan 2 15:04 UTC"))}}})
	fallback := m.title()
	if m.Summary != "" {
		fallback += ": " + m.Summary
	}
	return map[string]any{"text": esc(fallback), "attachments": []any{map[string]any{"color": m.hex(), "blocks": blocks}}}
}

// ---------------- email (HTML + plain text) ----------------

func (m alertMsg) emailHTML() string {
	e := html.EscapeString
	col := m.hex()
	font := `font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;`
	mono := `font-family:'SFMono-Regular',Menlo,Consolas,monospace;`
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"></head>`)
	b.WriteString(`<body style="margin:0;padding:24px 12px;background:#f4f5f2;` + font + `">`)
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center">`)
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:560px;background:#ffffff;border:1px solid #e3e5df;border-radius:12px;overflow:hidden">`)
	b.WriteString(`<tr><td style="height:6px;background:` + col + `;font-size:0;line-height:0">&nbsp;</td></tr>`)
	b.WriteString(`<tr><td style="padding:22px 26px 6px">`)
	b.WriteString(`<div style="font-size:12px;letter-spacing:.06em;text-transform:uppercase;color:#6b7068;font-weight:600">Dockup</div>`)
	b.WriteString(`<h1 style="margin:6px 0 0;font-size:20px;line-height:1.3;color:#14170f">` + e(m.title()) + `</h1>`)
	if m.Summary != "" {
		b.WriteString(`<p style="margin:8px 0 0;font-size:14px;line-height:1.5;color:#41463d">` + e(m.Summary) + `</p>`)
	}
	b.WriteString(`</td></tr>`)
	if len(m.Fields) > 0 {
		b.WriteString(`<tr><td style="padding:14px 26px 4px"><table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="font-size:13px">`)
		for _, f := range m.Fields {
			v := e(f.Value)
			if f.Code {
				v = `<span style="` + mono + `background:#f1f2ee;border-radius:4px;padding:1px 6px">` + v + `</span>`
			}
			if f.URL != "" {
				v = `<a href="` + e(f.URL) + `" style="color:#3b6d11;text-decoration:none">` + v + `</a>`
			}
			b.WriteString(`<tr><td style="padding:6px 0;width:110px;color:#6b7068;vertical-align:top">` + e(f.Label) + `</td>`)
			b.WriteString(`<td style="padding:6px 0;color:#14170f;vertical-align:top">` + v + `</td></tr>`)
		}
		b.WriteString(`</table></td></tr>`)
	}
	if len(m.Commits) > 0 {
		b.WriteString(`<tr><td style="padding:12px 26px 4px"><div style="font-size:13px;font-weight:600;color:#14170f;margin-bottom:6px">` + e(m.ListHead) + `</div>`)
		for _, c := range m.Commits {
			sha := e(c.SHA)
			if c.URL != "" {
				sha = `<a href="` + e(c.URL) + `" style="color:#3b6d11;text-decoration:none">` + sha + `</a>`
			}
			b.WriteString(`<div style="font-size:13px;line-height:1.5;padding:3px 0;color:#14170f"><span style="` + mono + `font-size:12px;background:#f1f2ee;border-radius:4px;padding:1px 6px">` + sha + `</span> ` + e(c.Subject))
			if c.Author != "" {
				b.WriteString(` <span style="color:#6b7068">· ` + e(c.Author) + `</span>`)
			}
			b.WriteString(`</div>`)
		}
		if m.More > 0 {
			b.WriteString(`<div style="font-size:12px;color:#6b7068;padding-top:2px">… and ` + strconv.Itoa(m.More) + ` more</div>`)
		}
		b.WriteString(`</td></tr>`)
	}
	if m.Reason != "" {
		b.WriteString(`<tr><td style="padding:12px 26px 4px"><div style="font-size:13px;font-weight:600;color:#14170f;margin-bottom:6px">Reason</div>`)
		b.WriteString(`<pre style="margin:0;white-space:pre-wrap;word-break:break-word;` + mono + `font-size:12px;line-height:1.5;background:#fdf2f2;border:1px solid #f5d0d0;border-radius:8px;padding:10px 12px;color:#7f1d1d">` + e(m.Reason) + `</pre></td></tr>`)
	}
	if m.Link != "" {
		b.WriteString(`<tr><td style="padding:18px 26px 4px"><a href="` + e(m.Link) + `" style="display:inline-block;background:#14170f;color:#ffffff;text-decoration:none;font-size:14px;font-weight:600;padding:10px 18px;border-radius:8px">Open in Dockup</a></td></tr>`)
	}
	b.WriteString(`<tr><td style="padding:18px 26px 22px;font-size:12px;color:#8a8f86">Sent by Dockup · ` + e(m.When.UTC().Format("Mon, 2 Jan 2006 15:04 UTC")) + `</td></tr>`)
	b.WriteString(`</table></td></tr></table></body></html>`)
	return b.String()
}

// emailBody returns the MIME headers and body of a text + HTML message.
func (m alertMsg) emailBody(boundary string) string {
	qp := func(s string) string {
		var buf bytes.Buffer
		w := quotedprintable.NewWriter(&buf)
		w.Write([]byte(strings.ReplaceAll(s, "\n", "\r\n")))
		w.Close()
		return buf.String()
	}
	var b strings.Builder
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
	b.WriteString("--" + boundary + "\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	b.WriteString(qp(m.text()) + "\r\n")
	b.WriteString("--" + boundary + "\r\nContent-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	b.WriteString(qp(m.emailHTML()) + "\r\n")
	b.WriteString("--" + boundary + "--\r\n")
	return b.String()
}
