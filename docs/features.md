# Features

| Jenkins-style capability | In Dockup |
|---|---|
| Jobs | **Projects**: a compose stack on one server, from a path **or** git repo/branch/compose-file |
| Import existing jobs | **Adopt running stacks**: list the Compose stacks already running on a server and make one a project with the same compose files and project name, without redeploying it ([details](adopting-stacks.md)) |
| Dockerfile builds | **Dockerfile only** mode for repositories with no compose file: Dockup writes a small compose file at deploy time, outside the repository, editable in the settings ([details](dockerfile-projects.md)) |
| Views | **Dashboard** (the home page) with what needs you on top: approvals, headline cards, offline servers or services and skipped pushes; every project below it. **System logs**: one live timeline of builds, sync runs, offline events and the audit trail, filtered by source and status. Project cards sorted by name, recent deploy, failing first or server. **Sections** on the Dashboard: Active, Every few months and Rarely updated to start, filled by last deploy; rename, add, reorder, collapse, drag cards between them; shown as rows or a board of columns, with card width and size you choose |
| Project icons | Upload a logo per project in Configure (PNG, JPEG, GIF, WebP or SVG); shown on cards, the project page, the side panel, search and builds; Dockhand when none is set |
| Console output | Live streaming logs (SSE), downloadable, secrets masked |
| Build history, retention | Numbered builds, per-project retention, status sparkline |
| Parameterised builds | Declared parameters with defaults/choices, exported as env for compose interpolation |
| GitHub | **GitHub App** in one click: pick repositories instead of pasting tokens, push-to-deploy with no per-repo webhook, Sign in with GitHub |
| Pull request previews | Opt-in per project: every open pull request gets its own stack, port and link, redeployed on each push and removed on close or merge ([details](previews.md)) |
| Triggers | Manual, **webhook** (GitHub HMAC / GitLab token / `?token=`), **cron**, **SCM polling** (cron + "only if branch changed") |
| Agents / nodes | Remote agents over one outbound connection; auto-reconnect; online status, docker version |
| Credentials | Git tokens / SSH keys, S3 and Google Drive keys, registry logins, secret text, AES-256-GCM at rest, never shown again |
| Private registries | **Registry logins** for Docker Hub, GHCR, Amazon ECR or any registry, on every server, some servers or one project; no `docker login` on the server ([details](registries-and-secrets.md)) |
| Secrets in hooks | Saved secrets handed to pre- and post-deploy commands as env, masked in the log ([details](registries-and-secrets.md)) |
| Repository sync | **Sync**: keep a branch of one repository in step with a branch of another (fast-forward only, or mirror), or zip a branch to S3, R2, B2, MinIO and Google Drive keeping the newest copies; on push, on a schedule or by hand, with alerts when a run starts, works, fails or works again ([details](sync.md)) |
| Pipeline steps | pre-deploy / post-deploy shell commands, health-check gate, build with or without cache (per project, or for one deploy), `--pull`, profiles |
| Rollback | Redeploy any earlier successful git commit, and roll back automatically when a deploy fails its health check. See [Automatic rollback and deploy timeouts](rollback-and-timeouts.md) |
| Deploy timeout | Per project (default 30 minutes): a hung build is stopped and fails, so the queue moves on |
| Test a branch | **Deploy branch**: deploy another branch of a git project once; the saved branch stays and the next push or deploy returns to it ([details](branch-deploys.md)) |
| Trigger rules | Deploy only on tags that match a pattern, or skip pushes that only change some paths (`docs/**`); skipped pushes are listed with the reason ([details](trigger-rules.md)) |
| Settings in the repo | An optional `.dockup/dockup.yml` sets the compose file, profiles, health check, hooks, build options and trigger rules, like a Jenkinsfile; checked strictly, with the line of any mistake ([details](trigger-rules.md#dockupyml)) |
| Project templates | Download a project as a fill-in-the-blanks file, edit it on your machine and upload it, or load `.dockup/dockup.yml` from git; every change is listed before you save, secrets are never in the file ([details](config-templates.md)) |
| Config diff | Every deploy records its compose file and env; the build page shows what changed since the last good deploy, with secrets fingerprinted, never stored ([details](config-diff.md)) |
| Failure summary | A failed build shows the failing stage, step, command, exit code and the telling log lines at the top, and in failure alerts ([details](failure-summary.md)) |
| Cancel | Kills the whole process group, locally or on a remote agent |
| Executors | **Build slots** per server: cap how many builds run at once, the rest wait in order ([details](slots-and-chains.md)) |
| Downstream jobs | **Deploy chains**: deploy a project after another one deploys successfully, loops refused ([details](slots-and-chains.md#deploy-chains)) |
| Scaling | **Load balancer**: one service as 1 to 3 copies behind a small load balancer, started and stopped by CPU load ([details](load-balancer.md)) |
| Approvals | **Production approvals** per project: every deploy and rollback waits until an admin of the project approves it; optional self-approval, requests expire, alerts go to every channel. See [Production approvals](approvals.md) |
| Notifications | Slack/Discord/any JSON webhook: always / failures / status changes |
| Offline alerts | One message when a server's agent stops reporting or a service of a stack stops (exits, keeps restarting, turns unhealthy), and one when it is back; grace periods, no alerts during deploys or agent updates ([details](offline-alerts.md)) |
| Auth | Local accounts + **OAuth**: GitHub, Google, any OIDC provider (PKCE). **Passkeys** and **authenticator apps** with recovery codes; sessions end when idle (admin 1 h, operator 30 min, viewer 15 min). Roles: admin / operator / viewer, on all projects or on chosen servers and projects ([details](authentication.md)) |
| API | Bearer API tokens (`dk_...`) for scripts and CI |
| Audit | Who did what, when |
| Backup and restore | One encrypted file with the whole hub; restore on a fresh hub, move the hub or an agent to another server ([details](moving.md)) |
| Mobile | The panel works on phones, with bottom tabs and Approve, Reject and Cancel within reach ([details](usage.md)) |

One build per stack runs at a time (the project's own, or one preview); others queue. Repeated webhook/schedule triggers coalesce into one pending deploy.

[Back to the docs](README.md)
