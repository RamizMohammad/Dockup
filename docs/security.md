# Security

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

[Back to the docs](README.md)
