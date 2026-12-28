package hub

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Deploy chains: a project can deploy by itself after other projects
// deploy successfully (Project.After). Only a successful deploy of a
// project's saved branch starts the projects after it: rollbacks (automatic
// ones too), timed-out deploys, previews,
// one-off branch deploys, restarts and failed deploys do not. A chained
// deploy is an ordinary queued deploy with trigger "chain", so it follows
// the next project's own approvals, build slots and stack queue.

const (
	maxChainDepth = 10 // deploys in a row one chain can start
	maxAfter      = 20 // projects one project can follow
)

// cleanAfter checks the projects that p is to deploy after. old is what p
// follows now: those links are kept even if u cannot see the project, so an
// editor never drops a link it was not shown. A new link needs at least the
// viewer role on the project it follows. A link that would make a loop is
// refused.
func cleanAfter(s *store.State, u *store.User, p *store.Project, old, next []string) ([]string, error) {
	had := map[string]bool{}
	for _, id := range old {
		had[id] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, id := range next {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		up := projectByIDIn(s, id)
		switch {
		case up == nil:
			if had[id] {
				continue // removed meanwhile: drop it quietly
			}
			return nil, errors.New("deploy after: a chosen project no longer exists")
		case id == p.ID:
			return nil, errors.New("deploy after: a project cannot deploy after itself")
		case !had[id]:
			if code, _ := projectGate(u, id, "viewer"); code != 0 {
				return nil, errors.New("deploy after: you can only pick projects you can see")
			}
		}
		out = append(out, id)
	}
	// links to projects u cannot see were not shown to it: keep them
	for _, id := range old {
		if !seen[id] && projectByIDIn(s, id) != nil {
			if code, _ := projectGate(u, id, "viewer"); code != 0 {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	if len(out) > maxAfter {
		return nil, fmt.Errorf("deploy after: at most %d projects", maxAfter)
	}
	if loop := chainLoop(s, p.ID, out); loop != "" {
		return nil, fmt.Errorf("deploy after: that would make a loop, because %s already deploys after this project", loop)
	}
	return out, nil
}

func projectByIDIn(s *store.State, id string) *store.Project {
	for _, x := range s.Projects {
		if x.ID == id {
			return x
		}
	}
	return nil
}

// chainLoop follows the After links up from after and returns the name of
// a project that leads back to pid, or "" when there is no loop.
func chainLoop(s *store.State, pid string, after []string) string {
	byID := map[string]*store.Project{}
	for _, x := range s.Projects {
		byID[x.ID] = x
	}
	visited := map[string]bool{}
	var walk func(id string) bool
	walk = func(id string) bool {
		if id == pid {
			return true
		}
		if visited[id] {
			return false
		}
		visited[id] = true
		if x := byID[id]; x != nil {
			for _, up := range x.After {
				if walk(up) {
					return true
				}
			}
		}
		return false
	}
	for _, id := range after {
		if walk(id) {
			if x := byID[id]; x != nil {
				return x.Name
			}
			return "a project"
		}
	}
	return ""
}

// dropChainLinks removes a deleted project from every project's After.
func dropChainLinks(s *store.State, id string) {
	for _, p := range s.Projects {
		if len(p.After) == 0 {
			continue
		}
		out := p.After[:0]
		for _, x := range p.After {
			if x != id {
				out = append(out, x)
			}
		}
		if len(out) == 0 {
			out = nil
		}
		p.After = out
	}
}

// chainNext lists the projects that deploy after pid, by name.
func chainNext(s *store.State, pid string) []store.Project {
	var out []store.Project
	for _, q := range s.Projects {
		for _, up := range q.After {
			if up == pid {
				out = append(out, *q)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// runChains queues the deploys of the projects that follow p, after its
// deploy b succeeded. It writes what it did into b's log, which is still
// open.
func (h *Hub) runChains(b store.Build, p store.Project) {
	// an automatic rollback (action rollback) and a timed-out deploy
	// (status failed) never get here; the trigger check is belt and braces
	if b.Status != "success" || b.TimedOut || b.Action != "deploy" || b.Trigger == triggerRollback || b.Preview != 0 || b.Branch != "" {
		return
	}
	var next []store.Project
	h.db.View(func(s *store.State) { next = chainNext(s, p.ID) })
	if len(next) == 0 {
		return
	}
	depth := 1
	if b.Chain != nil {
		depth = b.Chain.Depth + 1
	}
	if on, why := h.paused(); on {
		h.logs.Append(b.ID, "==> deploy chain: nothing started, "+pausedMsg(why))
		return
	}
	if depth > maxChainDepth {
		h.logs.Append(b.ID, fmt.Sprintf("==> deploy chain stopped: %d deploys in a row is the most one chain can start", maxChainDepth))
		return
	}
	ref := &store.ChainRef{Project: p.ID, Name: p.Name, Build: b.Number, Depth: depth}
	for _, q := range next {
		if q.Disabled {
			h.logs.Append(b.ID, "==> deploy chain: "+q.Name+" is disabled, so it was not deployed")
			continue
		}
		nb, err := h.enqueueChain(q.ID, 0, "deploy", "chain", "", nil, "", "", "", ref)
		switch {
		case err != nil:
			h.logs.Append(b.ID, "==> deploy chain: could not queue "+q.Name+": "+err.Error())
		case nb.Status == "awaiting":
			h.logs.Append(b.ID, fmt.Sprintf("==> deploy chain: %s #%d is waiting for approval", q.Name, nb.Number))
		default:
			h.logs.Append(b.ID, fmt.Sprintf("==> deploy chain: queued %s #%d", q.Name, nb.Number))
		}
	}
}
