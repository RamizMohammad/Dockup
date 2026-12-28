package hub

import (
	"fmt"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Automatic rollback and deploy timeouts.
//
// When a deploy of a project's own stack fails its health check, the new
// containers are already running. Unless the project turned it off, Dockup
// then queues a rollback to the last good deploy (the commit the project
// last ran successfully). The rollback skips the approval step, because it
// only brings back code that already ran, and it never rolls back again if
// it fails too. Pull request previews are left alone.
//
// Every build has a time limit, the project's deploy timeout (30 minutes
// unless set). A build that runs longer is cancelled; if its runner does not
// stop within a minute, the hub marks it failed anyway so the stack's queue
// moves on.

const (
	defaultTimeoutMins = 30
	maxTimeoutMins     = 1440 // 24 hours
	timeoutGrace       = time.Minute
	triggerRollback    = "auto-rollback"
)

// deployTimeout is how long a build of p may run.
func deployTimeout(p *store.Project) time.Duration {
	n := p.TimeoutMins
	if rf := fileRepo(p); rf != nil && rf.Timeout != nil {
		n = *rf.Timeout // dockup.yml
	}
	if n <= 0 {
		n = defaultTimeoutMins
	}
	if n > maxTimeoutMins {
		n = maxTimeoutMins
	}
	return time.Duration(n) * time.Minute
}

// timeoutMark records a build the watchdog stopped.
type timeoutMark struct {
	limit  time.Duration
	at     time.Time // when it was told to stop
	forced bool      // the runner never stopped: the hub failed the build itself
}

func minutesText(d time.Duration) string {
	n := int(d.Round(time.Minute) / time.Minute)
	if n == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", n)
}

func timeoutReason(limit time.Duration) string {
	return "timed out after " + minutesText(limit) + " (the project's deploy timeout)"
}

// checkTimeouts stops running builds that passed their project's deploy
// timeout, and fails those whose runner did not stop in time.
func (h *Hub) checkTimeouts() {
	type due struct {
		id, server string
		limit      time.Duration
	}
	now := time.Now()
	var list []due
	h.db.View(func(s *store.State) {
		for _, b := range s.Builds {
			if b.Status != "running" || b.Started.IsZero() {
				continue
			}
			p := h.projectByID(s, b.ProjectID)
			if p == nil {
				continue
			}
			if lim := deployTimeout(p); now.Sub(b.Started) > lim {
				list = append(list, due{b.ID, b.ServerID, lim})
			}
		}
	})
	for _, d := range list {
		h.mu.Lock()
		mark, seen := h.timedOut[d.id]
		if !seen {
			h.timedOut[d.id] = timeoutMark{limit: d.limit, at: now}
		}
		stop, ag := h.running[d.id], h.agents[d.server]
		h.mu.Unlock()
		if !seen {
			h.logs.Append(d.id, "==> timed out: this build ran longer than the deploy timeout of "+minutesText(d.limit)+", stopping it")
			if stop != nil {
				stop()
			} else if ag != nil {
				ag.send("cancel", d.id)
			}
			continue
		}
		if now.Sub(mark.at) > timeoutGrace {
			h.logs.Append(d.id, "==> the build did not stop within a minute of its timeout: marking it failed so the next build can start")
			h.mu.Lock()
			if m, ok := h.timedOut[d.id]; ok {
				m.forced = true
				h.timedOut[d.id] = m
			}
			h.mu.Unlock()
			h.finish(d.id, "", timeoutReason(mark.limit), nil)
		}
	}
}

// rollbackWanted reports whether failed build b left new containers running
// that a rollback should replace: its health check failed, or it timed out
// once the stack was being started or checked.
func rollbackWanted(b store.Build) bool {
	if b.Status != "failed" || b.Preview != 0 || b.Trigger == triggerRollback || (b.Action != "deploy" && b.Action != "rollback") {
		return false
	}
	for _, s := range b.Stages {
		if s.Name == "health" && s.Status == "failed" {
			return true
		}
		if b.TimedOut && (s.Name == "up" || s.Name == "health") {
			return true
		}
	}
	return false
}

// autoRollback queues a rollback to p's last good deploy after b failed, and
// records on b what it did. p is the project as it is after b finished;
// forced says b's runner never stopped after its timeout.
func (h *Hub) autoRollback(b *store.Build, p store.Project, forced bool) {
	off := p.NoAutoRollback
	if rf := fileRepo(&p); rf != nil && rf.Rollback != nil {
		off = !*rf.Rollback // dockup.yml
	}
	if off || !rollbackWanted(*b) {
		return
	}
	commit := p.LastCommit
	ar := &store.AutoRollback{}
	newer := false
	h.db.View(func(s *store.State) {
		for _, x := range s.Builds {
			if x.ProjectID == p.ID && x.Preview == 0 && x.Status == "queued" && x.Number > b.Number && (x.Action == "deploy" || x.Action == "rollback") {
				newer = true
			}
		}
	})
	switch {
	case forced:
		ar.Note = "The build's runner did not stop after the timeout, so Dockup did not deploy on top of it."
	case p.Source.Kind != "git":
		ar.Note = "Automatic rollback needs a git project: there is no earlier commit to go back to."
	case commit == "":
		ar.Note = "No earlier good deploy to roll back to."
	case strings.EqualFold(commit, b.Commit):
		ar.Note = "The last good deploy ran this same commit, so a rollback would change nothing."
	case newer:
		ar.Note = "A newer deploy is already queued, so it replaces this one instead of a rollback."
	case !h.deployedBefore(p.ID, commit):
		ar.Note = "The last good commit is no longer in the build history, so Dockup did not roll back."
	}
	if ar.Note == "" {
		branch := h.db.DeployedBranch(p.ID, commit)
		nb, err := h.enqueueBranch(p.ID, 0, "rollback", triggerRollback, "", nil, commit, "", branch)
		if err != nil {
			ar.Note = "Could not start the automatic rollback: " + err.Error()
		} else {
			ar.Build, ar.ID, ar.Commit = nb.Number, nb.ID, commit
			h.db.Update(func(s *store.State) {
				for _, x := range s.Builds {
					if x.ID == nb.ID {
						x.RollbackOf, x.RollbackOfID = b.Number, b.ID
					}
				}
			})
			why := "failed its health check"
			if b.TimedOut {
				why = "timed out"
			}
			h.logs.Append(nb.ID, fmt.Sprintf("==> automatic rollback: build #%d %s, going back to the last good deploy (%s)", b.Number, why, shortSHA(commit)))
			h.audit(nil, "", "build.auto-rollback", fmt.Sprintf("%s #%d -> #%d", p.Name, b.Number, nb.Number))
		}
	}
	if ar.Build > 0 {
		h.logs.Append(b.ID, fmt.Sprintf("==> rolling back automatically to %s, the last good deploy (build #%d)", shortSHA(commit), ar.Build))
	} else {
		h.logs.Append(b.ID, "==> no automatic rollback: "+ar.Note)
	}
	h.logs.Close(b.ID)
	b.AutoRollback = ar
	h.db.Update(func(s *store.State) {
		for _, x := range s.Builds {
			if x.ID == b.ID {
				x.AutoRollback = ar
			}
		}
	})
}
