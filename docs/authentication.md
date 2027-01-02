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

Every account can add both from **Account & Security**. That page opens with four tiles (authenticator app, passkeys,
reset messages, active sessions), then your profile and ways to sign in, password and reset messages side by side,
authenticator app and passkeys side by side, your sessions (this browser marked, with how each signed in) and API tokens.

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
- **Lost phone or key:** use a recovery code, or an admin opens the person's **⋯** menu on **Users & Roles → Reset 2-step sign-in** to turn off the app
  or remove passkeys. If the only admin is locked out, start the hub once with `DOCKUP_RESET_2FA=<login>`.

## Forgot password

**Forgot password?** on the sign-in page makes a one-time reset code for an account that signs in with a password,
and the same panel then asks for it. The panel answers the same way whether or not the account exists, and shows
how Dockup tries to get the code to you:

1. **Authenticator app.** If the account has one, its current 6-digit code (or a recovery code) can be typed in
   place of the reset code, with no need to read the server. When the reset code is used instead, the panel asks
   for the app's code as well, so the reset code alone is not enough (`DOCKUP_DEV_MODE=1` skips that, see below).
2. **Your own reset channel.** Under **Account & Security → Password reset messages** each person can choose their
   private chat with a saved Telegram bot, or their own email address through a saved email credential. Setting it
   needs the current password. Telegram group and channel IDs (starting with `-`) are refused, and the code never
   goes to a project's alert channels or to a credential's usual recipients, because those are often shared.
3. **The hub log**, when there is no reset channel or sending fails: `docker logs dockup`.
4. **A file on the server, always:** `<data dir>/password-reset/<account id>.txt`. The folder is mode `0700` and the
   file `0600`, so only the hub's own user (root in the container) and people with root on the server can read it.
   Read it with `docker exec dockup sh -c 'cat /var/lib/dockup/password-reset/*.txt'` or, on the server,
   `sudo sh -c 'cat /var/lib/dockup/password-reset/*.txt'`. The panel shows the first command with your data path.

Type the code (like `K7QM-2XPA-9RTD`), or the authenticator code, in the panel. Once it matches, the panel asks for
the new password (and, after a reset code, the authenticator code if the account has one) within 10 minutes.

The trade-off: with an authenticator app, the phone alone can reset the password, just as the password alone used to
sign in without one. That is the same proof the sign-in asks for as its second step, and each code works once.

How the code is protected:

- It works **once, for 15 minutes, and only for the account it was made for**. Asking again replaces it, and at most
  3 codes per account are made per 15 minutes. Only its SHA-256 is kept, in memory, so a restart ends every open
  code (and removes the files).
- It has about 59 random bits, and guessing is cut off after 10 wrong codes per account and 20 per address in
  15 minutes. Wrong authenticator codes in the panel count on their own, so a stranger cannot lock the account's
  normal 2-step sign-in from there. An authenticator code is accepted once, as at sign-in.
- Five wrong authenticator codes end the reset code. Requests and codes are rate limited per address and account.
- No link is involved, so no address has to be trusted and `DOCKUP_URL` is not needed.
- A reset signs out **every session** of the account, lifts the sign-in lockout, is written to the audit log, is
  sent to every other admin's own reset channel, and shows as a notice to admins the next time they open Dockup.

Accounts that sign in only with SSO have no Dockup password to reset. A passkey is the quicker way back in, if the
account has one.

## Dev mode

`DOCKUP_DEV_MODE=1` is for a hub on your own machine: a password reset does not ask for the authenticator code. When
an admin opens the hub at an address that is not `localhost` while dev mode is on, a popup asks them to remove the
variable from the compose file and recreate the container, and the hub log warns at start when `DOCKUP_URL` is a
real address. Leave it unset on a server.

## 2-step reminders

Admins and operators without an authenticator app or a passkey see a popup after signing in that explains what a
password alone puts at risk. **Remind me tomorrow** hides it for a day; it comes back every day until they add one.
On **Users & Roles** the **2-step sign-in** tile counts who has it, a line at the top lists anyone without it, and their row says "No 2-step" in red.

## Session length

Sessions end after a stretch without activity, by role: **admins 1 hour, operators 30 minutes, viewers 15 minutes**
(change with `DOCKUP_IDLE_ADMIN` / `_OPERATOR` / `_VIEWER`). Activity is what the person does: clicks, taps, key
presses and changes. Pages refreshing themselves do not count, so an open tab nobody touches still times out. Two
minutes before the end the page warns, with **Stay signed in**. API tokens are not affected.

## Server and project access

On **Users & Roles**, an admin opens a person's **⋯** menu and picks **Edit access**, then gives them either:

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
