package runner

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// Config is what a deploy ran with: the compose file and the environment
// Dockup gave it. The hub keeps one per deploy to show what changed between
// two deploys. Values whose key looks secret (and long values) are never
// sent: they are replaced by a keyed fingerprint, which changes when the
// value changes but cannot be turned back into it.
type Config struct {
	File     string   `json:"file"`          // compose file, relative to the checkout or folder
	Compose  string   `json:"compose"`       // its text, up to MaxConfigCompose bytes
	Cut      bool     `json:"cut,omitempty"` // the compose file was longer
	Env      []EnvVar `json:"env,omitempty"` // sorted by key
	Profiles []string `json:"profiles,omitempty"`
}

// EnvVar is one variable of a deploy's environment.
type EnvVar struct {
	Key    string `json:"k"`
	Value  string `json:"v,omitempty"` // the value, or its fingerprint when Masked
	Masked bool   `json:"m,omitempty"`
	From   string `json:"f,omitempty"` // file (server env file), inline (encrypted variables) or param
}

// Limits on what one snapshot carries.
const (
	MaxConfigCompose = 128 << 10
	maxConfigVars    = 500
	maxConfigValue   = 300
)

// snapshot records the compose file and env of a deploy. It returns nil
// when the hub did not ask for one (an older hub) or for other actions.
func snapshot(j Job, dir, full, envPath string) *Config {
	if j.ConfigKey == "" || (j.Action != "deploy" && j.Action != "rollback") {
		return nil
	}
	c := &Config{File: filepath.Base(full)}
	if rel, err := filepath.Rel(dir, full); err == nil && !strings.HasPrefix(rel, "..") {
		c.File = filepath.ToSlash(rel)
	}
	if raw, err := os.ReadFile(full); err == nil {
		if len(raw) > MaxConfigCompose {
			raw, c.Cut = raw[:MaxConfigCompose], true
		}
		c.Compose = strings.ToValidUTF8(string(raw), "?")
	}
	for _, p := range j.Profiles {
		if p = strings.TrimSpace(p); p != "" {
			c.Profiles = append(c.Profiles, p)
		}
	}
	vars := map[string]EnvVar{}
	add := func(k, v, from string, secret bool) {
		if k == "" || len(vars) >= maxConfigVars && vars[k].Key == "" {
			return
		}
		e := EnvVar{Key: k, From: from}
		if secret || secretKey.MatchString(k) || len(v) >= 12 {
			e.Masked, e.Value = true, fingerprint(j.ConfigKey, k, v)
		} else {
			e.Value = v
		}
		if len(e.Value) > maxConfigValue {
			e.Value = e.Value[:maxConfigValue]
		}
		vars[k] = e
	}
	if envPath != "" {
		if raw, err := os.ReadFile(envPath); err == nil {
			for _, kv := range ParseEnv(string(raw)) {
				add(kv[0], kv[1], "file", false)
			}
		}
	}
	for _, kv := range ParseEnv(j.EnvInline) {
		add(kv[0], kv[1], "inline", false)
	}
	for k, v := range j.Params {
		if !envx.Reserved(k) {
			add(k, v, "param", slices.Contains(j.SecretParams, k))
		}
	}
	for _, e := range vars {
		c.Env = append(c.Env, e)
	}
	slices.SortFunc(c.Env, func(a, b EnvVar) int { return strings.Compare(a.Key, b.Key) })
	return c
}

// fingerprint is a short keyed hash of a secret value. The key comes from
// the hub, so a fingerprint cannot be checked against guesses without it.
func fingerprint(key, k, v string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(k + "\x00" + v))
	return hex.EncodeToString(m.Sum(nil))[:16]
}

// ParseEnv reads KEY=VALUE lines as compose does for env files: blank lines
// and # comments are skipped, "export " is allowed and matching outer quotes
// are removed. Later lines win when a key repeats.
func ParseEnv(s string) [][2]string {
	var out [][2]string
	seen := map[string]int{}
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimSuffix(l, "\r"))
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		i := strings.Index(l, "=")
		if i <= 0 {
			continue
		}
		k := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l[:i]), "export "))
		v := strings.TrimSpace(l[i+1:])
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		} else if j := strings.Index(v, " #"); j >= 0 {
			v = strings.TrimSpace(v[:j]) // an unquoted value ends at a comment
		}
		if k == "" || strings.ContainsAny(k, " \t") {
			continue
		}
		if n, ok := seen[k]; ok {
			out[n][1] = v
			continue
		}
		seen[k] = len(out)
		out = append(out, [2]string{k, v})
	}
	return out
}
