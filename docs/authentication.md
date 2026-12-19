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
  the domain means adding passkeys again. Removing a passkey signs out the sessions it started.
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
