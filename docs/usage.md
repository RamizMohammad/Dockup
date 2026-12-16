# Using Dockup

- **Path mode**: absolute directory (or file) on the target server, e.g. `/opt/stacks/blog`. `.env` path is optional (absolute or relative to the compose file).
- **Git mode**: repo URL + branch (+ optional compose file path). Private repos: use the GitHub App, or add a credential (tokens are only ever sent to `https://` URLs). The checkout lives in the server's data dir (`<data dir>/checkouts/<project>`) unless you set **Checkout folder** to an absolute path of your own, e.g. `/srv/apps/blog`. That folder must be new or empty (Dockup will not take over a clone it did not make), must not overlap another project's folder on the same server, and, when Dockup runs in Docker, must be mounted at the same path inside the container.
- **Required files**: server files a stack needs that are not in the repository (a service-account `.json`, a TLS `.pem`, a license key). Give the absolute path on the server and the path your compose file uses for it, relative to the compose file (default: the file name). Dockup copies the file there before every deploy and keeps it for the containers, so an existing mount such as `- ./conf/firebase.json:/code/conf/firebase.json:ro` works unchanged with the destination `conf/firebase.json`; no variable is needed. Dockup never overwrites a file it did not place, and removes copies you drop from the settings.
- **Inline env**: key/values stored encrypted, passed as an extra `--env-file`.
- **Webhook**: the project's *Webhook & API* tab shows the URL and secret. GitHub/Gitea: content type JSON, secret = shown secret (HMAC verified). GitLab: secret token. Only pushes to the project's branch trigger.
- **API**: `curl -X POST -H "Authorization: Bearer dk_..." -H 'Content-Type: application/json' -d '{"action":"deploy"}' https://hub/api/projects/<id>/builds`

[Back to the docs](README.md)
