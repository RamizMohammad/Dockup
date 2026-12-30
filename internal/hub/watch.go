package hub

// Offline alerts: the hub notices when a server's agent stops reporting and
// when a service of a project's stack stops, and tells the alert channels
// once when it goes down and once when it is back.
//
// Only what Dockup already knows is used: the agent's connection, its
// 30 second ping and, in the ping, the state of every container of the
// Compose stacks on its server (agents older than this feature do not send
// it, so their projects get no service alerts until they are updated). This
// is not a monitoring system: no metrics, no URL checks.
//
// Storms are avoided by a grace period (a server or service has to stay
// down that long before it counts), by ignoring a server while its agent
// updates itself, by giving agents the grace period after a hub restart to
// reconnect, by leaving a project alone while Dockup runs a build of it and
// shortly after, and by sending one message per server or per project for
// everything that changed at the same moment.

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

var (
	watchEvery      = 10 * time.Second
	serverGraceDef  = 2 * time.Minute
	serviceGraceDef = time.Minute
	minGrace        = 30 * time.Second
	maxGrace        = 24 * time.Hour
	pingStale       = 2 * time.Minute   // connected, but no ping for this long: stopped reporting
	svcStale        = 150 * time.Second // container states older than this are not judged
	buildSettle     = 45 * time.Second  // after a build ends, its stack gets this long to settle
	flapWindow      = 5 * time.Minute   // restarts counted over this long
	flapRestarts    = 3                 // this many restarts in flapWindow = keeps restarting
	localSvcEvery   = 30 * time.Second  // how often the hub reads its own server's containers
	keepOutages     = 100               // ended outages kept for Activity
)

// svcData is the latest container list of a server.
type svcData struct {
	at   time.Time
	list []runner.ContainerState
	err  string // Docker could not be asked
}

type watchState struct {
	started  time.Time
	lastPing map[string]time.Time       // serverID -> last agent ping
	svc      map[string]*svcData        // serverID -> latest container states
	old      map[string]bool            // serverID -> its agent sends no container states
	srvBad   map[string]time.Time       // serverID -> first seen down
	svcBad   map[string]time.Time       // projectID/service -> first seen down
	seen     map[string]map[string]bool // projectID -> services seen since its last build
	rebuilt  map[string]bool            // projectID -> a build ran since the last look
	restarts map[string][]time.Time     // serverID/container -> recent restarts
	lastRC   map[string]int             // serverID/container -> last restart count
	localRun bool
	localAt  time.Time
}

func newWatchState() *watchState {
	return &watchState{started: time.Now(), lastPing: map[string]time.Time{}, svc: map[string]*svcData{}, old: map[string]bool{},
		srvBad: map[string]time.Time{}, svcBad: map[string]time.Time{}, seen: map[string]map[string]bool{}, rebuilt: map[string]bool{},
		restarts: map[string][]time.Time{}, lastRC: map[string]int{}}
}

// graceOf is a watch's grace period, or def.
func graceOf(w *store.Watch, def time.Duration) time.Duration {
	if w == nil || w.Grace <= 0 {
		return def
	}
	return time.Duration(w.Grace) * time.Second
}

func watchOff(w *store.Watch) bool { return w != nil && w.Off }

// cleanWatch checks a watch setting from the editor. creds says whether
// credentials may be picked (servers) and checks them.
func cleanWatch(s *store.State, w *store.Watch, creds bool) error {
	if w == nil {
		return nil
	}
	if w.Grace != 0 && (time.Duration(w.Grace)*time.Second < minGrace || time.Duration(w.Grace)*time.Second > maxGrace) {
		return fmt.Errorf("the grace period must be %s to %s", fmtDur(minGrace), "24 hours")
	}
	if !creds {
		w.CredIDs = nil
		return nil
	}
	w.CredIDs = cleanList(w.CredIDs)
	if len(w.CredIDs) > 10 {
		return fmt.Errorf("pick at most 10 credentials")
	}
	for _, id := range w.CredIDs {
		c := credByID(s, id)
		if c == nil || !store.NotifyKinds[c.Kind] {
			return fmt.Errorf("pick saved Telegram, Discord, Slack or email credentials")
		}
	}
	return nil
}

// noteAgent records an agent's ping: when, and its container states
// (nil from agents older than service alerts).
func (h *Hub) noteAgent(serverID string, list *[]runner.ContainerState, errStr string) {
	h.watchMu.Lock()
	defer h.watchMu.Unlock()
	w := h.watch
	w.lastPing[serverID] = time.Now()
	if list == nil && errStr == "" {
		w.old[serverID] = true
		delete(w.svc, serverID)
		return
	}
	delete(w.old, serverID)
	d := &svcData{at: time.Now(), err: errStr}
	if list != nil {
		d.list = *list
	}
	w.svc[serverID] = d
}

// readLocal reads the containers of the hub's own server.
func (h *Hub) readLocal(serverID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	list, err := h.local.ServiceStates(ctx)
	cancel()
	d := &svcData{at: time.Now(), list: list}
	if err != nil {
		d.err = err.Error()
	}
	h.watchMu.Lock()
	h.watch.svc[serverID] = d
	h.watch.localRun = false
	h.watchMu.Unlock()
}

func (h *Hub) watchLoop(ctx context.Context) {
	t := time.NewTicker(watchEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.watchTick(time.Now())
		}
	}
}

// what the watcher needs from the state, copied under the read lock
type watchServer struct {
	id, name, host string
	local          bool
	everSeen       bool
	watch          *store.Watch
	projects       []string
}

type watchProject struct {
	id, name, serverID, stack string
	watch                     *store.Watch
	busy                      bool      // a build runs now
	lastEnd                   time.Time // last build that ended
	stopped                   bool      // Dockup stopped or took the stack down last
}

// a change the tick found
type outageEvent struct {
	open    *store.Outage // a new outage (alert "down")
	close   string        // outage ID that ended
	silent  string        // ended without a message: why
	key     string        // server ID, or project ID for services
	service string
}

func (h *Hub) watchTick(now time.Time) {
	if h.movedTo() != "" {
		return // this hub moved: its agents report to the new one now
	}
	var servers []watchServer
	var projects []watchProject
	open := map[string]*store.Outage{} // key -> open outage copy
	h.db.View(func(s *store.State) {
		for _, sv := range s.Servers {
			ws := watchServer{id: sv.ID, name: sv.Name, host: sv.Hostname, local: sv.Local, everSeen: !sv.LastSeen.IsZero(), watch: sv.Watch}
			for _, p := range s.Projects {
				if p.ServerID == sv.ID {
					ws.projects = append(ws.projects, p.Name)
				}
			}
			servers = append(servers, ws)
		}
		for _, p := range s.Projects {
			wp := watchProject{id: p.ID, name: p.Name, serverID: p.ServerID, stack: p.StackName(runner.ComposeName), watch: p.Watch}
			var last *store.Build // the latest build that ran to the end
			for _, b := range s.Builds {
				if b.ProjectID != p.ID || b.Preview != 0 || b.Action == "poll" {
					continue
				}
				if b.Status == "running" {
					wp.busy = true
				}
				if b.Finished.After(wp.lastEnd) {
					wp.lastEnd = b.Finished
				}
				if (b.Status == "success" || b.Status == "failed") && (last == nil || b.Finished.After(last.Finished)) {
					last = b
				}
			}
			wp.stopped = last != nil && last.Status == "success" && (last.Action == "stop" || last.Action == "down")
			projects = append(projects, wp)
		}
		for _, o := range s.Outages {
			if o.Until.IsZero() {
				c := *o
				open[outageKey(&c)] = &c
			}
		}
	})
	connected := map[string]bool{}
	updating := map[string]bool{}
	h.mu.Lock()
	for id := range h.agents {
		connected[id] = true
	}
	for id, u := range h.updates {
		if u.active() && now.Sub(u.Started) < updateTimeout {
			updating[id] = true
		}
	}
	h.mu.Unlock()

	var events []outageEvent
	known := map[string]bool{}
	h.watchMu.Lock()
	w := h.watch
	// the hub's own server: read its containers every half minute
	for _, sv := range servers {
		if sv.local && !w.localRun && now.Sub(w.localAt) >= localSvcEvery {
			w.localRun, w.localAt = true, now
			go h.readLocal(sv.id)
		}
	}
	srvDown := map[string]bool{}
	for _, sv := range servers {
		known[sv.id] = true
		key := "server/" + sv.id
		reason := ""
		d := w.svc[sv.id]
		switch {
		case sv.local:
			if d != nil && d.err != "" {
				reason = "Docker is not reachable on it"
			}
		case !sv.everSeen:
			// never connected yet: nothing to lose
		case updating[sv.id]:
			// restarting on purpose
		case !connected[sv.id]:
			reason = "Its agent is not connected to the hub"
		case !w.lastPing[sv.id].IsZero() && now.Sub(w.lastPing[sv.id]) > pingStale:
			reason = "Its agent stopped reporting to the hub"
		case d != nil && d.err != "" && now.Sub(d.at) < svcStale:
			reason = "Docker is not reachable on it"
		}
		o := open[key]
		if reason != "" {
			srvDown[sv.id] = true
		}
		if watchOff(sv.watch) {
			delete(w.srvBad, sv.id)
			if o != nil {
				events = append(events, outageEvent{close: o.ID, silent: "Offline alerts were turned off", key: sv.id})
			}
			continue
		}
		if reason == "" {
			delete(w.srvBad, sv.id)
			if o != nil {
				events = append(events, outageEvent{close: o.ID, key: sv.id})
			}
			continue
		}
		first, ok := w.srvBad[sv.id]
		if !ok {
			first = now
			if !sv.local && now.Sub(w.started) < time.Minute {
				first = w.started // down since the hub started: agents get the grace period to reconnect
			}
			w.srvBad[sv.id] = first
		}
		if o == nil && now.Sub(first) >= graceOf(sv.watch, serverGraceDef) {
			events = append(events, outageEvent{open: &store.Outage{ID: store.NewID(), Kind: "server", ServerID: sv.id, Reason: reason, Since: first}, key: sv.id})
		}
	}
	for id := range w.srvBad {
		if !known[id] {
			delete(w.srvBad, id)
		}
	}

	// services
	live := map[string]bool{} // restart history keys still in use
	projKnown := map[string]bool{}
	for _, p := range projects {
		projKnown[p.id] = true
		d := w.svc[p.serverID]
		mine := map[string][]runner.ContainerState{}
		if d != nil {
			for _, c := range d.list {
				if c.Stack == p.stack {
					mine[c.Service] = append(mine[c.Service], c)
				}
			}
		}
		// restart history, kept up to date whatever is judged below
		flaps := map[string]map[string]int{} // service -> container -> restarts in flapWindow
		for svc, cs := range mine {
			flaps[svc] = map[string]int{}
			for _, c := range cs {
				k := p.serverID + "/" + c.Name
				live[k] = true
				if prev, ok := w.lastRC[k]; ok && c.Restarts > prev {
					for i := 0; i < c.Restarts-prev && i < 10; i++ {
						w.restarts[k] = append(w.restarts[k], now)
					}
				}
				w.lastRC[k] = c.Restarts
				var keep []time.Time
				for _, t := range w.restarts[k] {
					if now.Sub(t) < flapWindow {
						keep = append(keep, t)
					}
				}
				w.restarts[k] = keep
				flaps[svc][c.Name] = len(keep)
			}
		}
		openSvc := map[string]*store.Outage{}
		for _, o := range open {
			if o.Kind == "service" && o.ProjectID == p.id {
				openSvc[o.Service] = o
			}
		}
		clearPending := func() {
			for k := range w.svcBad {
				if strings.HasPrefix(k, p.id+"/") {
					delete(w.svcBad, k)
				}
			}
		}
		closeAll := func(why string) {
			for _, o := range openSvc {
				events = append(events, outageEvent{close: o.ID, silent: why, key: p.id, service: o.Service})
			}
		}
		switch {
		case watchOff(p.watch):
			clearPending()
			closeAll("Offline alerts were turned off")
			continue
		case p.busy:
			clearPending()
			delete(w.seen, p.id)
			w.rebuilt[p.id] = true
			continue
		case p.stopped:
			clearPending()
			delete(w.seen, p.id)
			closeAll("Stopped through Dockup")
			continue
		case !p.lastEnd.IsZero() && now.Sub(p.lastEnd) < buildSettle:
			clearPending()
			w.rebuilt[p.id] = true
			continue
		case srvDown[p.serverID] || open["server/"+p.serverID] != nil:
			clearPending() // the server's own alert covers it
			continue
		case d == nil || now.Sub(d.at) > svcStale || d.err != "":
			clearPending()
			continue
		}
		seen := w.seen[p.id]
		if seen == nil {
			seen = map[string]bool{}
			w.seen[p.id] = seen
		}
		expect := map[string]bool{}
		for svc := range seen {
			expect[svc] = true
		}
		for svc := range mine {
			expect[svc] = true
			seen[svc] = true
		}
		for svc := range openSvc {
			expect[svc] = true
		}
		rebuilt := w.rebuilt[p.id]
		delete(w.rebuilt, p.id)
		for svc := range expect {
			k := p.id + "/" + svc
			o := openSvc[svc]
			cs := mine[svc]
			reason := ""
			if len(cs) == 0 {
				if seen[svc] {
					reason = "Its container is gone (removed outside Dockup?)"
				} else if o != nil && rebuilt {
					events = append(events, outageEvent{close: o.ID, silent: "No longer part of the stack", key: p.id, service: svc})
					continue
				} else if o != nil {
					reason = o.Reason // still nothing to show it is back
				}
			} else {
				reason = serviceProblem(cs, flaps[svc])
			}
			if reason == "" {
				delete(w.svcBad, k)
				if o != nil {
					events = append(events, outageEvent{close: o.ID, key: p.id, service: svc})
				}
				continue
			}
			first, ok := w.svcBad[k]
			if !ok {
				first = now
				w.svcBad[k] = first
			}
			if o == nil && now.Sub(first) >= graceOf(p.watch, serviceGraceDef) {
				events = append(events, outageEvent{open: &store.Outage{ID: store.NewID(), Kind: "service", ServerID: p.serverID, ProjectID: p.id,
					Service: svc, Reason: reason, Since: first}, key: p.id, service: svc})
			}
		}
	}
	for k := range w.restarts {
		if !live[k] {
			delete(w.restarts, k)
			delete(w.lastRC, k)
		}
	}
	for k := range w.lastRC {
		if !live[k] {
			delete(w.lastRC, k)
		}
	}
	for id := range w.seen {
		if !projKnown[id] {
			delete(w.seen, id)
			delete(w.rebuilt, id)
		}
	}
	for k := range w.svcBad {
		if !projKnown[strings.SplitN(k, "/", 2)[0]] {
			delete(w.svcBad, k)
		}
	}
	h.watchMu.Unlock()

	// outages of servers and projects that are gone
	for _, o := range open {
		if o.Kind == "server" && !known[o.ServerID] {
			events = append(events, outageEvent{close: o.ID, silent: "The server was removed", key: o.ServerID})
		}
		if o.Kind == "service" && !projKnown[o.ProjectID] {
			events = append(events, outageEvent{close: o.ID, silent: "The project was removed", key: o.ProjectID, service: o.Service})
		}
	}
	if len(events) > 0 {
		h.applyOutages(events, now)
	}
}

func outageKey(o *store.Outage) string {
	if o.Kind == "server" {
		return "server/" + o.ServerID
	}
	return "service/" + o.ProjectID + "/" + o.Service
}

// serviceProblem says why a service counts as down, or "" when it is fine.
// A running container that keeps restarting or is unhealthy makes it down.
// Otherwise one running container is enough: the load balancer keeps spare
// copies stopped. With none running, containers that exited with code 0
// finished their job (an init or migration service) and are fine.
func serviceProblem(cs []runner.ContainerState, restarts map[string]int) string {
	name := func(c runner.ContainerState, why string) string {
		if len(cs) > 1 {
			return c.Name + " " + why
		}
		return why
	}
	var probs []string
	running := false
	for _, c := range cs {
		switch {
		case c.State == "restarting":
			probs = append(probs, name(c, "keeps restarting"))
		case restarts[c.Name] >= flapRestarts:
			probs = append(probs, name(c, fmt.Sprintf("restarted %d times in %d minutes", restarts[c.Name], int(flapWindow.Minutes()))))
		case c.State == "running" && c.Health == "unhealthy":
			probs = append(probs, name(c, "is unhealthy"))
		case c.State == "running":
			running = true
		}
	}
	if len(probs) == 0 && !running {
		for _, c := range cs {
			why := ""
			switch c.State {
			case "exited":
				if c.Exit != 0 {
					why = fmt.Sprintf("exited with code %d", c.Exit)
					if c.Exit == 137 {
						why += " (killed, or out of memory)"
					}
				}
			case "dead":
				why = "is dead"
			case "created":
				why = "was created but never started"
			case "paused":
				why = "is paused"
			}
			if why != "" {
				probs = append(probs, name(c, why))
			}
		}
	}
	if len(probs) == 0 {
		return ""
	}
	sort.Strings(probs)
	out := strings.Join(probs, "; ")
	if len(cs) == 1 {
		out = strings.ToUpper(out[:1]) + out[1:]
	}
	return cut(out, 300)
}

// applyOutages saves what changed, logs it and sends one message per server
// and per project.
func (h *Hub) applyOutages(events []outageEvent, now time.Time) {
	type closed struct {
		o      store.Outage
		silent string
	}
	var opened []store.Outage
	var ended []closed
	h.db.Update(func(s *store.State) {
		for _, ev := range events {
			if ev.open != nil {
				o := *ev.open
				s.Outages = append(s.Outages, &o)
				opened = append(opened, o)
				continue
			}
			for _, o := range s.Outages {
				if o.ID == ev.close && o.Until.IsZero() {
					o.Until, o.Ended = now, ev.silent
					ended = append(ended, closed{*o, ev.silent})
				}
			}
		}
		// keep every open outage and the newest ended ones
		var keep []*store.Outage
		n := 0
		for i := len(s.Outages) - 1; i >= 0; i-- {
			o := s.Outages[i]
			if !o.Until.IsZero() {
				if n >= keepOutages {
					continue
				}
				n++
			}
			keep = append(keep, o)
		}
		for i, j := 0, len(keep)-1; i < j; i, j = i+1, j-1 {
			keep[i], keep[j] = keep[j], keep[i]
		}
		s.Outages = keep
	})

	// group into one message per server or project
	type batch struct {
		kind, id string
		down     []store.Outage
		up       []store.Outage
	}
	batches := map[string]*batch{}
	get := func(o store.Outage) *batch {
		id := o.ServerID
		if o.Kind == "service" {
			id = o.ProjectID
		}
		k := o.Kind + "/" + id
		b := batches[k]
		if b == nil {
			b = &batch{kind: o.Kind, id: id}
			batches[k] = b
		}
		return b
	}
	for _, o := range opened {
		h.logOutage(o, true, "")
		b := get(o)
		b.down = append(b.down, o)
	}
	for _, c := range ended {
		h.logOutage(c.o, false, c.silent)
		if c.silent != "" {
			continue
		}
		b := get(c.o)
		b.up = append(b.up, c.o)
	}
	for _, b := range batches {
		if len(b.down) > 0 {
			go h.sendOutage(b.kind, b.id, b.down, true)
		}
		if len(b.up) > 0 {
			go h.sendOutage(b.kind, b.id, b.up, false)
		}
	}
}

// logOutage writes the change to the hub log and the audit log.
func (h *Hub) logOutage(o store.Outage, down bool, silent string) {
	_, target := h.outageNames(o)
	action := map[bool]string{true: "server.offline", false: "server.online"}[down]
	if o.Kind == "service" {
		action = map[bool]string{true: "service.down", false: "service.up"}[down]
	}
	detail := target
	switch {
	case down:
		detail += ": " + o.Reason
	case silent != "":
		detail += ": " + silent
	default:
		detail += " after " + fmtDur(o.Until.Sub(o.Since))
	}
	log.Printf("watch: %s %s", action, detail)
	h.db.AddAudit(store.Audit{Time: time.Now(), User: "system", Action: action, Target: cut(detail, 400)})
}

// outageNames is the server or project name and a label for the outage.
func (h *Hub) outageNames(o store.Outage) (string, string) {
	name := ""
	h.db.View(func(s *store.State) {
		if o.Kind == "server" {
			if sv := h.serverByID(s, o.ServerID); sv != nil {
				name = sv.Name
			}
		} else if p := h.projectByID(s, o.ProjectID); p != nil {
			name = p.Name
		}
	})
	if name == "" {
		name = "(removed)"
	}
	if o.Kind == "service" {
		return name, name + " / " + o.Service
	}
	return name, name
}

// sendOutage sends one message about a server, or about some services of
// one project, to every channel that asked for it.
func (h *Hub) sendOutage(kind, id string, list []store.Outage, down bool) {
	ev := "up"
	if down {
		ev = "down"
	}
	type target struct {
		label string
		a     store.Alert
	}
	var ts []target
	sent := map[string]bool{}
	var m alertMsg
	h.db.View(func(s *store.State) {
		add := func(c *store.Credential, label string) {
			if c != nil && store.NotifyKinds[c.Kind] && !sent[c.ID] {
				sent[c.ID] = true // one message per credential
				ts = append(ts, target{label + " (" + c.Name + ")", credTarget(c)})
			}
		}
		fromChannels := func(p *store.Project) {
			for _, a := range p.Alerts {
				hit := false
				for _, e := range a.Events {
					hit = hit || e == ev
				}
				if !a.Enabled || !hit {
					continue
				}
				for _, cid := range a.CredIDs {
					if c := credByID(s, cid); c != nil && c.Kind == a.Kind {
						add(c, alertLabel(a))
					}
				}
			}
		}
		if kind == "server" {
			sv := h.serverByID(s, id)
			if sv == nil {
				return
			}
			if sv.Watch != nil {
				for _, cid := range sv.Watch.CredIDs {
					add(credByID(s, cid), "server "+sv.Name)
				}
			}
			var names []string
			for _, p := range s.Projects {
				if p.ServerID == id {
					names = append(names, p.Name)
					fromChannels(p)
				}
			}
			m = h.serverOutageMsg(*sv, list[0], down, names)
			return
		}
		p := h.projectByID(s, id)
		if p == nil {
			return
		}
		fromChannels(p)
		server := ""
		if sv := h.serverByID(s, p.ServerID); sv != nil {
			server = sv.Name
		}
		m = h.serviceOutageMsg(*p, server, list, down)
	})
	if len(ts) == 0 {
		return
	}
	n := 0
	for _, t := range ts {
		sec, err := h.openAlert(t.a)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			err = sendAlert(ctx, t.a, sec, m)
			cancel()
		}
		if err != nil {
			log.Printf("offline alert %s not sent: %v", t.label, err)
			continue
		}
		n++
		h.db.Update(func(s *store.State) {
			if c := credByID(s, t.a.ID); c != nil {
				c.Used, c.UsedBy = time.Now(), m.Head
			}
		})
	}
	if down && n > 0 {
		h.db.Update(func(s *store.State) {
			for _, o := range s.Outages {
				for _, x := range list {
					if o.ID == x.ID {
						o.Sent = n
					}
				}
			}
		})
	}
}

func (h *Hub) link(path string) string {
	if h.cfg.PublicURL == "" {
		return ""
	}
	return strings.TrimRight(h.cfg.PublicURL, "/") + "/" + path
}

func (h *Hub) serverOutageMsg(sv store.Server, o store.Outage, down bool, projects []string) alertMsg {
	m := alertMsg{When: time.Now(), Link: h.link("#/servers")}
	more := ""
	if len(projects) > 8 {
		more = fmt.Sprintf(" and %d more", len(projects)-8)
		projects = projects[:8]
	}
	fields := []alertField{{Label: "Server", Value: sv.Name}}
	if sv.Hostname != "" && !sv.Local {
		fields = append(fields, alertField{Label: "Host", Value: sv.Hostname, Code: true})
	}
	if down {
		m.Event, m.Emoji, m.Head = "down", "🔴", sv.Name+" is offline"
		m.Summary = o.Reason + ". Deploys to it wait until it is back."
		fields = append(fields, alertField{Label: "Down since", Value: o.Since.UTC().Format("Jan 2 15:04 UTC")})
	} else {
		m.Event, m.Emoji, m.Head = "up", "🟢", sv.Name+" is back online"
		m.Summary = "It was offline for " + fmtDur(o.Until.Sub(o.Since)) + "."
		fields = append(fields, alertField{Label: "Offline for", Value: fmtDur(o.Until.Sub(o.Since))})
	}
	if len(projects) > 0 {
		fields = append(fields, alertField{Label: "Projects", Value: strings.Join(projects, ", ") + more})
	}
	m.Fields = fields
	return m
}

func (h *Hub) serviceOutageMsg(p store.Project, server string, list []store.Outage, down bool) alertMsg {
	m := alertMsg{When: time.Now(), Link: h.link("#/projects/" + p.ID)}
	sort.Slice(list, func(i, j int) bool { return list[i].Service < list[j].Service })
	var fields []alertField
	if down {
		m.Event, m.Emoji = "down", "🔴"
		if len(list) == 1 {
			m.Head = p.Name + ": " + list[0].Service + " is down"
			m.Summary = list[0].Reason + "."
		} else {
			m.Head = fmt.Sprintf("%s: %d services are down", p.Name, len(list))
			m.Summary = "These services stopped running."
		}
		for _, o := range list {
			fields = append(fields, alertField{Label: o.Service, Value: o.Reason})
		}
	} else {
		m.Event, m.Emoji = "up", "🟢"
		if len(list) == 1 {
			m.Head = p.Name + ": " + list[0].Service + " is back"
			m.Summary = "It was down for " + fmtDur(list[0].Until.Sub(list[0].Since)) + "."
		} else {
			m.Head = fmt.Sprintf("%s: %d services are back", p.Name, len(list))
			m.Summary = "These services run again."
		}
		for _, o := range list {
			fields = append(fields, alertField{Label: o.Service, Value: "down for " + fmtDur(o.Until.Sub(o.Since))})
		}
	}
	if len(fields) > 10 {
		fields = append(fields[:10], alertField{Label: "More", Value: fmt.Sprintf("%d more services", len(list)-10)})
	}
	m.Fields = append([]alertField{{Label: "Server", Value: server}}, fields...)
	return m
}

// ---------------- views ----------------

// outageView is an outage as the panel shows it.
type outageView struct {
	store.Outage
	Server  string `json:"server"`
	Project string `json:"project,omitempty"`
}

// outageViews lists the outages u may see: open ones first, then the
// newest ended ones, at most n. Call under the state lock.
func (h *Hub) outageViews(s *store.State, u *store.User, n int) []outageView {
	vis := visible(u)
	var open, done []outageView
	for i := len(s.Outages) - 1; i >= 0; i-- {
		o := s.Outages[i]
		v := outageView{Outage: *o}
		if sv := h.serverByID(s, o.ServerID); sv != nil {
			v.Server = sv.Name
		}
		if o.Kind == "service" {
			if !sees(vis, o.ProjectID) {
				continue
			}
			if p := h.projectByID(s, o.ProjectID); p != nil {
				v.Project = p.Name
			}
		} else if vis != nil {
			mine := u.ServerRoleOn(o.ServerID) != ""
			for _, p := range s.Projects {
				mine = mine || (p.ServerID == o.ServerID && vis[p.ID])
			}
			if !mine {
				continue
			}
		}
		if o.Until.IsZero() {
			open = append(open, v)
		} else if len(done) < n {
			done = append(done, v)
		}
	}
	out := append(open, done...)
	if len(out) > n && len(open) < n {
		out = out[:n]
	}
	if out == nil {
		out = []outageView{}
	}
	return out
}

// svcWatchNote says why a project gets no service alerts right now, or "".
func (h *Hub) svcWatchNote(serverID string, local bool) string {
	if local {
		return ""
	}
	h.watchMu.Lock()
	defer h.watchMu.Unlock()
	if h.watch.old[serverID] {
		return "The agent on this project's server is too old to report its containers. Update it to get service alerts."
	}
	return ""
}

// ---------------- settings ----------------

// PUT /api/servers/{id}/watch: a server's offline alerts.
func (h *Hub) setServerWatch(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in store.Watch
	if readJSON(r, &in) != nil {
		fail(w, 400, "bad request")
		return
	}
	id := r.PathValue("id")
	name := ""
	var err error
	h.db.Update(func(s *store.State) {
		sv := h.serverByID(s, id)
		if sv == nil {
			return
		}
		if err = cleanWatch(s, &in, true); err != nil {
			return
		}
		name = sv.Name
		if !in.Off && in.Grace == 0 && len(in.CredIDs) == 0 {
			sv.Watch = nil
		} else {
			c := in
			sv.Watch = &c
		}
	})
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if name == "" {
		fail(w, 404, "server not found")
		return
	}
	state := "on"
	if in.Off {
		state = "off"
	}
	h.audit(r, u.Login, "server.watch", fmt.Sprintf("%s: offline alerts %s", name, state))
	writeJSON(w, 200, map[string]any{"ok": true})
}
