# Sign-in: OAuth / SSO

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

[Back to the docs](README.md)

## Passkeys and authenticator apps

Every account can add both from **Account & Security**.

- **Passkeys** sign in on their own: the person picks a passkey and confirms with a fingerprint, face or device PIN.
  No password and no code. Passkeys need the hub on `https://` (or `http://localhost`) and a domain name, not an IP
  address: set `DOCKUP_URL=https://your.domain`. A passkey only works at the address it was made for, so changing
  the domain means adding passkeys again. Removing a passkey signs out the sessions it started. The sign-in page also
  offers passkeys in the username field's suggestions where the browser supports it.
- **Installed app**: Dockup installed with Chrome's **Install** or Safari's **Add to Dock** only sees the passkeys
  that browser and Chrome profile keep, at the address it was installed from. If that address is not the one in
  `DOCKUP_URL` (an IP, another domain, `www.`), the sign-in page says so: install the app again from `DOCKUP_URL`. A passkey saved in Chrome (Google Password Manager) is not offered to a Safari Dock app, and one
  in iCloud Keychain may not be offered to Chrome unless Chrome is allowed to use iCloud Keychain. Install from the
  browser that holds your passkey, or sign in with your password in the app once and add a passkey there.
- **Authenticator app** (TOTP: Google Authenticator, Microsoft Authenticator, 1Password, Authy…): after a password,
  GitHub, Google or OIDC sign-in, Dockup asks for the 6-digit code. Setup shows a QR code and the key, and turns on
  only once a code from the app matches. It gives 10 one-time recovery codes. The secret is sealed with the
  instance key like other credentials; recovery codes are stored only as hashes. Code attempts are rate limited.
- **Lost phone or key:** use a recovery code, or an admin opens **Users & Roles → Reset 2-step** to turn off the app
  or remove passkeys. If the only admin is locked out, start the hub once with `DOCKUP_RESET_2FA=<login>`.

## Session length

Sessions end after a stretch without activity, by role: **admins 1 hour, operators 30 minutes, viewers 15 minutes**
(change with `DOCKUP_IDLE_ADMIN` / `_OPERATOR` / `_VIEWER`). Activity is what the person does: clicks, taps, key
presses and changes. Pages refreshing themselves do not count, so an open tab nobody touches still times out. Two
minutes before the end the page warns, with **Stay signed in**. API tokens are not affected.

## Server and project access

On **Users & Roles → Access**, an admin gives each person either:

- **All projects**, with one role on every project (admin, operator or viewer). This is the default, and every
  account from before this feature stays on it.
- **Selected servers and projects**, with a role on each one. A server role covers every project on that server,
  including projects added there later. A project role covers one project. Someone can be operator on a whole
  server, admin of one project there, and viewer of a project on another server. Where a server role and a project
  role both apply, the higher one counts.

A person on selected servers and projects sees only those projects everywhere: dashboard, Projects page, builds, logs, live
log streams and the API (their API tokens carry the same limit). Other projects answer "not found". They see only
the servers they were given and the servers their projects run on, and never the hub-wide pages: users, settings, credentials, audit log, backup
and move, new projects, sections and "Redeploy all".

An admin of a selected project can change that project, but only within what their projects already use: the same
servers (and the servers they were given), saved credentials and GitHub App installation. A hub admin moves a project to another server or adds a new
credential. A project admin can still change the project's commands, so they can run commands on its server.

Admins of a project also approve its deploys when it requires approval: see [Production approvals](approvals.md).

The session idle time follows the highest role the person has on any project. Backups carry project access with
the rest of the accounts.
