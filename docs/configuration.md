# Configuration

The hub and the agent are configured with environment variables. In Docker, set them under `environment:` in
[`docker-compose.yml`](../docker-compose.yml) (or `env_file:`). With the `.deb` package, edit
`/etc/dockup/dockup.env` for the hub or `/etc/dockup/agent.env` for an agent, then restart the service.

Names from the earlier DeployHub releases (`DEPLOYHUB_*`) are still accepted.

## Hub and agent

| Variable | Default | Description |
|---|---|---|
| `DOCKUP_ADDR` | `:8100` (Docker), `:8080` (.deb) | Listen address |
| `DOCKUP_DATA` | `/var/lib/dockup` | State, logs, checkouts and the encryption key |
| `DOCKUP_URL` | from request | Public URL. Needed for the GitHub App, SSO callbacks and notification links |
| `DOCKUP_TRUST_PROXY` | off | `1` when behind a TLS reverse proxy that sets `X-Forwarded-*` |
| `DOCKUP_SECRET_KEY` | generated | Derive the encryption key from this value instead of `secret.key` |
| `DOCKUP_ALLOW_INSECURE` | off | `1` allows `http://` / `git://` repositories and agents reaching the hub over plain `http://` (closed networks only) |
| `DOCKUP_HOST_ROOT` | `/host` (Docker image) | Where the host filesystem is mounted read-only, so env files anywhere on the server can be read |
| `DOCKUP_ADMIN_USER` / `DOCKUP_ADMIN_PASSWORD` | – | Create the first admin from config instead of the setup code |
| `DOCKUP_ADMIN_EMAIL` | – | Invite an SSO admin (binds on first sign-in with this verified email) |
| `DOCKUP_ADMIN_PROVIDER` | – | `github`, `google` or `oidc`: only this provider can claim the `DOCKUP_ADMIN_EMAIL` invite |
| `DOCKUP_GITHUB_CLIENT_ID` / `_SECRET` | – | Sign in with GitHub through a classic OAuth app (not needed with the [GitHub App](github-app.md)) |
| `DOCKUP_GOOGLE_CLIENT_ID` / `_SECRET` | – | Sign in with Google |
| `DOCKUP_OIDC_ISSUER` / `_CLIENT_ID` / `_CLIENT_SECRET` / `_NAME` | – | Any OIDC provider (Keycloak, Authentik, Okta, Entra…) |
| `DOCKUP_IDLE_ADMIN` / `_OPERATOR` / `_VIEWER` | `60` / `30` / `15` | Minutes without activity before a session of that role is signed out |
| `DOCKUP_RESET_2FA` | – | A login or email: that account's authenticator app and passkeys are removed when the hub starts. Remove it again after use |
| `DOCKUP_DEV_MODE` | off | `1` on your own machine only: a password reset skips the authenticator code. Admins get a popup when the hub is opened at a real address with it on |
| `DOCKUP_HUB` / `DOCKUP_TOKEN` | – | Agent mode: hub URL and server token |

## Compose file variables

These are read by `docker-compose.yml` itself, from a `.env` file next to it:

| Variable | Default | Description |
|---|---|---|
| `DOCKUP_DATA_DIR` | `/var/lib/dockup` | Data directory, mounted at the same path inside the container |
| `DOCKUP_STACKS_DIR` | `/opt/stacks` | Your compose projects (path mode), mounted at the same path inside the container |
| `DOCKUP_HOST_FS` | `/` | Part of the host mounted read-only under `/host`. Docker Desktop: `/Users` |

Docker Desktop (macOS/Windows) only shares folders such as `/Users`, so put both directories under your home
directory there, for example `DOCKUP_DATA_DIR=/Users/you/dockup/data` and `DOCKUP_STACKS_DIR=/Users/you/dockup/stacks`.

## Alerts

Alert keys are saved once on the **Credentials** page, as many as you need of each kind, each with a name and a
**Send test** button. Then, per project under **Retention & Alerts**, pick a service, choose one or more of its saved
credentials from the dropdown, pick the events (success, failed, health, recovered, cancelled, and server or service down and back online for
[offline alerts](offline-alerts.md)) and press
**Send test**. A credential used by a project cannot be deleted. Keys typed into project alerts before this change
are moved into credentials when the hub starts; channels with the same keys share one credential.

- **Telegram**: bot token and one or more chat IDs.
- **Discord**: one or more webhook URLs.
- **Slack**: incoming webhook URLs, or a bot token with one or more channels.
- **Email**: an app password with a provider preset (Gmail, Outlook, Office 365, Yahoo, Zoho, iCloud), or your own
  SMTP host, port and security (STARTTLS, TLS or none).
- **Generic JSON webhooks**: any other service that takes a JSON POST.

Each channel gets a message in its own format (Telegram HTML, a Discord embed and a Slack message coloured by
status, an HTML email with a plain-text part): the outcome, project, server, branch, commit with its subject and
author, who triggered it, how long it took, the commits since the previous deploy and, for a failure, the reason.
Commits link to GitHub, GitLab or Bitbucket, and the message links to the build when `DOCKUP_URL` is set.
Generic JSON webhooks keep their original fields and add `event`, `title`, `summary`, `server`, `branch`, `subject`,
`author`, `durationSeconds` and `changes`.

Keys are encrypted with the instance key and never sent back to the browser. Failed deliveries are written to the
hub log. The same section sets how many builds to keep (50 by default).

See also [Sign-in: OAuth / SSO](authentication.md) and [Security](security.md).

[Back to the docs](README.md)
