package hub

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Sync alerts: a sync sends an alert through saved notification credentials
// when a run starts, works, fails, works again after a failure, or is
// cancelled. Each sync picks its own events and credentials.

var syncAlertEvents = map[string]bool{"started": true, "success": true, "failed": true, "recovered": true, "cancelled": true}

// cleanSyncAlerts checks a sync's alert settings. No events and no
// credentials means no alerts at all.
func cleanSyncAlerts(s *store.State, in *store.SyncAlerts) (*store.SyncAlerts, error) {
	if in == nil {
		return nil, nil
	}
	a := &store.SyncAlerts{Off: in.Off, Events: cleanList(in.Events), CredIDs: cleanList(in.CredIDs)}
	for _, e := range a.Events {
		if !syncAlertEvents[e] {
			return nil, fmt.Errorf("alerts: unknown event %q", e)
		}
	}
	if len(a.CredIDs) > 10 {
		return nil, errors.New("alerts: pick at most 10 credentials")
	}
	for _, id := range a.CredIDs {
		c := credByID(s, id)
		if c == nil || !store.NotifyKinds[c.Kind] {
			return nil, errors.New("alerts: a picked credential no longer exists or is not a Telegram, Discord, Slack or email credential")
		}
	}
	if len(a.Events) == 0 && len(a.CredIDs) == 0 {
		return nil, nil
	}
	if !a.Off && len(a.Events) == 0 {
		return nil, errors.New("alerts: choose at least one event, or turn alerts off")
	}
	return a, nil
}

// syncAlertsOn says whether a sync's alerts can send anything.
func syncAlertsOn(a *store.SyncAlerts) bool {
	return a != nil && !a.Off && len(a.Events) > 0 && len(a.CredIDs) > 0
}

// syncRunEvents lists the events a finished run counts as. prev is the
// status of the run before it that worked or failed.
func syncRunEvents(r store.SyncRun, prev string) map[string]bool {
	ev := map[string]bool{}
	switch r.Status {
	case "success":
		ev["success"] = true
		if prev == "failed" {
			ev["recovered"] = true
		}
	case "failed":
		ev["failed"] = true
	case "cancelled":
		ev["cancelled"] = true
	}
	return ev
}

// syncAlert sends the alerts of a run: started when it begins, or its
// result when it ended. It returns at once; sending happens in the
// background.
func (h *Hub) syncAlert(id, runID string, start bool) {
	var x store.Sync
	var run store.SyncRun
	var ev map[string]bool
	var ts []store.Alert
	h.db.View(func(s *store.State) {
		p := syncByID(s, id)
		if p == nil || !syncAlertsOn(p.Alerts) {
			return
		}
		for i, r := range p.Runs {
			if r.ID != runID {
				continue
			}
			run = *r
			if start {
				ev = map[string]bool{"started": true}
				break
			}
			prev := ""
			for _, o := range p.Runs[i+1:] {
				if o.Src == r.Src && (o.Status == "success" || o.Status == "failed") {
					prev = o.Status
					break
				}
			}
			ev = syncRunEvents(*r, prev)
			break
		}
		hit := false
		for _, e := range p.Alerts.Events {
			hit = hit || ev[e]
		}
		if !hit {
			return
		}
		// the sync as the run's source sees it, so From, To and the branch
		// are that source's
		x, _ = p.Part(run.Src)
		x.Alerts = &store.SyncAlerts{Events: append([]string{}, p.Alerts.Events...)}
		seen := map[string]bool{}
		for _, cid := range p.Alerts.CredIDs {
			if c := credByID(s, cid); c != nil && store.NotifyKinds[c.Kind] && !seen[c.ID] {
				seen[c.ID] = true
				ts = append(ts, credTarget(c))
			}
		}
	})
	if len(ts) == 0 {
		return
	}
	// "recovered" is the better news when both are picked
	pick := map[string]bool{}
	for _, e := range x.Alerts.Events {
		pick[e] = ev[e]
	}
	m := h.syncMsg(x, run, pick)
	queueSyncAlert(x.ID, func() { h.sendSyncMsg(x.ID, run.Number, m, ts) })
}

// syncOut keeps each sync's alerts in order: one worker per sync sends them
// one after another, so a quick run's result never arrives before its start.
var syncOut = struct {
	mu sync.Mutex
	q  map[string]chan func()
}{q: map[string]chan func(){}}

func queueSyncAlert(id string, fn func()) {
	syncOut.mu.Lock()
	defer syncOut.mu.Unlock()
	c := syncOut.q[id]
	if c == nil {
		c = make(chan func(), 32)
		syncOut.q[id] = c
		go func() {
			for {
				select {
				case f := <-c:
					f()
				case <-time.After(time.Minute):
					syncOut.mu.Lock()
					if len(c) == 0 {
						delete(syncOut.q, id)
						syncOut.mu.Unlock()
						return
					}
					syncOut.mu.Unlock()
				}
			}
		}()
	}
	select {
	case c <- fn:
	default:
		log.Printf("sync alert dropped: too many waiting to be sent")
	}
}

func (h *Hub) sendSyncMsg(id string, number int, m alertMsg, ts []store.Alert) {
	sent := 0
	var errs []string
	for _, t := range ts {
		sec, err := h.openAlert(t)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			err = sendAlert(ctx, t, sec, m)
			cancel()
		}
		if err != nil {
			log.Printf("sync alert %s (%s) not sent: %v", m.Head, t.Name, err)
			errs = append(errs, t.Name+": "+err.Error())
			continue
		}
		sent++
		h.db.Update(func(s *store.State) {
			if c := credByID(s, t.ID); c != nil {
				c.Used, c.UsedBy = time.Now(), m.Head
			}
		})
	}
	h.db.Update(func(s *store.State) {
		if x := syncByID(s, id); x != nil {
			x.LastAlert = &store.SyncAlertNote{Time: time.Now(), Event: m.Event, Run: number, Head: m.Head, Sent: sent, Err: cut(strings.Join(errs, "; "), 400)}
		}
	})
}

var syncTrigLabel = map[string]string{"manual": "By hand", "push": "Git push (GitHub App)", "schedule": "Schedule", "webhook": "The sync's webhook"}

// syncFrom and syncTo name the ends of a sync for alerts.
func syncFrom(x store.Sync) string { return repoName(x.Source.Repo) + " · " + x.Source.Branch }

func syncToText(x store.Sync) string {
	if x.Kind == "git" {
		return repoName(x.Target.Repo) + " · " + x.Target.Branch
	}
	var ds []string
	for _, d := range x.Dests {
		ds = append(ds, destName(d))
	}
	return strings.Join(ds, ", ")
}

// repoName shortens a repository URL to host/owner/name.
func repoName(u string) string {
	u = strings.TrimSpace(u)
	scp := strings.HasPrefix(u, "git@") // git@host:owner/name
	for _, p := range []string{"https://", "http://", "ssh://"} {
		u = strings.TrimPrefix(u, p)
	}
	if i := strings.Index(u, "@"); i >= 0 && i < strings.Index(u+"/", "/") {
		u = u[i+1:] // a user name before the host
	}
	if scp {
		u = strings.Replace(u, ":", "/", 1)
	}
	return strings.TrimSuffix(strings.TrimSuffix(u, "/"), ".git")
}

// syncResult says in words what a run that worked did.
func syncResult(x store.Sync, r store.SyncRun) string {
	sha := shortSHA(r.Commit)
	switch r.Result {
	case "same":
		return "The target was already the same as the source, so nothing was pushed."
	case "created":
		return "Created branch " + x.Target.Branch + " on the target at " + sha + "."
	case "fast-forward":
		if r.Ahead > 0 {
			return "Pushed " + countWord(r.Ahead, "new commit") + " to " + x.Target.Branch + ", now at " + sha + "."
		}
		return "Moved " + x.Target.Branch + " to " + sha + "."
	case "forced":
		s := "Force-pushed " + x.Target.Branch + " to " + sha
		if r.Dropped > 0 {
			s += ", replacing " + countWord(r.Dropped, "commit") + " only the target had"
			if r.Saved != "" {
				s += " (kept on the hub as " + r.Saved + ")"
			}
		}
		return s + "."
	case "committed":
		s := "Committed the files of " + sha + " to " + x.Target.Branch
		if r.Before == "" {
			s = "Created branch " + x.Target.Branch + " with the files of " + sha
		}
		if r.Made != "" {
			s += " as new commit " + shortSHA(r.Made)
		}
		if r.As != "" {
			s += ", by " + r.As
		}
		return s + "."
	case "archived":
		ok := 0
		for _, d := range r.Sent {
			if d.OK {
				ok++
			}
		}
		return "Uploaded " + r.File + " (" + byteSize(r.Size) + ") to " + strconv.Itoa(ok) + " of " + countWord(len(r.Sent), "destination") + "."
	}
	return "The run finished."
}

func byteSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return strconv.FormatInt(n/1024, 10) + " KB"
	}
	return strconv.FormatInt(n, 10) + " B"
}

// syncMsg shapes the alert of one run. ev holds the events the sync picked
// that the run counts as.
func (h *Hub) syncMsg(x store.Sync, r store.SyncRun, ev map[string]bool) alertMsg {
	m := alertMsg{When: time.Now(), Link: h.link("#/sync/" + x.ID)}
	n := x.Name + " #" + strconv.Itoa(r.Number)
	took := ""
	if !r.Started.IsZero() && !r.Finished.IsZero() {
		took = fmtDur(r.Finished.Sub(r.Started))
	}
	what := "sync"
	if x.Kind == "archive" {
		what = "archive"
	}
	by := syncTrigLabel[r.Trigger]
	if by == "" {
		by = r.Trigger
	}
	if r.By != "" && r.Trigger != "push" {
		by += " by " + r.By
	}
	switch {
	case ev["started"]:
		m.Event, m.Emoji, m.Head = "started", "🔄", n+" started"
		switch r.Trigger {
		case "push":
			m.Summary = "A push to " + x.Source.Branch + " started the " + what + "."
		case "webhook":
			m.Summary = "The sync's webhook started the " + what + ", after a push to " + x.Source.Branch + "."
		case "schedule":
			m.Summary = "The schedule started the " + what + ", because " + x.Source.Branch + " has new commits."
		default:
			who := r.By
			if who == "" {
				who = "Someone"
			}
			m.Summary = who + " started the " + what + " by hand."
		}
	case ev["recovered"]:
		m.Event, m.Emoji, m.Head = "recovered", "💚", n+" works again"
		m.Summary = "The last run failed; this one worked. " + syncResult(x, r)
	case ev["success"]:
		m.Event, m.Emoji, m.Head = "success", "✅", n+" worked"
		m.Summary = syncResult(x, r)
	case ev["failed"]:
		m.Event, m.Emoji, m.Head = "failed", "❌", n+" failed"
		m.Summary = "The " + what + " stopped"
		if took != "" {
			m.Summary += " after " + took
		}
		m.Summary += ". The reason is below; the run log has the rest."
		if x.Kind == "archive" && len(r.Sent) > 0 {
			m.Summary = "The archive did not reach every destination. The reason is below; the run log has the rest."
		}
		reason := r.Reason
		for _, d := range r.Sent {
			if !d.OK && d.Err != "" {
				name := d.Dest
				for _, dd := range x.Dests {
					if dd.ID == d.Dest {
						name = destName(dd)
					}
				}
				reason += "\n" + name + ": " + d.Err
			}
		}
		m.Reason = cut(strings.TrimSpace(reason), 1200)
	default:
		m.Event, m.Emoji, m.Head = "cancelled", "⏹️", n+" was cancelled"
		m.Summary = "The run was stopped before it finished."
	}
	add := func(label, value string, code bool, url string) {
		if value != "" {
			m.Fields = append(m.Fields, alertField{Label: label, Value: value, Code: code, URL: url})
		}
	}
	add("Sync", x.Name, false, "")
	add("From", syncFrom(x), false, "")
	to := "To"
	if x.Kind == "archive" {
		to = "Uploads to"
	}
	add(to, syncToText(x), false, "")
	add("Triggered", by, false, "")
	if r.Commit != "" {
		v := shortSHA(r.Commit)
		if r.Subject != "" {
			v += " · " + cut(r.Subject, 80)
		}
		add("Commit", v, false, commitURL(x.Source.Repo, r.Commit))
	}
	if r.Made != "" {
		add("New commit", shortSHA(r.Made)+" on "+x.Target.Branch, false, commitURL(x.Target.Repo, r.Made))
	}
	if x.Kind == "git" && !ev["started"] {
		mode := "Fast-forward only"
		if x.Force {
			mode = "Mirror (force push)"
		}
		if r.As != "" {
			mode = "Commit as"
			if x.Force {
				mode += ", overwrite outside changes"
			}
		}
		add("Mode", mode, false, "")
	}
	if r.As != "" {
		add("Commit as", r.As, false, "")
	}
	add("Duration", took, false, "")
	return m
}

// ---------------- test ----------------

type syncAlertTest struct {
	Name    string   `json:"name"`
	CredIDs []string `json:"credIds"`
}

// POST /api/syncs/alerts/test sends a test through the credentials a sync's
// alerts picked, saved or not.
func (h *Hub) testSyncAlert(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in syncAlertTest
	if err := readJSON(r, &in); err != nil {
		fail(w, 400, "bad request")
		return
	}
	ids := cleanList(in.CredIDs)
	if len(ids) == 0 {
		fail(w, 400, "pick a saved credential first")
		return
	}
	if len(ids) > 10 {
		fail(w, 400, "pick at most 10 credentials")
		return
	}
	var ts []store.Alert
	var err error
	h.db.View(func(s *store.State) {
		for _, id := range ids {
			c := credByID(s, id)
			if c == nil || !store.NotifyKinds[c.Kind] {
				err = errors.New("a picked credential no longer exists")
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
		name = "your sync"
	}
	name = cut(name, 80)
	names := make([]string, len(ts))
	for i, t := range ts {
		names[i] = t.Name
	}
	m := h.testMsg("Test alert for "+name, "If you can read this, the alerts of "+name+" reach you. Real ones name the run, what started it, the commit and the result.",
		alertField{Label: "Sync", Value: name}, alertField{Label: "Sent with", Value: strings.Join(names, ", ")})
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
	h.audit(r, u.Login, "sync.alert.test", name)
	if len(errs) > 0 {
		fail(w, 400, "Not sent. "+strings.Join(errs, "; "))
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
