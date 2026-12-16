// Package envx reads Dockup configuration from the environment.
//
// Every setting is read as DOCKUP_<NAME>. The pre-rename DEPLOYHUB_<NAME>
// spelling is still accepted as a fallback so existing installs, compose files
// and systemd environment files keep working after the upgrade.
package envx

import (
	"os"
	"strings"
)

// Prefixes lists every prefix Dockup reads its own configuration from.
// Builds never inherit variables with these prefixes.
var Prefixes = []string{"DOCKUP_", "DEPLOYHUB_"}

// Get returns DOCKUP_<name>, falling back to DEPLOYHUB_<name>.
func Get(name string) string {
	for _, p := range Prefixes {
		if v := os.Getenv(p + name); v != "" {
			return v
		}
	}
	return ""
}

// Or returns Get(name), or def when unset.
func Or(name, def string) string {
	if v := Get(name); v != "" {
		return v
	}
	return def
}

// Internal reports whether an environment entry ("KEY=VALUE" or "KEY") is
// Dockup's own configuration.
func Internal(kv string) bool {
	k := strings.ToUpper(kv)
	for _, p := range Prefixes {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}

// reservedPrefixes and reservedNames are environment variables that change
// how the shell, the dynamic loader, git, ssh or docker behave. A build
// parameter with one of these names would let whoever triggers a build (an
// operator) run code on the host, so they can never be parameters.
var reservedPrefixes = []string{"LD_", "DYLD_", "GIT_", "SSH_", "DOCKER_", "COMPOSE_", "BUILDKIT_", "BUILDX_"}

var reservedNames = map[string]bool{
	"PATH": true, "HOME": true, "SHELL": true, "IFS": true, "ENV": true, "BASH_ENV": true, "PS4": true,
	"PROMPT_COMMAND": true, "TMPDIR": true, "USER": true, "LOGNAME": true, "PWD": true, "OLDPWD": true,
	"HTTP_PROXY": true, "HTTPS_PROXY": true, "ALL_PROXY": true, "NO_PROXY": true,
	"http_proxy": true, "https_proxy": true, "all_proxy": true, "no_proxy": true,
	"SSL_CERT_FILE": true, "SSL_CERT_DIR": true, "CURL_CA_BUNDLE": true,
}

// Reserved reports whether name may not be used as a build parameter:
// Dockup's own configuration, or a variable that controls the tools a build runs.
func Reserved(name string) bool {
	if Internal(name) || reservedNames[name] {
		return true
	}
	u := strings.ToUpper(name)
	if reservedNames[u] {
		return true
	}
	for _, p := range reservedPrefixes {
		if strings.HasPrefix(u, p) {
			return true
		}
	}
	return false
}

// AllowInsecure reports whether DOCKUP_ALLOW_INSECURE=1 is set: it permits
// plain http:// and git:// repositories, and an agent talking to its hub over
// http://. Anyone on the network path can change unencrypted code or read the
// secrets sent with a job, so this is only for closed networks.
func AllowInsecure() bool { return Get("ALLOW_INSECURE") == "1" }

// PlaintextURL reports whether u uses an unencrypted transport (http:// or git://).
func PlaintextURL(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "git://")
}
