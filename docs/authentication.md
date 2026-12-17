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
