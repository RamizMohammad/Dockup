# Changelog

Release notes for each version are in [release-notes/](release-notes/), starting with [1.1](release-notes/v1.1.md). The sections below are the history that used to live in the main README.

## What's new in v3.7 (shipped in 1.1)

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
  Logo files are in [`branding/v2/`](../branding/v2/). The panel now ships self-hosted Inter and JetBrains Mono (no CDN).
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

[Back to the docs](README.md)
