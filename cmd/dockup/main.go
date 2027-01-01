package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/RamizMohammad/dockup/internal/agent"
	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/hub"
	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/selfupdate"
)

var version = "dev"

//go:embed all:web
var webFS embed.FS

func usage() {
	fmt.Fprintf(os.Stderr, `dockup %s - minimal CI/CD for Docker Compose

usage:
  dockup serve     run the hub (web UI + API)
  dockup agent     run a remote agent that connects to a hub
  dockup version
  dockup backup  [--out FILE] [--no-history] [--logs] [--no-files] [--passphrase-file F]
                   encrypted backup of the hub's data folder (works while it runs)
  dockup backup --plain DIR   copy the data folder as it is, unencrypted
  dockup restore FILE [--passphrase-file F] [--force]
                   restore a backup into the data folder; stop the hub first
  dockup agent set-hub URL    point this agent at another hub (saved in its data folder)
  (dockup upgrade-container and dockup run-job are used internally: to update
   an agent, and to run a job in a helper that mounts the project's folder)

hub environment:
  DOCKUP_ADDR=:8080           listen address
  DOCKUP_DATA=/var/lib/dockup
  DOCKUP_URL=https://deploy.example.com   public URL (OAuth callbacks)
  DOCKUP_TRUST_PROXY=1        trust X-Forwarded-* from a reverse proxy
  DOCKUP_ADMIN_USER / DOCKUP_ADMIN_PASSWORD   bootstrap first admin
  DOCKUP_ADMIN_EMAIL          invite this email as admin (binds on first OAuth sign-in)
  DOCKUP_ADMIN_PROVIDER       only let this provider claim it: github | google | oidc
  (otherwise the first admin is created in the browser with the one-time
   setup code printed to the log and written to <data>/setup-code)
  DOCKUP_SECRET_KEY           key for encrypting stored secrets
  DOCKUP_IDLE_ADMIN / _OPERATOR / _VIEWER   minutes without activity before
                              sign-out (default 60 / 30 / 15)
  DOCKUP_RESET_2FA=<login>    remove that account's authenticator app and
                              passkeys at start (lost phone, no other admin)
  DOCKUP_DEV_MODE=1           hub on your own machine: a password reset skips
                              the authenticator code (admins are warned when
                              the hub is reached at a real address)
  DOCKUP_GITHUB_CLIENT_ID / _SECRET   (or connect a GitHub App in System Settings)
  DOCKUP_GOOGLE_CLIENT_ID / _SECRET
  DOCKUP_OIDC_ISSUER / _CLIENT_ID / _CLIENT_SECRET / _NAME

(DEPLOYHUB_* names from before the rename are still accepted.)

agent environment:
  DOCKUP_HUB=https://deploy.example.com
  DOCKUP_TOKEN=dks_...        from Servers page
  DOCKUP_DATA=/var/lib/dockup-agent

both:
  DOCKUP_ALLOW_INSECURE=1     allow plain http:// / git:// repositories and an
                              agent reaching its hub over http:// (closed networks only)
`, version)
}

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "version", "--version", "-v":
		fmt.Println(version)
	case "serve", "hub":
		sub, err := fs.Sub(webFS, "web")
		if err != nil {
			log.Fatal(err)
		}
		h, err := hub.New(hub.Config{
			Addr:          envx.Or("ADDR", ":8080"),
			DataDir:       envx.Or("DATA", "./data"),
			PublicURL:     envx.Get("URL"),
			Version:       version,
			AdminUser:     envx.Get("ADMIN_USER"),
			AdminPass:     envx.Get("ADMIN_PASSWORD"),
			AdminEmail:    envx.Get("ADMIN_EMAIL"),
			AdminProvider: envx.Get("ADMIN_PROVIDER"),
			OAuth:         hub.OAuthFromEnv(),
			TrustProxy:    envx.Get("TRUST_PROXY") == "1",
			WebFS:         sub,
			Idle: map[string]time.Duration{"admin": minutes("IDLE_ADMIN"), "operator": minutes("IDLE_OPERATOR"),
				"viewer": minutes("IDLE_VIEWER")},
			ResetMFA: envx.Get("RESET_2FA"),
			DevMode:  envx.Get("DEV_MODE") == "1",
		})
		if err != nil {
			log.Fatal(err)
		}
		if err := h.Run(ctx); err != nil {
			log.Fatal(err)
		}
	case "agent":
		dataDir := envx.Or("DATA", "./agent-data")
		if len(os.Args) > 2 && os.Args[2] == "set-hub" {
			if len(os.Args) != 4 {
				log.Fatal("usage: dockup agent set-hub URL")
			}
			if err := agent.SetHub(dataDir, os.Args[3]); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("This agent now connects to %s (saved in %s). Restart it: docker restart dockup-agent\n", os.Args[3], dataDir)
			return
		}
		hubURL, tok := envx.Get("HUB"), envx.Get("TOKEN")
		if saved := agent.SavedHub(dataDir); saved != "" && saved != hubURL {
			log.Printf("agent: using the hub address saved in %s (%s) instead of DOCKUP_HUB", dataDir, saved)
			hubURL = saved
		}
		if hubURL == "" || tok == "" {
			log.Fatal("DOCKUP_HUB and DOCKUP_TOKEN are required")
		}
		u, err := url.Parse(hubURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			log.Fatal("DOCKUP_HUB must be an http:// or https:// URL")
		}
		// jobs carry git tokens, SSH keys and decrypted env files
		if u.Scheme == "http" && !loopback(u.Hostname()) && !envx.AllowInsecure() {
			log.Fatal("DOCKUP_HUB uses plain http://: the agent token and every job's secrets would cross the network unencrypted. " +
				"Put the hub behind HTTPS, or set DOCKUP_ALLOW_INSECURE=1 on a closed network.")
		}
		a := &agent.Agent{Hub: hubURL, Token: tok, DataDir: dataDir, Version: version}
		a.Run(ctx)
	case "backup":
		if err := cmdBackup(ctx, os.Args[2:]); err != nil {
			log.Fatal(err)
		}
	case "restore":
		if err := cmdRestore(ctx, os.Args[2:]); err != nil {
			log.Fatal(err)
		}
	case "put-files":
		// runs in the short-lived helper container that writes server files back
		if err := runner.ServePutFiles(os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
	case "run-job":
		// runs in the short-lived helper container that mounts a job's folder
		if len(os.Args) != 3 {
			usage()
			os.Exit(2)
		}
		if err := runner.ServeHelper(ctx, os.Args[2], os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
	case "upgrade-container":
		// runs in the short-lived helper container an agent starts to update itself
		if len(os.Args) != 4 {
			usage()
			os.Exit(2)
		}
		uctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := selfupdate.Recreate(uctx, os.Args[2], os.Args[3]); err != nil {
			log.Printf("update failed: %v", err)
			cancel()
			os.Exit(1)
		}
		log.Printf("agent container now runs %s", os.Args[3])
	default:
		usage()
		os.Exit(2)
	}
}

// minutes reads DOCKUP_<name> as a number of minutes (0 when unset or bad).
func minutes(name string) time.Duration {
	n, err := strconv.Atoi(envx.Get(name))
	if err != nil || n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Minute
}

// loopback reports whether host is this machine or a Tailscale address, where
// plain http:// never crosses the network unencrypted.
func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	// 100.64.0.0/10 is where Tailscale puts its (WireGuard-encrypted) nodes
	_, tailnet, _ := net.ParseCIDR("100.64.0.0/10")
	return ip.IsLoopback() || tailnet.Contains(ip)
}
