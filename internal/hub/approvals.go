package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Production approvals. A project can require approval: every deploy and
// rollback of it, whatever started it (push, schedule, the Deploy button,
// a re-run, a redeploy after a move), is stored as "awaiting" and does not
// run until an admin of that project approves it. A rejected request, or one
// nobody answered in time, ends as cancelled. Restart, stop, down and pull
// are not deploys and run as before.

const maxApprovalHours = 720 // 30 days

// approvalWait is how long a request of project p waits before it expires.
func approvalWait(p *store.Project) time.Duration {
	n := p.ApprovalHours
	if n <= 0 {
		n = 24
	}
	if n > maxApprovalHours {
		n = maxApprovalHours
	}
	return time.Duration(n) * time.Hour
}

// approvalRequested writes the wait into the build's log and tells the
// project's channels that someone has to approve it.
func (h *Hub) approvalRequested(p store.Project, b store.Build) {
	who := orDash(b.By)
	h.logs.Append(b.ID, fmt.Sprintf("Requested by %s (%s). This project requires approval: waiting for an admin of %s to approve the %s.", who, b.Trigger, p.Name, b.Action),
		"The request expires "+b.Approval.Expires.UTC().Format("2006-01-02 15:04 MST")+" if nobody answers it.")
	h.logs.Close(b.ID)
	h.audit(nil, b.By, "build.approval.request", fmt.Sprintf("%s #%d", p.Name, b.Number))
	h.notifyApproval(p, b)
}

// decide approves or rejects the awaiting build id for u.
func (h *Hub) decide(id string, u *store.User, approve bool, note string) (store.Build, store.Project, error) {
	var b store.Build
	var p store.Project
	var err error
	note = cut(strings.TrimSpace(note), 300)
	h.db.Update(func(s *store.State) {
		var bp *store.Build
		for _, x := range s.Builds {
			if x.ID == id {
				bp = x
			}
		}
		if bp == nil {
			err = errors.New("build not found")
			return
		}
		if bp.Status != "awaiting" || bp.Approval == nil {
			err = errors.New("this build is not waiting for approval")
			return
		}
		pp := h.projectByID(s, bp.ProjectID)
		if pp == nil {
			err = errors.New("project not found")
			return
		}
		if !u.Can(pp.ID, "admin") {
			err = errors.New("only an admin of this project can approve or reject its deploys")
			return
		}
		if approve && !pp.SelfApprove && bp.By != "" && strings.EqualFold(bp.By, u.Login) {
			err = errors.New("you started this deploy, so another admin of the project has to approve it")
			return
		}
		now := time.Now()
		bp.Approval.By, bp.Approval.At, bp.Approval.Note = u.Login, now, note
		if approve {
			bp.Approval.State = "approved"
			// the wait for approval does not count against the 5 minutes a
			// queued build may wait for an offline server
			bp.Status, bp.Queued = "queued", now
		} else {
			bp.Approval.State = "rejected"
			bp.Status, bp.Finished = "cancelled", now
			bp.Reason = "rejected by " + u.Login
			if note != "" {
				bp.Reason += ": " + note
			}
		}
		b, p = publicBuild(bp), *pp
	})
	if err != nil {
		return b, p, err
	}
	line := "==> approved by " + u.Login
	if !approve {
		line = "==> rejected by " + u.Login
	}
	if note != "" {
		line += ": " + note
	}
	h.logs.Append(id, line)
	h.logs.Close(id)
	if approve {
		h.pump()
	} else {
		h.retain(p)
		h.notify(p, b, "")
	}
	return b, p, nil
}

// expireApprovals ends every request that waited longer than its project
// allows.
func (h *Hub) expireApprovals() {
	type done struct {
		b store.Build
		p store.Project
	}
	var ended []done
	now := time.Now()
	h.db.Mutate(func(s *store.State) bool {
		for _, b := range s.Builds {
			if b.Status != "awaiting" || b.Approval == nil || now.Before(b.Approval.Expires) {
				continue
			}
			p := h.projectByID(s, b.ProjectID)
			if p == nil {
				continue
			}
			hours := int(b.Approval.Expires.Sub(b.Queued).Round(time.Hour).Hours())
			b.Approval.State, b.Approval.At = "expired", now
			b.Status, b.Finished = "cancelled", now
			b.Reason = "nobody approved it within " + countWord(hours, "hour")
			ended = append(ended, done{publicBuild(b), *p})
		}
		return len(ended) > 0
	})
	for _, e := range ended {
		h.logs.Append(e.b.ID, "==> approval expired: "+e.b.Reason)
		h.logs.Close(e.b.ID)
		h.audit(nil, "", "build.approval.expire", fmt.Sprintf("%s #%d", e.p.Name, e.b.Number))
		h.retain(e.p)
		h.notify(e.p, e.b, "")
	}
}

func (h *Hub) approvalLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	h.expireApprovals()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.expireApprovals()
		}
	}
}

// ---------------- API ----------------

type approvalView struct {
	buildView
	CanApprove bool   `json:"canApprove"`
	Why        string `json:"why,omitempty"` // why canApprove is false
}

// approvalViews lists the awaiting builds u can see, oldest first.
func (h *Hub) approvalViews(s *store.State, u *store.User) []approvalView {
	vis := visible(u)
	self := map[string]bool{}
	var bs []*store.Build
	for _, b := range s.Builds {
		if b.Status == "awaiting" && sees(vis, b.ProjectID) {
			bs = append(bs, b)
		}
	}
	for _, p := range s.Projects {
		self[p.ID] = p.SelfApprove
	}
	sort.Slice(bs, func(i, j int) bool { return bs[i].Queued.Before(bs[j].Queued) })
	out := []approvalView{}
	for _, v := range h.buildViews(s, bs) {
		a := approvalView{buildView: v}
		switch {
		case !u.Can(v.ProjectID, "admin"):
			a.Why = "only an admin of this project can approve it"
		case !self[v.ProjectID] && v.By != "" && strings.EqualFold(v.By, u.Login):
			a.Why = "you started it, so another admin has to approve it"
		default:
			a.CanApprove = true
		}
		out = append(out, a)
	}
	return out
}

// GET /api/approvals: deploys waiting for approval that the caller can see.
func (h *Hub) listApprovals(w http.ResponseWriter, r *http.Request, u *store.User) {
	var out []approvalView
	h.db.View(func(s *store.State) { out = h.approvalViews(s, u) })
	writeJSON(w, 200, out)
}

// POST /api/builds/{id}/approve and /reject, with an optional {"note": ""}.
func (h *Hub) approveBuild(w http.ResponseWriter, r *http.Request, u *store.User) {
	h.decideHTTP(w, r, u, true)
}

func (h *Hub) rejectBuild(w http.ResponseWriter, r *http.Request, u *store.User) {
	h.decideHTTP(w, r, u, false)
}

func (h *Hub) decideHTTP(w http.ResponseWriter, r *http.Request, u *store.User, approve bool) {
	var in struct {
		Note string `json:"note"`
	}
	if err := readJSON(r, &in); err != nil && !errors.Is(err, io.EOF) { // the body is optional
		fail(w, 400, "bad request")
		return
	}
	b, p, err := h.decide(r.PathValue("id"), u, approve, in.Note)
	if err != nil {
		code := 400
		if err.Error() == "build not found" {
			code = 404
		} else if strings.HasPrefix(err.Error(), "only an admin") || strings.HasPrefix(err.Error(), "you started") {
			code = 403
		}
		fail(w, code, err.Error())
		return
	}
	act, target := "build.approve", fmt.Sprintf("%s #%d", p.Name, b.Number)
	if !approve {
		act = "build.reject"
	}
	if b.Approval.Note != "" {
		target += ": " + b.Approval.Note
	}
	h.audit(r, u.Login, act, target)
	c := publicBuild(&b)
	c.Params = maskParams(p.ID, c.Params, secretParams(&p))
	writeJSON(w, 200, c)
}

// ---------------- notification ----------------

// approvalMsg is the "needs approval" alert for build b.
func (h *Hub) approvalMsg(p store.Project, b store.Build) alertMsg {
	m := h.buildMsg(p, b, map[string]bool{})
	n := p.Name + " #" + strconv.Itoa(b.Number)
	what := "deploy"
	if b.Action == "rollback" {
		what = "rollback to " + shortSHA(b.Commit)
	}
	if b.Branch != "" && b.Action == "deploy" {
		what = "one-off deploy of branch " + b.Branch
	}
	m.Event, m.Emoji, m.Head = "approval", "✋", n+" needs approval"
	m.Summary = "A " + what + " of " + p.Name + " is waiting for an admin of the project to approve it in Dockup."
	m.Reason, m.When = "", time.Now()
	fs := m.Fields[:0]
	for _, f := range m.Fields {
		if f.Label != "Duration" {
			fs = append(fs, f)
		}
	}
	m.Fields = append(fs, alertField{Label: "Expires", Value: b.Approval.Expires.UTC().Format("2006-01-02 15:04 MST")})
	if !p.SelfApprove && b.By != "" {
		m.Fields = append(m.Fields, alertField{Label: "Approver", Value: "any admin of the project except " + b.By})
	}
	return m
}

// notifyApproval sends the request to every enabled alert channel of the
// project and to its JSON webhooks, whatever events they picked: a deploy
// that waits for approval goes nowhere until someone acts on it.
func (h *Hub) notifyApproval(p store.Project, b store.Build) {
	m := h.approvalMsg(p, b)
	type target struct {
		label string
		a     store.Alert
	}
	var ts []target
	sent := map[string]bool{}
	h.db.View(func(s *store.State) {
		for _, a := range p.Alerts {
			if !a.Enabled {
				continue
			}
			for _, id := range a.CredIDs {
				if c := credByID(s, id); c != nil && c.Kind == a.Kind && !sent[id] {
					sent[id] = true
					ts = append(ts, target{alertLabel(a) + " (" + c.Name + ")", credTarget(c)})
				}
			}
		}
	})
	for _, t := range ts {
		go func(t target) {
			sec, err := h.openAlert(t.a)
			if err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				err = sendAlert(ctx, t.a, sec, m)
				cancel()
			}
			if err != nil {
				log.Printf("approval alert %s for %s #%d not sent: %v", t.label, p.Name, b.Number, err)
			}
		}(t)
	}
	if len(p.NotifyURLs) == 0 {
		return
	}
	msg := m.text()
	payload := map[string]any{"text": msg, "content": cut(msg, 1990), "project": p.Name, "build": b.Number,
		"status": b.Status, "action": b.Action, "commit": b.Commit, "url": m.Link, "event": "approval",
		"title": m.title(), "summary": m.Summary, "trigger": b.Trigger, "by": b.By, "expires": b.Approval.Expires}
	body, _ := json.Marshal(payload)
	for _, u := range p.NotifyURLs {
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			continue
		}
		go func(u string) {
			resp, err := alertHTTP.Post(u, "application/json", bytes.NewReader(body))
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
		}(u)
	}
}
