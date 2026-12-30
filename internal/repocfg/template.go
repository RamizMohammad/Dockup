package repocfg

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The project template is dockup.yml with a project: section: one file that
// describes a whole project. Dockup hands it out as a fill-in-the-blanks
// template (every key, empty) or filled from a project, and reads it back
// from an upload or from .dockup/dockup.yml in the repository.
//
// A deploy only uses the top-level keys (compose, profiles, triggers,
// health, hooks, build, timeout, rollback). The project: section is only
// used to fill in the project form, where an admin reviews and saves it.
//
// Every key is optional. A key that is left out, or left empty (name:),
// changes nothing. "" sets an empty value.

// Project is the project: section.
type Project struct {
	Name         *string       `yaml:"name"`
	Description  *string       `yaml:"description"`
	Folder       *string       `yaml:"folder"`
	Server       *string       `yaml:"server"` // server name as shown on the Servers page
	Source       *Source       `yaml:"source"`
	Dockerfile   *Dockerfile   `yaml:"dockerfile"`
	EnvFile      *string       `yaml:"env_file"`
	Env          *Env          `yaml:"env"`
	Files        *[]FileCopy   `yaml:"files"`
	Params       *[]Param      `yaml:"params"`
	Schedule     *Schedule     `yaml:"schedule"`
	Keep         *int          `yaml:"keep"`
	Disabled     *bool         `yaml:"disabled"`
	Registries   *List         `yaml:"registries"`   // names of saved registry logins
	HookSecrets  *[]HookSecret `yaml:"hook_secrets"` // env names and the saved secrets they hold
	Approvals    *Approvals    `yaml:"approvals"`
	After        *List         `yaml:"after"` // names of the projects this one deploys after
	DockupFile   *DockupFile   `yaml:"dockup_file"`
	LoadBalancer *Balancer     `yaml:"load_balancer"`
	Alerts       *[]Alert      `yaml:"alerts"`
}

// Source is where the code comes from. Credential is the name of a saved
// git credential, never a token.
type Source struct {
	Kind        *string `yaml:"kind"` // git | path
	Repo        *string `yaml:"repo"`
	Branch      *string `yaml:"branch"`
	Credential  *string `yaml:"credential"`
	GitHubApp   *bool   `yaml:"github_app"`
	CheckoutDir *string `yaml:"checkout_dir"`
	Path        *string `yaml:"path"`
}

// Dockerfile is the Dockerfile mode (a source with no compose file).
type Dockerfile struct {
	Enabled    *bool   `yaml:"enabled"`
	Context    *string `yaml:"context"`
	Dockerfile *string `yaml:"dockerfile"`
	Service    *string `yaml:"service"`
	Port       *int    `yaml:"port"`
	Publish    *int    `yaml:"publish"`
	Restart    *string `yaml:"restart"`
}

// EnvVar is one env variable. Set is false when the value was left empty
// (KEY:), which keeps the value saved in Dockup.
type EnvVar struct {
	Name  string
	Value string
	Set   bool
}

// Env is the project's env, in the file's order.
type Env []EnvVar

var reEnvName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func (e *Env) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: env: expected NAME: value lines", n.Line)
	}
	var out Env
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Kind != yaml.ScalarNode || !reEnvName.MatchString(k.Value) {
			return fmt.Errorf("line %d: env: %q is not a valid variable name", k.Line, k.Value)
		}
		if seen[k.Value] {
			return fmt.Errorf("line %d: env: %s is listed twice", k.Line, k.Value)
		}
		seen[k.Value] = true
		if v.Kind != yaml.ScalarNode {
			return fmt.Errorf("line %d: env: the value of %s must be text", v.Line, k.Value)
		}
		x := EnvVar{Name: k.Value}
		if v.Tag != "!!null" {
			x.Value, x.Set = v.Value, true
		}
		out = append(out, x)
	}
	*e = out
	return nil
}

// FileCopy is a file on the server copied beside the compose file.
type FileCopy struct {
	Src  string `yaml:"src"`
	Dest string `yaml:"dest"`
}

// Param is a build parameter.
type Param struct {
	Name    string `yaml:"name"`
	Default string `yaml:"default"`
	Choices List   `yaml:"choices"`
	Secret  bool   `yaml:"secret"`
	Help    string `yaml:"help"`
}

// Schedule deploys on a cron schedule.
type Schedule struct {
	Cron    *string `yaml:"cron"`
	PollSCM *bool   `yaml:"poll_scm"`
}

// HookSecret gives the hooks a saved secret as an env variable.
type HookSecret struct {
	Name       string `yaml:"name"`
	Credential string `yaml:"credential"`
}

// Approvals make deploys wait for an admin of the project.
type Approvals struct {
	Required    *bool `yaml:"required"`
	SelfApprove *bool `yaml:"self_approve"`
	Hours       *int  `yaml:"hours"`
}

// DockupFile is whether deploys read the deploy keys of this file from the
// repository, and whether it may set the hooks.
type DockupFile struct {
	Enabled *bool `yaml:"enabled"`
	Hooks   *bool `yaml:"hooks"`
}

// Balancer is the load balancer and autoscaling.
type Balancer struct {
	Enabled *bool   `yaml:"enabled"`
	Service *string `yaml:"service"`
	Port    *int    `yaml:"port"`
	Publish *int    `yaml:"publish"`
	Max     *int    `yaml:"max"`
	CPUUp   *int    `yaml:"cpu_up"`
	CPUDown *int    `yaml:"cpu_down"`
}

// Alert is one alert channel; Credentials are names of saved notification
// credentials of the same kind.
type Alert struct {
	Kind        string `yaml:"kind"`
	Name        string `yaml:"name"`
	Enabled     *bool  `yaml:"enabled"`
	Events      List   `yaml:"events"`
	Credentials List   `yaml:"credentials"`
}

// Check validates what the file itself can tell about the project section.
// Names of servers and credentials are checked by Dockup when it fills the
// form.
func (p *Project) Check() error {
	if p == nil {
		return nil
	}
	if s := p.Source; s != nil && s.Kind != nil {
		switch strings.TrimSpace(*s.Kind) {
		case "git", "path", "":
		default:
			return fmt.Errorf("project.source.kind: must be git or path, not %q", *s.Kind)
		}
	}
	if p.Env != nil && len(*p.Env) > 300 {
		return errors.New("project.env: at most 300 variables")
	}
	if p.Files != nil {
		for i, f := range *p.Files {
			if strings.TrimSpace(f.Src) == "" {
				return fmt.Errorf("project.files[%d]: src is required", i)
			}
		}
	}
	if p.Params != nil {
		for i, x := range *p.Params {
			if strings.TrimSpace(x.Name) == "" {
				return fmt.Errorf("project.params[%d]: name is required", i)
			}
		}
	}
	if p.HookSecrets != nil {
		for i, x := range *p.HookSecrets {
			if strings.TrimSpace(x.Name) == "" || strings.TrimSpace(x.Credential) == "" {
				return fmt.Errorf("project.hook_secrets[%d]: name and credential are required", i)
			}
		}
	}
	if p.Alerts != nil {
		for i, a := range *p.Alerts {
			switch a.Kind {
			case "telegram", "discord", "slack", "email":
			default:
				return fmt.Errorf("project.alerts[%d]: kind must be telegram, discord, slack or email", i)
			}
		}
	}
	return nil
}

// Any reports whether the section sets at least one key.
func (s *Source) Any() bool {
	return s != nil && (s.Kind != nil || s.Repo != nil || s.Branch != nil || s.Credential != nil || s.GitHubApp != nil || s.CheckoutDir != nil || s.Path != nil)
}

// Any reports whether the section sets at least one key.
func (d *Dockerfile) Any() bool {
	return d != nil && (d.Enabled != nil || d.Context != nil || d.Dockerfile != nil || d.Service != nil || d.Port != nil || d.Publish != nil || d.Restart != nil)
}

// Any reports whether the section sets at least one key.
func (s *Schedule) Any() bool { return s != nil && (s.Cron != nil || s.PollSCM != nil) }

// Any reports whether the section sets at least one key.
func (a *Approvals) Any() bool {
	return a != nil && (a.Required != nil || a.SelfApprove != nil || a.Hours != nil)
}

// Any reports whether the section sets at least one key.
func (d *DockupFile) Any() bool { return d != nil && (d.Enabled != nil || d.Hooks != nil) }

// Any reports whether the section sets at least one key.
func (b *Balancer) Any() bool {
	return b != nil && (b.Enabled != nil || b.Service != nil || b.Port != nil || b.Publish != nil || b.Max != nil || b.CPUUp != nil || b.CPUDown != nil)
}

// Keys lists in words which project settings the section sets, for logs.
func (p *Project) Keys() []string {
	if p == nil {
		return nil
	}
	var out []string
	add := func(on bool, s string) {
		if on {
			out = append(out, s)
		}
	}
	add(p.Name != nil, "name")
	add(p.Description != nil, "description")
	add(p.Folder != nil, "folder")
	add(p.Server != nil, "server")
	add(p.Source.Any(), "source")
	add(p.Dockerfile.Any(), "dockerfile")
	add(p.EnvFile != nil, "env_file")
	add(p.Env != nil, "env")
	add(p.Files != nil, "files")
	add(p.Params != nil, "params")
	add(p.Schedule.Any(), "schedule")
	add(p.Keep != nil, "keep")
	add(p.Disabled != nil, "disabled")
	add(p.Registries != nil, "registries")
	add(p.HookSecrets != nil, "hook_secrets")
	add(p.Approvals.Any(), "approvals")
	add(p.After != nil, "after")
	add(p.DockupFile.Any(), "dockup_file")
	add(p.LoadBalancer.Any(), "load_balancer")
	add(p.Alerts != nil, "alerts")
	return out
}

// ---------------- writing the template ----------------

// Values is a whole project as the template shows it. The zero value with
// Blank set gives the fill-in-the-blanks template.
type Values struct {
	Blank bool // write every key empty, with hints

	Compose        string
	Profiles       []string
	Triggers       *Triggers
	HealthURL      string
	HealthTimeout  int
	PreHook        string
	PostHook       string
	Pull, NoCache  bool
	Timeout        int
	Rollback       bool
	Name, Desc     string
	Folder, Server string
	Kind           string
	Repo, Branch   string
	Credential     string
	GitHubApp      bool
	CheckoutDir    string
	Path           string
	Dockerfile     *Dockerfile // nil: off
	EnvFile        string
	EnvNames       []string // values are never written
	Files          []FileCopy
	Params         []Param
	Cron           string
	PollSCM        bool
	Keep           int
	Disabled       bool
	Registries     []string
	HookSecrets    []HookSecret
	Approval       bool
	SelfApprove    bool
	ApprovalHours  int
	After          []string
	DockupFile     bool
	DockupHooks    bool
	Balancer       *Balancer // nil: off
	Alerts         []Alert
}

// Field is one line of the template, for the fill-in-the-blanks view.
type Field struct {
	Key    string `json:"key"`   // project.source.repo
	Label  string `json:"label"` // repo
	Depth  int    `json:"depth"`
	Value  string `json:"value"`  // as written in the file; "" = blank
	Hint   string `json:"hint"`   // what goes there
	Deploy bool   `json:"deploy"` // a deploy reads it from the repository
	Group  bool   `json:"group"`  // a heading for the keys under it
}

type writer struct {
	b      strings.Builder
	fields []Field
	blank  bool
	deploy bool
	path   []string
}

var (
	rePlain     = regexp.MustCompile(`^[A-Za-z0-9_./][A-Za-z0-9_./@*+:, -]*$`)
	rePlainFlow = regexp.MustCompile(`^[A-Za-z0-9_./][A-Za-z0-9_./*+-]*$`)
)

// quote writes s as a YAML scalar: plain when that reads back the same,
// double-quoted otherwise.
func quote(s string) string {
	switch strings.ToLower(s) {
	case "", "true", "false", "yes", "no", "on", "off", "null", "~", "y", "n":
		return strconv.Quote(s)
	}
	if rePlain.MatchString(s) && !strings.HasSuffix(s, " ") && !strings.Contains(s, ": ") && !strings.Contains(s, " #") && !strings.HasSuffix(s, ":") {
		if _, err := strconv.ParseFloat(s, 64); err != nil && !strings.HasPrefix(s, "-") {
			return s
		}
	}
	b, _ := json.Marshal(s) // a JSON string is a valid YAML double-quoted string
	return string(b)
}

func flow(list []string) string {
	if len(list) == 0 {
		return "[]"
	}
	out := make([]string, len(list))
	for i, v := range list {
		if q := quote(v); rePlainFlow.MatchString(q) {
			out[i] = q
		} else {
			b, _ := json.Marshal(v)
			out[i] = string(b)
		}
	}
	return "[" + strings.Join(out, ", ") + "]"
}

func (w *writer) indent() string { return strings.Repeat("  ", len(w.path)) }

func (w *writer) key(k string) string {
	return strings.Join(append(append([]string{}, w.path...), k), ".")
}

func (w *writer) comment(text string) {
	for _, l := range strings.Split(text, "\n") {
		w.b.WriteString(w.indent() + "# " + l + "\n")
	}
}

// line writes key: value with its hint above it. value is already YAML;
// "" leaves the key blank.
func (w *writer) line(k, value, hint string) {
	if hint != "" {
		w.comment(hint)
	}
	if w.blank {
		value = ""
	}
	if value == "" {
		w.b.WriteString(w.indent() + k + ":\n")
	} else {
		w.b.WriteString(w.indent() + k + ": " + value + "\n")
	}
	w.fields = append(w.fields, Field{Key: w.key(k), Label: k, Depth: len(w.path), Value: value, Hint: hint, Deploy: w.deploy})
}

func (w *writer) str(k, v, hint string) {
	if strings.Contains(v, "\n") && !w.blank {
		if hint != "" {
			w.comment(hint)
		}
		w.b.WriteString(w.indent() + k + ": |-\n")
		for _, l := range strings.Split(v, "\n") {
			w.b.WriteString(w.indent() + "  " + l + "\n")
		}
		w.fields = append(w.fields, Field{Key: w.key(k), Label: k, Depth: len(w.path), Value: v, Hint: hint, Deploy: w.deploy})
		return
	}
	w.line(k, quote(v), hint)
}

func (w *writer) boolean(k string, v bool, hint string)  { w.line(k, strconv.FormatBool(v), hint) }
func (w *writer) num(k string, v int, hint string)       { w.line(k, strconv.Itoa(v), hint) }
func (w *writer) list(k string, v []string, hint string) { w.line(k, flow(v), hint) }

// group writes a mapping key and the keys under it.
func (w *writer) group(k, hint string, body func()) {
	if hint != "" {
		w.comment(hint)
	}
	w.b.WriteString(w.indent() + k + ":\n")
	w.fields = append(w.fields, Field{Key: w.key(k), Label: k, Depth: len(w.path), Hint: hint, Deploy: w.deploy, Group: true})
	w.path = append(w.path, k)
	body()
	w.path = w.path[:len(w.path)-1]
}

// items writes a list of mappings, one "- key: value" block per item.
func (w *writer) items(k, hint, example string, rows [][][2]string) {
	if hint != "" {
		w.comment(hint)
	}
	value := ""
	if w.blank || len(rows) == 0 {
		if example != "" {
			w.comment("e.g. " + example)
		}
		if w.blank {
			w.b.WriteString(w.indent() + k + ":\n")
		} else {
			w.b.WriteString(w.indent() + k + ": []\n")
			value = "[]"
		}
	} else {
		w.b.WriteString(w.indent() + k + ":\n")
		var sum []string
		for _, r := range rows {
			for i, kv := range r {
				lead := "    "
				if i == 0 {
					lead = "  - "
				}
				w.b.WriteString(w.indent() + lead + kv[0] + ": " + kv[1] + "\n")
			}
			if len(r) > 0 {
				sum = append(sum, strings.Trim(r[0][1], `"`))
			}
		}
		value = strings.Join(sum, ", ")
	}
	w.fields = append(w.fields, Field{Key: w.key(k), Label: k, Depth: len(w.path), Value: value, Hint: hint, Deploy: w.deploy})
}

// Render writes v as a commented dockup.yml and lists its lines for the
// fill-in-the-blanks view.
func Render(v *Values) ([]byte, []Field) {
	w := &writer{blank: v.Blank}
	w.b.WriteString("# Dockup project file. Keep it as .dockup/dockup.yml in the repository,\n" +
		"# or fill it in and upload it in Dockup (Configure > Template).\n" +
		"# A key that is left out or left empty (name:) changes nothing; \"\" sets an\n" +
		"# empty value. Secrets never go here: env values stay empty and credentials\n" +
		"# are named, not written out.\n")
	w.b.WriteString("version: 1\n\n")

	w.deploy = true
	w.comment("---- Deploy settings ----\nA deploy reads these from .dockup/dockup.yml in the repository when the\nproject allows it (project.dockup_file.enabled). An upload puts them in the form.")
	w.str("compose", v.Compose, "Compose file, relative to the repository root, e.g. deploy/compose.yaml")
	w.list("profiles", v.Profiles, "Compose profiles to start, e.g. [web, worker]")
	t := v.Triggers
	if t == nil {
		t = &Triggers{}
	}
	on := t.On
	if on == "" {
		on = "branch"
	}
	w.group("triggers", "Which webhook pushes deploy", func() {
		w.str("on", on, "branch | tags | both")
		w.list("tags", t.Tags, "Tag patterns, e.g. [v*]. Empty: any tag")
		w.list("paths", t.Paths, "Deploy a branch push only when one of these changed, e.g. [src/**]")
		w.list("ignore", t.Ignore, "Changed files that never count, e.g. [docs/**, \"*.md\"]")
	})
	w.group("health", "Health check after a deploy", func() {
		w.str("url", v.HealthURL, "e.g. http://web:3000/healthz. \"\" turns it off")
		w.num("timeout", v.HealthTimeout, "Seconds to wait for it")
	})
	w.group("hooks", "Shell commands on the server. From the repository only if project.dockup_file.hooks is on", func() {
		w.str("pre", v.PreHook, "Before the deploy, e.g. ./scripts/migrate.sh")
		w.str("post", v.PostHook, "After a successful deploy")
	})
	w.group("build", "", func() {
		w.boolean("pull", v.Pull, "Pull newer base images on every build")
		w.boolean("no_cache", v.NoCache, "Build without the layer cache")
	})
	w.num("timeout", v.Timeout, "Minutes a deploy may run (0 = Dockup's default, 30)")
	w.boolean("rollback", v.Rollback, "Go back to the last good deploy when the health check fails")

	w.b.WriteString("\n")
	w.deploy = false
	w.comment("---- Project settings ----\nOnly an upload or \"Load from git\" uses these, to fill in the project form\nfor you to check and save. A deploy never reads them.")
	w.group("project", "", func() {
		w.str("name", v.Name, "Project name (required)")
		w.str("description", v.Desc, "")
		w.str("folder", v.Folder, "Folder on the Projects page")
		w.str("server", v.Server, "Server name as shown on the Servers page (required)")
		w.group("source", "", func() {
			kind := v.Kind
			if kind == "" {
				kind = "git"
			}
			w.str("kind", kind, "git | path")
			w.str("repo", v.Repo, "git: https://github.com/you/app.git or git@github.com:you/app.git")
			w.str("branch", v.Branch, "git: branch to deploy, e.g. main")
			w.str("credential", v.Credential, "git: name of a saved credential for a private repository. \"\" = public")
			w.boolean("github_app", v.GitHubApp, "git: read the repository through the connected GitHub App")
			w.str("checkout_dir", v.CheckoutDir, "git: folder on the server for the checkout. \"\" = Dockup's default")
			w.str("path", v.Path, "path: folder (or compose file) on the server, e.g. /opt/stacks/app")
		})
		d := v.Dockerfile
		if d == nil {
			off := false
			d = &Dockerfile{Enabled: &off}
		}
		w.group("dockerfile", "For a source with a Dockerfile and no compose file", func() {
			w.boolean("enabled", deref(d.Enabled), "")
			w.str("context", derefS(d.Context), "Build context, e.g. .")
			w.str("dockerfile", derefS(d.Dockerfile), "e.g. Dockerfile")
			w.str("service", derefS(d.Service), "Service name, e.g. app")
			w.num("port", derefI(d.Port), "Port the app listens on in the container (0 = none)")
			w.num("publish", derefI(d.Publish), "Port on the server (0 = the same)")
			w.str("restart", derefS(d.Restart), "unless-stopped | always | on-failure | no")
		})
		w.str("env_file", v.EnvFile, "Path of an .env file on the server")
		if v.Blank || len(v.EnvNames) == 0 {
			// left empty even for a project without env, so that an upload of
			// the file never clears an env it could not list
			w.comment("Env variables, NAME: value. Leave a value empty (NAME:) to keep the one saved\nin Dockup. Listing env replaces the list: names left out are removed.\nNever commit values to git: from git, only the names are used.")
			w.comment("e.g.\n  DATABASE_URL:\n  LOG_LEVEL: info")
			w.b.WriteString(w.indent() + "env:\n")
			w.fields = append(w.fields, Field{Key: "project.env", Label: "env", Depth: 1, Hint: "NAME: value lines. An empty value keeps the saved one"})
		} else {
			w.group("env", "Env variables. Values are never written here: an empty value keeps the one\nsaved in Dockup. Names left out are removed. Fill in a value to change it.", func() {
				for _, n := range v.EnvNames {
					w.line(n, "", "")
				}
			})
		}
		var rows [][][2]string
		for _, f := range v.Files {
			rows = append(rows, [][2]string{{"src", quote(f.Src)}, {"dest", quote(f.Dest)}})
		}
		w.items("files", "Files on the server copied beside the compose file", "- src: /etc/app/key.json\n      dest: key.json", rows)
		rows = nil
		for _, p := range v.Params {
			r := [][2]string{{"name", quote(p.Name)}, {"default", quote(p.Default)}}
			if len(p.Choices) > 0 {
				r = append(r, [2]string{"choices", flow(p.Choices)})
			}
			if p.Secret {
				r = append(r, [2]string{"secret", "true"})
			}
			if p.Help != "" {
				r = append(r, [2]string{"help", quote(p.Help)})
			}
			rows = append(rows, r)
		}
		w.items("params", "Build parameters, asked for at each deploy", "- name: VERSION\n      default: latest", rows)
		w.group("schedule", "", func() {
			w.str("cron", v.Cron, "5-field schedule, e.g. 0 3 * * *. \"\" = none")
			w.boolean("poll_scm", v.PollSCM, "With cron: only deploy when the branch has new commits")
		})
		w.num("keep", v.Keep, "Builds to keep (0 = 50)")
		w.boolean("disabled", v.Disabled, "Turn off deploys")
		w.list("registries", v.Registries, "Names of saved registry logins")
		rows = nil
		for _, x := range v.HookSecrets {
			rows = append(rows, [][2]string{{"name", quote(x.Name)}, {"credential", quote(x.Credential)}})
		}
		w.items("hook_secrets", "Saved secrets the hooks get as env, by credential name", "- name: SENTRY_TOKEN\n      credential: sentry", rows)
		w.group("approvals", "", func() {
			w.boolean("required", v.Approval, "Every deploy waits for an admin of the project")
			w.boolean("self_approve", v.SelfApprove, "The person who started a deploy may approve it")
			w.num("hours", v.ApprovalHours, "Hours a request waits (0 = 24)")
		})
		w.list("after", v.After, "Deploy after these projects deploy (names)")
		w.group("dockup_file", "", func() {
			w.boolean("enabled", v.DockupFile, "Read the deploy settings above from .dockup/dockup.yml at each deploy")
			w.boolean("hooks", v.DockupHooks, "Let the file in the repository set the hooks")
		})
		lb := v.Balancer
		if lb == nil {
			off := false
			lb = &Balancer{Enabled: &off}
		}
		w.group("load_balancer", "", func() {
			w.boolean("enabled", deref(lb.Enabled), "Run one service as 1 to 3 copies behind a load balancer")
			w.str("service", derefS(lb.Service), "")
			w.num("port", derefI(lb.Port), "Port inside the container")
			w.num("publish", derefI(lb.Publish), "Load balancer port on the server")
			w.num("max", derefI(lb.Max), "2 or 3")
			w.num("cpu_up", derefI(lb.CPUUp), "Average CPU % that adds a copy (default 70)")
			w.num("cpu_down", derefI(lb.CPUDown), "Average CPU % that removes one (default 20)")
		})
		rows = nil
		for _, a := range v.Alerts {
			r := [][2]string{{"kind", quote(a.Kind)}}
			if a.Name != "" {
				r = append(r, [2]string{"name", quote(a.Name)})
			}
			r = append(r, [2]string{"enabled", strconv.FormatBool(a.Enabled == nil || *a.Enabled)},
				[2]string{"events", flow(a.Events)}, [2]string{"credentials", flow(a.Credentials)})
			rows = append(rows, r)
		}
		w.items("alerts", "Alerts: kind telegram | discord | slack | email, events success | failed |\nhealth | recovered | cancelled | down | up, credentials by name", "- kind: telegram\n      events: [failed, recovered]\n      credentials: [ops-bot]", rows)
	})
	return []byte(w.b.String()), w.fields
}

func deref(b *bool) bool {
	return b != nil && *b
}

func derefS(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefI(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}
