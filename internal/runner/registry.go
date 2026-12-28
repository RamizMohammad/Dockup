package runner

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/RamizMohammad/dockup/internal/envx"
)

// RegistryAuth is a registry login a deploy pulls with. Host is the name
// the docker client files it under (https://index.docker.io/v1/ for Docker
// Hub). ECR passwords are minted by the hub and last 12 hours.
type RegistryAuth struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// maskLogins hides registry passwords and hook secrets in the console.
func maskLogins(j Job, m *masker) {
	for _, r := range j.Registries {
		m.add(r.Password)
		m.add(r.Username + ":" + r.Password) // and its base64 form, the auth value
	}
	for _, v := range j.HookEnv {
		m.add(v)
	}
}

// dockerConfig gives the run its own docker client folder: the server's
// config with the job's registry logins added. Compose, builds and hooks
// pull with it through DOCKER_CONFIG, and nothing is written to the
// server's own ~/.docker. The folder is removed when the run ends.
func dockerConfig(j Job, env []string, m *masker) (string, func(), error) {
	noop := func() {}
	if len(j.Registries) == 0 {
		return "", noop, nil
	}
	src := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "DOCKER_CONFIG="); ok {
			src = v
		}
	}
	if src == "" {
		if home, err := os.UserHomeDir(); err == nil {
			src = filepath.Join(home, ".docker")
		}
	}
	cfg := map[string]json.RawMessage{}
	if src != "" {
		if raw, err := os.ReadFile(filepath.Join(src, "config.json")); err == nil {
			json.Unmarshal(raw, &cfg)
		}
	}
	auths := map[string]json.RawMessage{}
	if raw, ok := cfg["auths"]; ok {
		json.Unmarshal(raw, &auths)
	}
	helpers := map[string]string{}
	if raw, ok := cfg["credHelpers"]; ok {
		json.Unmarshal(raw, &helpers)
	}
	var hosts []string
	for _, r := range j.Registries {
		a, _ := json.Marshal(map[string]string{"auth": base64.StdEncoding.EncodeToString([]byte(r.Username + ":" + r.Password))})
		auths[r.Host] = a
		delete(helpers, r.Host) // a helper for the host would win over the login
		hosts = append(hosts, strings.TrimSuffix(strings.TrimPrefix(r.Host, "https://index."), "/v1/"))
	}
	cfg["auths"], _ = json.Marshal(auths)
	if len(helpers) > 0 {
		cfg["credHelpers"], _ = json.Marshal(helpers)
	} else {
		delete(cfg, "credHelpers")
	}
	if raw, ok := cfg["credsStore"]; ok {
		var s string
		json.Unmarshal(raw, &s)
		if s != "" {
			// with a store set, the client would look every login up there
			m.log("==> the server's docker credential store (" + s + ") is not used in this run: other private registries need a Dockup registry credential too")
		}
		delete(cfg, "credsStore")
	}
	dir, err := os.MkdirTemp("", "dockup-docker-")
	if err != nil {
		return "", noop, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	out, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "config.json"), out, 0o600); err != nil {
		cleanup()
		return "", noop, err
	}
	// compose and buildx are plugins the client finds in its config folder
	if src != "" {
		if fi, err := os.Stat(filepath.Join(src, "cli-plugins")); err == nil && fi.IsDir() {
			os.Symlink(filepath.Join(src, "cli-plugins"), filepath.Join(dir, "cli-plugins"))
		}
		if fi, err := os.Stat(filepath.Join(src, "buildx")); err == nil && fi.IsDir() {
			os.Symlink(filepath.Join(src, "buildx"), filepath.Join(dir, "buildx"))
		}
	}
	m.log("==> registry login: " + strings.Join(hosts, ", "))
	return dir, cleanup, nil
}

var hookName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// hookEnv is env with the job's hook secrets added, for the pre- and
// post-deploy commands only.
func hookEnv(env []string, j Job) []string {
	if len(j.HookEnv) == 0 {
		return env
	}
	out := append([]string{}, env...)
	for k, v := range j.HookEnv {
		if !hookName.MatchString(k) || envx.Reserved(k) {
			continue
		}
		out = append(out, k+"="+v)
	}
	return out
}
