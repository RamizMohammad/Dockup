# Pull request previews

A project can deploy every open pull request as a short-lived stack of its own, beside the project's main
stack on the same server. Each preview gets a link, is redeployed on every push to the pull request, and is
removed when the pull request is closed or merged.

Previews are off by default and set per project, on the project's **Previews** tab.

## What you need

- A **git project that uses the [GitHub App](github-app.md)** for repository access. Previews start from the
  app's pull request events, and the build fetches `refs/pull/<n>/head` with the app's read-only token.
- The GitHub App must have the **Pull requests** permission (read-only) and the **Pull request** event.
  Apps created with this version of Dockup get both. For an app created earlier, open the app on GitHub,
  go to **App settings → Permissions & events**, add **Pull requests: Read-only**, tick **Pull request**
  under *Subscribe to events*, save, then accept the new permission on each installation (GitHub asks the
  owner of each account where the app is installed). The Previews tab says when something is missing.
- **Docker Compose 2.24.4 or newer** on the project's server (previews use `!reset` and `!override`).
- Agents on the same version as the hub. A remote server on an older version refuses preview builds until it
  updates (agents update themselves unless that was turned off).

## Settings

| Setting | What it does |
|---|---|
| Service to publish | The compose service that serves the app. It is the only service published on the server. |
| Port inside the container | The port that service listens on. |
| First host port | Previews use this port and the next ones: with 9100 and three previews, ports 9100, 9101 and 9102. The range may not overlap another project's previews or a load balancer port on the same server. |
| Previews at once | 1 to 10 (default 3). Further pull requests wait and start when a slot frees up. |
| Remove after days without a push | 0 (default) keeps a preview until its pull request closes. |
| Preview link | A template for the link shown in Dockup and in alerts: `{pr}`, `{port}`, `{host}`, `{branch}` and `{project}`. Default `http://{host}:{port}`, where `{host}` is the host of `DOCKUP_URL` for the hub's own server and the hostname of an agent's server. |
| Preview env | `KEY=value` lines that replace the project's values in previews. |
| Also preview pull requests from forks | Off by default. |
| Send this project's alerts for previews | Off by default. When on, the project's alert channels get preview builds too, named "PR #12 preview" with the pull request and the link. |

Only pull requests whose base branch is the project's branch get a preview.

## How a preview runs

- **Its own stack.** The compose project name is the project's own plus `-pr-<n>` (for example `shop-pr-12`),
  and the checkout is in the data folder under `work/previews/`, never the project's checkout folder.
- **Its own port.** An override file, written next to the compose file for the run and removed after it,
  publishes the chosen service on the preview's port and removes every other `ports:` entry and every
  `container_name:`. Volumes and networks that set an explicit `name:` (and are not `external`) get names of
  their own, so a preview never writes to the main stack's data. External volumes and networks are shared.
- **The project's env, then the preview env.** The project's server `.env` file and encrypted variables
  apply as usual, then the preview env replaces what it sets. Without a preview env, a preview talks to
  whatever the project's env points at, such as its database: set `DATABASE_URL` and the like here.
- **Variables for the compose file:** `PREVIEW_PR`, `PREVIEW_URL`, `PREVIEW_PORT` and `PREVIEW_BRANCH`,
  for example `APP_URL: ${PREVIEW_URL}`.
- **Skipped:** the project's pre- and post-deploy commands, its health check, its load balancer and its
  [deploy approvals](approvals.md) (a preview is not production).
  Required files are copied as for any deploy.
- Preview builds are ordinary builds marked **PR #n**: they have a console, stages and cancel. They do not
  change the project's deployed commit, its history count, its section or what a rollback may go back to,
  and each pull request keeps its last 5 builds.

## When it closes

A closed or merged pull request queues a removal: `docker compose -p <stack>-pr-<n> down`, then the volumes
and images that carry the preview's project label, then its checkout. **Remove** on the Previews tab does the
same at any time; the next push to the pull request starts it again. **Redeploy** builds the pull request's
newest commit.

If previews are turned off later, running previews stay until their pull requests close or you remove them.

## Who can do what

The Previews tab follows the project's roles: viewers see the previews and their links, operators can
redeploy and remove them, and project admins change the settings and see the preview env.

## Putting previews behind a domain

Dockup does not run a proxy for previews. Point a wildcard name at your reverse proxy, send each name to a
preview port, and set the link to match. Naming previews by port is the simplest to map. With the link
`https://p{port}.preview.example.com` and ports from 9100, nginx needs one server block:

```nginx
server {
    listen 443 ssl;
    server_name ~^p(?<port>91\d\d)\.preview\.example\.com$;
    # ssl_certificate for *.preview.example.com
    location / {
        proxy_pass http://127.0.0.1:$port;
        proxy_set_header Host $host;
    }
}
```

## Security

A preview builds and runs the pull request's code on the project's server with the project's env. That is
why pull requests from forks are skipped unless you turn them on: anyone can open one. Even for your own
team, give previews their own credentials in the preview env rather than production ones.

[Back to the docs](README.md)
