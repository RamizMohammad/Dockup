# Using Dockup

## Finding your way around

The side panel has three main pages:

- **Dashboard**: charts and KPI tiles only, arranged the way you want. A fresh dashboard shows four KPI tiles (pass
  rate over 7 days, deployments today, servers online, syncs in step) and four chart panels, each a different kind
  of chart: **Builds per day** (a stacked area of passed and failed builds over 14 days), **Project health** (one
  square per project, coloured by its state), **Sync health** (a gauge of syncs in step and a strip of the latest
  runs) and **Projects per server** (a bar per server; an offline agent says Offline). Accounts without Sync get
  *Down right now* and *Deploy time* instead.
  - **Customize** turns on editing: drag a widget by its handle (or focus the handle and use the arrow keys), drag
    its corner to resize it, or use its menu for width, height and Remove. **Add widgets** opens the library: up
    to 4 chart panels (also *Deploy time* as columns, *Pass rate trend* as a line, *What starts builds* as a
    donut, *Busiest projects* as bars and *Build calendar*, a 10-week heatmap of builds per day) and any
    number of KPI tiles (active projects, down right now, waiting for approval, in the queue, builds and failed
    builds over 14 days, median deploy time and time to recover with the change on the week before, sync runs,
    skipped pushes, busiest project). **Reset** goes back to the default. The layout is saved per account in
    this browser.
  - KPI tiles take a solid status colour (green healthy, amber needs a look, red failing, blue busy) with white
    text, a large icon and Dockhand in the corner; a plain count is blue. Chart panels stay white and show colour only in their bars,
    lines and donut segments. Each panel puts its headline number under the title and its chart fills the panel.
    Some tiles carry a small trend line for the last 14 days. Dockhand in the corner shows the mood. The same tile, with the same colours, is used
    on the project page, a sync's page, Credentials, Users and Account & Security. Project
    and sync cards show their last result as a small status chip beside the name; no coloured edge lines are used
    anywhere in the panel. Point at any bar, slice or point for
    its numbers.
  - When something needs you (a deploy waiting for approval, a server or service down, a failed deploy or sync),
    a line at the top says so and links to it. The Dashboard lists no projects; they live under Projects & Sync.
- **Projects & Sync**: one page with two tabs. **Projects** holds every project card, in sections, with filters and
  Customize. **Sync** shows every sync as a card like a project card (source, target, mode,
  triggers, the last 12 runs and Run now), in sections by kind (repo to repo, repo to storage) or by status, with the
  same filter, sort, Rows or Board and Customize (card width and size are shared by both tabs). A sync's own page
  shows its last run, runs kept, how often it worked and a typical run time, then the source → target flow and its
  runs, with short lists for when it runs, Commit as and Alerts at the side. The header has **New compose project**, **New sync** and **From a file**.
  `#/projects` opens Projects and `#/sync` opens Sync.
- **Activity & Logs**: one page with a section per kind of record, each with its own address:
  - **Live now** (`#/logs`): deploys waiting for approval, the build queue with Cancel, what is down now, running
    sync runs and the latest deployments.
  - **Build logs** (`#/logs/builds`): every build, grouped by day, project, server or status, with Running, Failed
    and Awaiting approval filters. A row opens the build console.
  - **Sync runs** (`#/logs/syncs`): every run of every sync, grouped by day or by sync, with its result and log.
  - **Offline & skipped** (`#/logs/events`): servers and services that went offline, and pushes the trigger rules
    did not deploy.
  - **Audit trail** (`#/logs/audit`, admins): who did what, when and from where, with Export CSV.

Old addresses still work: `#/activity`, `#/builds` and `#/audit` open their new place. Accounts limited to some
projects or servers see only those on every page, and do not see Sync.

## Projects

- **Path mode**: absolute directory (or file) on the target server, e.g. `/opt/stacks/blog`. `.env` path is optional (absolute or relative to the compose file).
- **Git mode**: repo URL + branch (+ optional compose file path). Private repos: use the GitHub App, or add a credential (tokens are only ever sent to `https://` URLs). The checkout lives in the server's data dir (`<data dir>/checkouts/<project>`) unless you set **Checkout folder** to an absolute path of your own, e.g. `/srv/apps/blog`. That folder must be new or empty (Dockup will not take over a clone it did not make), must not overlap another project's folder on the same server, and, when Dockup runs in Docker, needs no volume when Dockup runs in Docker: each deploy runs in a short-lived helper container (Dockup's own image, mounts, environment and network) that mounts that folder at the same path, so git, compose and hooks see it where the server has it. When the folder's parent belongs to a normal user, the checkout's files are handed to that user.
- **Required files**: server files a stack needs that are not in the repository (a service-account `.json`, a TLS `.pem`, a license key). Give the absolute path on the server and the path your compose file uses for it, relative to the compose file (default: the file name). Dockup copies the file there before every deploy and keeps it for the containers, so an existing mount such as `- ./conf/firebase.json:/code/conf/firebase.json:ro` works unchanged with the destination `conf/firebase.json`; no variable is needed. Dockup never overwrites a file it did not place, and removes copies you drop from the settings.
- **Health check URL**: polled after deploy, rollback and restart until it answers below 400. Write it as you would on the server: `http://<service or container name>:<container port>/health` (e.g. `http://web:3000/health`), or `http://127.0.0.1:<published port>/health`. When Dockup runs in Docker it finds the container behind the name or published port and briefly joins that container's network for the check, so no extra networks or ports are needed. With the load balancer on, Dockup starts the balancer before the check, so the URL can be its published port (`http://127.0.0.1:<load balancer port>/health`) from the first deploy; if that first check fails, the new balancer is removed again.
- **Inline env**: key/values stored encrypted, passed as an extra `--env-file`.
- **Webhook**: the project's *Webhook & API* tab shows the URL and secret. GitHub/Gitea: content type JSON, secret = shown secret (HMAC verified). GitLab: secret token. Only pushes to the project's branch trigger.
- **API**: `curl -X POST -H "Authorization: Bearer dk_..." -H 'Content-Type: application/json' -d '{"action":"deploy"}' https://hub/api/projects/<id>/builds`
- **On your phone**: the panel works on phone screens. Bottom tabs open Home, Projects, Logs (it reads *Approve* with a count when deploys wait for approval) and Servers, and *Menu* opens the full side menu. Builds show as two-line rows, logs fill the screen, and on a waiting or running build Approve, Reject and Cancel stay at the bottom of the screen. Add it to your home screen (Share > Add to Home Screen on iPhone, or Install app in Chrome on Android) to open it like an app.

## Caching

Dockup caches in the browser only; there is no cache service to run.

- **Pages open from the last data.** The Dashboard, Projects & Sync, a sync's page and the Activity & Logs sections
  draw at once from the last answer this browser saw, then ask the hub again and redraw if anything changed. Running
  builds and sync runs keep updating live as before. The last summary, build list and syncs are kept in
  `localStorage` so a reload or a new tab starts from them too; the audit trail is kept in memory only.
- **Per account.** Cached data is stored under the account's id and the hub version, so accounts never see each
  other's data and an upgrade starts clean. Signing out clears it, and signing in as another account removes the
  previous account's.
- **ETags on page reads.** The list endpoints (`/api/dashboard`, `/api/builds`, `/api/syncs`, `/api/projects`,
  `/api/servers`, `/api/audit` and single builds, syncs and projects) answer with an ETag and `Cache-Control:
  private, no-cache`. The browser asks again every time, and the hub answers `304 Not Modified` when nothing
  changed. Every other API answer stays `no-store`.
- **The app shell.** `index.html` loads `app.js`, `style.css` and `theme.js` with `?v=` and a hash of their content,
  so the browser keeps them for a year and fetches new ones as soon as a new version is deployed. `index.html` is
  checked on every load; fonts and brand images are kept for a week. Every file has an ETag.

[Back to the docs](README.md)
