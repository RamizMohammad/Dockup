<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="branding/v2/svg/dockup-logo-on-dark.svg"><img src="branding/v2/svg/dockup-logo.svg" alt="Dockup" height="64"></picture></p>

# Dockup

**Push-to-deploy for Docker Compose.** Minimal, self-hosted CI/CD for **Docker Compose**. One hub with a clean web UI, a tiny agent on every other server (Beszel-style: the agent dials *out*, no inbound ports), and one static binary for both.

Point it at a compose path on a server, or at a git repo (+ `.env` path), and it builds and deploys it with live logs.

## Features

| Jenkins-style capability | In Dockup |
|---|---|
| Jobs | **Projects**: a compose stack on one server, from a path **or** git repo/branch/compose-file |
| Console output | Live streaming logs (SSE), downloadable, secrets masked |
| Build history, retention | Numbered builds, per-project retention, status sparkline |
| Parameterised builds | Declared parameters with defaults/choices, exported as env for compose interpolation |
| GitHub | **GitHub App** in one click: pick repositories instead of pasting tokens, push-to-deploy with no per-repo webhook, Sign in with GitHub |
| Triggers | Manual, **webhook** (GitHub HMAC / GitLab token / `?token=`), **cron**, **SCM polling** (cron + "only if branch changed") |
| Agents / nodes | Remote agents over one outbound connection; auto-reconnect; online status, docker version |
| Credentials | Git tokens / SSH keys, AES-256-GCM at rest, never shown again |
| Pipeline steps | pre-deploy / post-deploy shell commands, health-check gate, `--no-cache`, `--pull`, profiles |
| Rollback | Redeploy any earlier successful git commit |
| Cancel | Kills the whole process group, locally or on a remote agent |
| Notifications | Slack/Discord/any JSON webhook: always / failures / status changes |
| Auth | Local accounts + **OAuth**: GitHub, Google, any OIDC provider (PKCE). Roles: admin / operator / viewer |
| API | Bearer API tokens (`dk_...`) for scripts and CI |
| Audit | Who did what, when |

One build per project runs at a time; others queue. Repeated webhook/schedule triggers coalesce into one pending deploy.

## What's new in v3.7

- **New look: Pulse cards.** Headline cards are coloured by status (green healthy, pink failing now, yellow needs
  attention, indigo info); tables, logs and forms stay calm. Fonts are still self-hosted (Wix Madefor Display added).
- **A failed deploy leads with the way back:** if the failure is still the latest outcome, its page offers
  "Roll back to #N", the last commit that deployed successfully.
- **Stable stack names:** a project's Compose project name is fixed when it is created, so renaming it never orphans
  running containers, and two projects whose names map to the same Compose name on one server are refused.
- **Safer rollbacks:** a pinned deploy or rollback must be the full hash of a commit this project already deployed
  successfully, so an operator cannot ship an arbitrary branch.
- **Tighter sign-in:** invites can be limited to one SSO provider, and sign-in endpoints are protected against login CSRF.
- **No plaintext transports:** `http://` and `git://` repositories and an agent reaching its hub over `http://`
  (other than localhost or a Tailscale address) are refused unless `DOCKUP_ALLOW_INSECURE=1` is set.

## What's new in 0.3.0

- **New name and identity: Dockup** (formerly DeployHub). The logo is Dockhand, a dock worker in a lime hard hat.
  Logo files are in [`branding/v2/`](branding/v2/). The panel now ships self-hosted Inter and JetBrains Mono (no CDN).
- **Guided first run**: after creating the admin, a four-step guide checks the host (Docker, Compose, HTTPS),
  picks a server (or onboards an agent and waits for it to connect), creates the first project (including a
  one-click **sample stack** that publishes no ports) and runs the first deploy live, ending in a celebration
  and next steps. A **Get started checklist** on the dashboard tracks the rest (webhook, team, agents,
  credentials, SSO); reopen the guide from the account menu.
- Configuration is now `DOCKUP_*`; every `DEPLOYHUB_*` name still works. API tokens are `dk_…` and agent tokens
  `dks_…`; existing `dh_…`/`dhs_…` tokens keep working.

### Upgrading from DeployHub

- **.deb**: `sudo apt install ./dockup_0.3.0_amd64.deb` replaces the `deployhub` package, copies
  `/var/lib/deployhub` to `/var/lib/dockup` (the old directory is kept) and keeps reading
  `/etc/deployhub/*.env`. Agents: install the same package, then `systemctl disable --now dockup && systemctl enable --now dockup-agent`.
- **Docker**: rename the service/volume paths in your compose file to `dockup` (or keep the old paths: the data
  format is unchanged). Old `DEPLOYHUB_*` variables are accepted.
- Everyone signs in again once (the session cookie was renamed).

## What's new in 0.2.0

**Web UI**: rebuilt as a dense, keyboard-friendly control plane (dark and light themes):
dashboard with KPIs, 7-day pass rate, agent cards, build queue and live feed; projects grouped by
folder with health, history and split deploy menus; project overview with duration/stability chart,
**stage view** matrix and build history with one-click rollback; live console with folding pipeline
stages, line numbers, timestamps, filter, jump-to-error, follow and wrap; sectioned project editor with
encrypted env table, parameters, cron preview (next runs) and an unsaved-changes bar; server onboarding
with copy-paste install commands that waits for the agent to connect; credentials, users, SSO settings,
audit log with search and CSV export; account page with password change, active sessions and expiring
API tokens; **⌘K / Ctrl-K command palette**.

**Security**: one-time setup code for the first admin; no "first OAuth user becomes admin";
auto sign-up requires an email/domain allow-list; login throttling per IP (rightmost X-Forwarded-For)
and per account with constant-time failures; build-log path traversal fixed; viewers/operators no
longer see hooks, env file paths, notification webhooks, secret parameter defaults or credentials in
repo URLs; builds never inherit `DOCKUP_*` secrets; decrypted env files are deleted after each
build; git tokens are scoped to the repository host; secret parameters and sensitive env values are
masked; password change/reset signs out other sessions; session list and revocation; expiring API
tokens; stricter CSP, COOP/CORP, Permissions-Policy, HSTS on HTTPS, `no-store` API responses;
CSV-injection-safe audit export; IP addresses in the audit log.

**Reliability**: idle hub no longer rewrites `state.json` every 2 s; failed SCM polls no longer pile
up or evict build history; changing a project's repo URL re-points the checkout; standard cron
semantics (day-of-month OR day-of-week, `7` = Sunday, `@daily` etc.); agents report running builds,
get a 3-minute reconnect grace and lost builds are detected; failure reasons show the command's last
output line; consistent ports (Docker: 8100, .deb: 8080, change with DOCKUP_ADDR).

## Install

### Docker (hub)

```bash
docker compose pull                 # ramizmohammad/dockup from Docker Hub
docker compose up -d                # http://localhost:8100
docker logs dockup               # shows the one-time setup code for the first admin
```

Edit `docker-compose.yml` first: the data dir and stacks dir are bind-mounted at the **same path** inside and outside the container (required, because compose resolves relative bind mounts on the host).

### apt / .deb (Debian, Ubuntu; amd64 + arm64)

```bash
sudo apt install ./dockup_0.3.0_amd64.deb     # starts the hub on :8080 and prints the setup code
```

Host your own apt repo from the built packages (see `scripts/make-apt-repo.sh`), then clients do:

```bash
echo 'deb [trusted=yes] https://YOUR-HOST/apt ./' | sudo tee /etc/apt/sources.list.d/dockup.list
sudo apt update && sudo apt install dockup
```

Sign it for production: `GPG_KEY=<id> scripts/make-apt-repo.sh`, publish `dockup.gpg`, and use `[signed-by=/usr/share/keyrings/dockup.gpg]`.

Config: `/etc/dockup/dockup.env`. Logs: `journalctl -u dockup`.

### Add another server

In the UI: **Servers → Add server** shows a ready-to-paste command containing the token. Either:

```bash
# docker
DOCKUP_HUB=https://deploy.example.com DOCKUP_TOKEN=dks_xxx docker compose -f docker-compose.agent.yml up -d

# apt
sudo apt install ./dockup_0.3.0_amd64.deb
sudoedit /etc/dockup/agent.env           # DOCKUP_HUB and DOCKUP_TOKEN
sudo systemctl disable --now dockup      # optional: this machine is only an agent
sudo systemctl enable --now dockup-agent
```

### From source

```bash
go build -o dockup ./cmd/dockup      # Go 1.24+, zero third-party dependencies
./dockup serve
```

## GitHub App

The easiest way to deploy from GitHub. In **System Settings → GitHub App**, click **Create GitHub App**
(optionally under an organization), confirm on GitHub, then install the app on the repositories you deploy.
After that, new projects offer **GitHub App** as the source: choose the account and repository, done.

- **Your own app, your own keys.** Dockup uses GitHub's
  [manifest flow](https://docs.github.com/apps/sharing-github-apps/registering-a-github-app-from-a-manifest):
  GitHub creates a private app owned by you and returns its private key, webhook secret and OAuth client to
  this hub only. They are encrypted with the instance key in `state.json` and never leave the hub. No
  credentials are compiled into Dockup.
- **Short-lived tokens.** Each build mints a token that is valid for one hour, read-only, and limited to the
  one repository it deploys. Agents receive only that token, never the app key.
- **Push-to-deploy.** The app's webhook (`<DOCKUP_URL>/hooks/github`, signed) deploys every project that
  builds the pushed repository and branch.
- **Sign in with GitHub** is enabled through the app; no `DOCKUP_GITHUB_CLIENT_ID` needed.
  (If you set those variables, they are used for sign-in instead.)
- Needs a public HTTPS address: set `DOCKUP_URL=https://…` before creating the app, since GitHub sends
  webhooks and sign-in callbacks there.
- Disconnecting forgets the app in Dockup. Delete it on GitHub too (*Settings → Developer settings → GitHub Apps*).

## OAuth / SSO

Set variables on the hub and restart. Register `<DOCKUP_URL>/auth/<provider>/callback` with the provider.

```
DOCKUP_URL=https://deploy.example.com
DOCKUP_GITHUB_CLIENT_ID / _SECRET
DOCKUP_GOOGLE_CLIENT_ID / _SECRET
DOCKUP_OIDC_ISSUER / _CLIENT_ID / _CLIENT_SECRET / _NAME     # Keycloak, Authentik, Okta, Entra, ...
```

First admin, one of:
- open the UI and use the **one-time setup code** (printed in the hub log and stored in `<data>/setup-code`), or
- `DOCKUP_ADMIN_USER` + `DOCKUP_ADMIN_PASSWORD`, or
- `DOCKUP_ADMIN_EMAIL=you@example.com` to invite an SSO admin (binds on first sign-in with that verified email).
  Add `DOCKUP_ADMIN_PROVIDER=github|google|oidc` so only that provider can claim it; invites made in the UI can be limited the same way.

Who may sign in afterwards:
1. An admin **invites an email** (Users page). That person's verified provider email binds on first login.
2. Or enable **auto sign-up** in Settings, limited to an allow-list of emails/domains (`@example.com`), with role viewer/operator.

Unverified provider emails are never trusted for binding.

## Using it

- **Path mode**: absolute directory (or file) on the target server, e.g. `/opt/stacks/blog`. `.env` path is optional (absolute or relative to the compose file).
- **Git mode**: repo URL + branch (+ optional compose file path). Private repos: use the GitHub App, or add a credential (tokens are only ever sent to `https://` URLs). The checkout lives in the server's data dir (`<data dir>/checkouts/<project>`) unless you set **Checkout folder** to an absolute path of your own, e.g. `/srv/apps/blog`. That folder must be new or empty (Dockup will not take over a clone it did not make), must not overlap another project's folder on the same server, and, when Dockup runs in Docker, must be mounted at the same path inside the container.
- **Required files**: server files a stack needs that are not in the repository (a service-account `.json`, a TLS `.pem`, a license key). Give the absolute path on the server and the path your compose file uses for it, relative to the compose file (default: the file name). Dockup copies the file there before every deploy and keeps it for the containers, so an existing mount such as `- ./conf/firebase.json:/code/conf/firebase.json:ro` works unchanged with the destination `conf/firebase.json`; no variable is needed. Dockup never overwrites a file it did not place, and removes copies you drop from the settings.
- **Inline env**: key/values stored encrypted, passed as an extra `--env-file`.
- **Webhook**: the project's *Webhook & API* tab shows the URL and secret. GitHub/Gitea: content type JSON, secret = shown secret (HMAC verified). GitLab: secret token. Only pushes to the project's branch trigger.
- **API**: `curl -X POST -H "Authorization: Bearer dk_..." -H 'Content-Type: application/json' -d '{"action":"deploy"}' https://hub/api/projects/<id>/builds`

## Security notes

- The hub/agent drive the host Docker daemon: treat access to Dockup as root on those machines.
- Put TLS in front (Caddy/nginx/Traefik) and set `DOCKUP_URL` + `DOCKUP_TRUST_PROXY=1`.
- Back up the data dir **including `secret.key`** (or set `DOCKUP_SECRET_KEY`); without it stored credentials and the GitHub App key cannot be decrypted. A damaged `secret.key` stops the hub instead of being replaced.
- Secret build parameters are encrypted in the build record and shown as `****` to everyone; parameter names that steer the shell, loader, git, ssh or docker (`PATH`, `LD_*`, `GIT_*`, `DOCKER_*`, …) are refused.
- Sessions are HttpOnly + SameSite=Lax cookies; mutating requests need an `X-Dockup` header (CSRF); login is rate limited per IP, and an account locks per source address (with a higher ceiling across all addresses), so nobody can lock the admin out from elsewhere; passwords use PBKDF2-SHA256 (210k iterations, 10+ characters).
- Builds run with a cleaned environment: `DOCKUP_*` variables (secret key, OAuth secrets, agent token) are never passed to compose, hooks or git.
- Only admins see hook commands, env file paths, notification URLs and webhook secrets.
- Code is only fetched over `https://` or SSH, and agents only talk to their hub over HTTPS (or localhost / Tailscale): jobs carry git tokens, SSH keys and env files. `DOCKUP_ALLOW_INSECURE=1` lifts this on a closed network.
- Rollbacks and pinned deploys only accept commits the project already deployed successfully.
- Sign-in, sign-out and first-run setup need the `X-Dockup` header too, so another site cannot sign you in to its own account or sign you out.
- The hub logs a warning at start-up when `DOCKUP_URL` is unset or plain `http://`.
- A GitHub App project must use the installation on the repository's own account; unsigned GitHub deliveries are refused before the body is read.
- Build logs also mask URL-encoded and base64 forms of secret values.
- Pre/post commands and compose files run with full privileges by design, so only admins can edit projects.

## Layout

```
cmd/dockup     entrypoint + embedded web UI
internal/hub      HTTP API, auth, OAuth, queue, scheduler, agent link
internal/agent    remote worker
internal/runner   git + docker compose execution (shared by hub-local and agents)
internal/store    JSON state, encrypted secrets
internal/cron     5-field cron
packaging/ scripts/ Dockerfile docker-compose*.yml
```

State is one JSON file plus per-build log files: ideal for tens of servers and thousands of builds. A SQL backend is the natural next step beyond that.
