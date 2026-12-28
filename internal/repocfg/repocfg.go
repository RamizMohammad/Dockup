// Package repocfg reads dockup.yml, the optional file in a project's
// repository (or folder) that sets some of the project's settings, like a
// Jenkinsfile, and holds the trigger rules that decide which pushes deploy.
//
// The file only shapes how the stack is deployed. It can never choose the
// server, credentials, env secrets, who has access or whether a deploy needs
// approval: those stay in Dockup.
package repocfg

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Dir is the folder at the top of the source that holds the project's file.
const Dir = ".dockup"

// Names are the files looked for at the top of the source, in order: the
// file in the .dockup folder first, then the older places at the top.
var Names = []string{Dir + "/dockup.yml", Dir + "/dockup.yaml", "dockup.yml", "dockup.yaml", ".dockup.yml", ".dockup.yaml"}

// MaxSize is the largest file read.
const MaxSize = 16 << 10

// IsName reports whether p (a path relative to the repository root) is the
// dockup.yml file itself.
func IsName(p string) bool {
	for _, n := range Names {
		if p == n {
			return true
		}
	}
	return false
}

// List is a list of strings written as a YAML list or as one string with
// commas ("web, worker").
type List []string

func (l *List) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		*l = splitList(n.Value)
		return nil
	case yaml.SequenceNode:
		var out []string
		for _, c := range n.Content {
			if c.Kind != yaml.ScalarNode {
				return fmt.Errorf("line %d: expected a text value in the list", c.Line)
			}
			if v := strings.TrimSpace(c.Value); v != "" {
				out = append(out, v)
			}
		}
		*l = out
		return nil
	}
	return fmt.Errorf("line %d: expected a list or a comma separated text", n.Line)
}

func splitList(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Triggers narrow which webhook pushes deploy. Nil or empty deploys every
// push to the project's branch, as without rules.
type Triggers struct {
	// On is what pushes deploy: branch (pushes to the project's branch, the
	// default), tags (only tags that match Tags) or both.
	On string `json:"on,omitempty" yaml:"on"`
	// Tags are tag name patterns (v*, release-*). Empty matches every tag.
	Tags List `json:"tags,omitempty" yaml:"tags"`
	// Paths: a branch push deploys only when a changed file matches one.
	// Empty: every changed file counts.
	Paths List `json:"paths,omitempty" yaml:"paths"`
	// Ignore: changed files that match one never count.
	Ignore List `json:"ignore,omitempty" yaml:"ignore"`
}

// Empty reports whether t sets nothing.
func (t *Triggers) Empty() bool {
	return t == nil || ((t.On == "" || t.On == "branch") && len(t.Tags) == 0 && len(t.Paths) == 0 && len(t.Ignore) == 0)
}

// OnBranch reports whether pushes to the branch deploy.
func (t *Triggers) OnBranch() bool { return t == nil || t.On != "tags" }

// OnTags reports whether tag pushes deploy.
func (t *Triggers) OnTags() bool { return t != nil && (t.On == "tags" || t.On == "both") }

// HasPaths reports whether path rules are set.
func (t *Triggers) HasPaths() bool { return t != nil && (len(t.Paths) > 0 || len(t.Ignore) > 0) }

// TagMatch reports whether tag fits one of the tag patterns (none = any).
func (t *Triggers) TagMatch(tag string) bool {
	if t == nil || len(t.Tags) == 0 {
		return true
	}
	for _, p := range t.Tags {
		if ok, _ := path.Match(p, tag); ok {
			return true
		}
	}
	return false
}

// Relevant returns the changed files that count under the path rules: those
// that match Paths (all when it is empty) and match no Ignore pattern.
func (t *Triggers) Relevant(files []string) []string {
	var out []string
	for _, f := range files {
		f = strings.TrimPrefix(f, "/")
		if f == "" {
			continue
		}
		if t != nil && len(t.Paths) > 0 && !anyGlob(t.Paths, f) {
			continue
		}
		if t != nil && anyGlob(t.Ignore, f) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// Describe says in a few words what deploys, for logs and skip reasons.
func (t *Triggers) Describe(branch string) string {
	tags := "any tag"
	if t != nil && len(t.Tags) > 0 {
		tags = "tags " + strings.Join(t.Tags, ", ")
	}
	switch {
	case t != nil && t.On == "tags":
		return tags + " only"
	case t != nil && t.On == "both":
		return "pushes to " + branch + " and " + tags
	}
	return "pushes to " + branch
}

func anyGlob(pats []string, f string) bool {
	for _, p := range pats {
		if Glob(p, f) {
			return true
		}
	}
	return false
}

// Glob matches a repository path against a pattern in the style of
// .gitignore: a pattern without a slash matches a file or folder name at any
// depth (*.md, docs); one with a slash is matched from the repository root
// (docs/**, src/api/*.go); ** stands for any number of folders; a trailing
// slash or a pattern naming a folder matches everything in it.
func Glob(pattern, name string) bool {
	pattern = strings.TrimSpace(pattern)
	pattern = strings.TrimPrefix(pattern, "./")
	if pattern == "" {
		return false
	}
	segs := strings.Split(strings.Trim(name, "/"), "/")
	anchored := strings.Contains(strings.TrimSuffix(pattern, "/"), "/")
	pattern = strings.Trim(pattern, "/")
	if !anchored {
		for _, s := range segs {
			if ok, _ := path.Match(pattern, s); ok {
				return true
			}
		}
		return false
	}
	return matchSegs(strings.Split(pattern, "/"), segs)
}

func matchSegs(p, s []string) bool {
	if len(p) == 0 {
		return true // the pattern named the file, or a folder that holds it
	}
	if p[0] == "**" {
		for i := 0; i <= len(s); i++ {
			if matchSegs(p[1:], s[i:]) {
				return true
			}
		}
		return false
	}
	if len(s) == 0 {
		return false
	}
	if ok, _ := path.Match(p[0], s[0]); !ok {
		return false
	}
	return matchSegs(p[1:], s[1:])
}

// Limits on trigger rules.
const (
	maxTags     = 20
	maxPaths    = 50
	maxPattern  = 200
	maxHookSize = 4000
)

// Normalize trims t and returns nil when it sets nothing.
func Normalize(t *Triggers) *Triggers {
	if t == nil {
		return nil
	}
	c := Triggers{On: strings.ToLower(strings.TrimSpace(t.On))}
	trim := func(in List) List {
		var out List
		for _, v := range in {
			if v = strings.TrimSpace(v); v != "" {
				out = append(out, v)
			}
		}
		return out
	}
	c.Tags, c.Paths, c.Ignore = trim(t.Tags), trim(t.Paths), trim(t.Ignore)
	if c.On == "branch" {
		c.On = ""
	}
	if c.Empty() {
		return nil
	}
	return &c
}

// Check validates trigger rules.
func (t *Triggers) Check() error {
	if t == nil {
		return nil
	}
	switch t.On {
	case "", "branch", "tags", "both":
	default:
		return fmt.Errorf("triggers: on must be branch, tags or both, not %q", t.On)
	}
	if len(t.Tags) > maxTags {
		return fmt.Errorf("triggers: at most %d tag patterns", maxTags)
	}
	if len(t.Paths) > maxPaths || len(t.Ignore) > maxPaths {
		return fmt.Errorf("triggers: at most %d path patterns in paths and in ignore", maxPaths)
	}
	for _, p := range t.Tags {
		if err := checkPattern(p); err != nil {
			return fmt.Errorf("triggers: tag pattern %q: %v", p, err)
		}
	}
	for _, p := range append(append(List{}, t.Paths...), t.Ignore...) {
		if err := checkPattern(p); err != nil {
			return fmt.Errorf("triggers: path pattern %q: %v", p, err)
		}
		for _, s := range strings.Split(strings.Trim(p, "/"), "/") {
			if s == ".." {
				return fmt.Errorf("triggers: path pattern %q: .. is not allowed", p)
			}
			if s != "**" {
				if _, err := path.Match(s, ""); err != nil {
					return fmt.Errorf("triggers: path pattern %q: %v", p, err)
				}
			}
		}
	}
	return nil
}

func checkPattern(p string) error {
	if p == "" || len(p) > maxPattern {
		return fmt.Errorf("must be 1 to %d characters", maxPattern)
	}
	if strings.ContainsAny(p, "\x00\n\r\t") {
		return errors.New("control characters are not allowed")
	}
	if _, err := path.Match(p, ""); err != nil {
		return errors.New("bad pattern syntax")
	}
	return nil
}

// File is what dockup.yml can set. A key that is present replaces the
// project's setting for it; a key that is left out keeps the setting made
// in Dockup.
type File struct {
	Version  int       `yaml:"version"`
	Compose  *string   `yaml:"compose"`
	Profiles *List     `yaml:"profiles"`
	Triggers *Triggers `yaml:"triggers"`
	Health   *Health   `yaml:"health"`
	Hooks    *Hooks    `yaml:"hooks"`
	Build    *Build    `yaml:"build"`
	// Timeout stops a build that runs longer, in minutes (0 = Dockup's
	// default). Rollback turns going back to the last good deploy after a
	// failed health check on or off. The hub applies both from the next
	// build after the file is read.
	Timeout  *int  `yaml:"timeout"`
	Rollback *bool `yaml:"rollback"`
	// Project holds the settings that stay in Dockup (name, server, source,
	// env, credentials, approvals...). A deploy never reads them: only an
	// upload of the file or "Load from git" in the project form uses them,
	// and the form shows them for review before anything is saved.
	Project *Project `yaml:"project"`
}

// Health is the health check after a deploy. An empty url turns it off.
type Health struct {
	URL     *string `yaml:"url"`
	Timeout *int    `yaml:"timeout"` // seconds
}

// Hooks are the shell commands run before and after a deploy.
type Hooks struct {
	Pre  *string `yaml:"pre"`
	Post *string `yaml:"post"`
}

// Build are image build options.
type Build struct {
	NoCache *bool `yaml:"no_cache"`
	Pull    *bool `yaml:"pull"`
}

var (
	reProfile  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	reTypeName = regexp.MustCompile(` in type [\w.*\[\]]+`)
	reNotFound = regexp.MustCompile(`field (\S+) not found`)
)

// Parse reads and checks a dockup.yml. An empty file sets nothing.
func Parse(data []byte) (*File, error) {
	if len(data) > MaxSize {
		return nil, fmt.Errorf("the file is larger than %d KB", MaxSize>>10)
	}
	var f File
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		if errors.Is(err, io.EOF) {
			return &File{}, nil
		}
		return nil, cleanErr(err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err == nil {
		return nil, errors.New("only one YAML document is allowed (remove the --- separator)")
	}
	if err := f.Check(); err != nil {
		return nil, err
	}
	f.Triggers = Normalize(f.Triggers)
	if f.Triggers == nil && hasKey(data, "triggers") && !blankKey(data, "triggers") {
		f.Triggers = &Triggers{} // triggers: {} sets the file's rules to "every push"
	}
	return &f, nil
}

// blankKey reports whether the top-level key of data holds only keys with
// no value (a fill-in-the-blanks section that was not filled in), which
// changes nothing. A bare "triggers:" still means every push.
func blankKey(data []byte, key string) bool {
	var n yaml.Node
	if yaml.Unmarshal(data, &n) != nil || len(n.Content) == 0 || n.Content[0].Kind != yaml.MappingNode {
		return false
	}
	m := n.Content[0].Content
	for i := 0; i+1 < len(m); i += 2 {
		if m[i].Value != key {
			continue
		}
		v := m[i+1]
		if v.Kind != yaml.MappingNode || len(v.Content) == 0 {
			return false
		}
		for j := 1; j < len(v.Content); j += 2 {
			if c := v.Content[j]; c.Kind != yaml.ScalarNode || c.Tag != "!!null" {
				return false
			}
		}
		return true
	}
	return false
}

// hasKey reports whether the top-level mapping of data has key.
func hasKey(data []byte, key string) bool {
	var n yaml.Node
	if yaml.Unmarshal(data, &n) != nil || len(n.Content) == 0 || n.Content[0].Kind != yaml.MappingNode {
		return false
	}
	m := n.Content[0].Content
	for i := 0; i+1 < len(m); i += 2 {
		if m[i].Value == key {
			return true
		}
	}
	return false
}

func cleanErr(err error) error {
	s := strings.TrimPrefix(err.Error(), "yaml: ")
	s = strings.TrimPrefix(s, "unmarshal errors:\n")
	s = reTypeName.ReplaceAllString(s, "")
	s = reNotFound.ReplaceAllString(s, `unknown setting "$1"`)
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return errors.New(strings.Join(lines, "; "))
}

// Check validates the values of f.
func (f *File) Check() error {
	if f.Version != 0 && f.Version != 1 {
		return fmt.Errorf("version: only version 1 is known, not %d", f.Version)
	}
	if c := f.Compose; c != nil {
		v := strings.TrimSpace(*c)
		if strings.HasPrefix(v, "/") || strings.Contains(v, "..") || strings.ContainsAny(v, "\x00\n\r") || len(v) > 300 {
			return errors.New("compose: must be a path inside the repository, such as deploy/compose.yaml")
		}
		*c = v
	}
	if f.Profiles != nil {
		for _, p := range *f.Profiles {
			if !reProfile.MatchString(p) {
				return fmt.Errorf("profiles: %q is not a valid profile name", p)
			}
		}
	}
	if err := f.Triggers.Check(); err != nil {
		return err
	}
	if err := f.Project.Check(); err != nil {
		return err
	}
	if h := f.Health; h != nil {
		if h.URL != nil {
			u := strings.TrimSpace(*h.URL)
			if u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
				return errors.New("health.url: must start with http:// or https://")
			}
			*h.URL = u
		}
		if h.Timeout != nil && (*h.Timeout < 0 || *h.Timeout > 3600) {
			return errors.New("health.timeout: must be between 0 and 3600 seconds")
		}
	}
	if f.Timeout != nil && (*f.Timeout < 0 || *f.Timeout > 1440) {
		return errors.New("timeout: must be between 0 and 1440 minutes")
	}
	if h := f.Hooks; h != nil {
		for k, v := range map[string]*string{"hooks.pre": h.Pre, "hooks.post": h.Post} {
			if v != nil && (len(*v) > maxHookSize || strings.ContainsRune(*v, 0)) {
				return fmt.Errorf("%s: at most %d characters", k, maxHookSize)
			}
		}
	}
	return nil
}

// Sets lists, in words, what the file sets, for logs and the project page.
func (f *File) Sets() []string {
	var out []string
	add := func(on bool, s string) {
		if on {
			out = append(out, s)
		}
	}
	add(f.Compose != nil, "compose file")
	add(f.Profiles != nil, "profiles")
	add(f.Triggers != nil, "trigger rules")
	add(f.Health != nil && f.Health.URL != nil, "health check")
	add(f.Health != nil && f.Health.Timeout != nil, "health timeout")
	add(f.Hooks != nil && f.Hooks.Pre != nil, "pre-deploy hook")
	add(f.Hooks != nil && f.Hooks.Post != nil, "post-deploy hook")
	add(f.Build != nil && f.Build.NoCache != nil, "build cache")
	add(f.Build != nil && f.Build.Pull != nil, "image pull")
	add(f.Timeout != nil, "deploy timeout")
	add(f.Rollback != nil, "auto rollback")
	return out
}
