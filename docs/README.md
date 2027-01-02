# Dockup documentation

- [Installation](installation.md): Docker, `.deb` packages, adding servers, building from source
- [Configuration](configuration.md): environment variables and build alerts
- [Features](features.md): everything Dockup does, side by side with Jenkins
- [Using Dockup](usage.md): the Dashboard, Projects & Sync and Activity & Logs pages; path and git projects, required files, env, webhooks, API
- [Adopting running stacks](adopting-stacks.md): bring Compose stacks already running on a server into Dockup without redeploying
- [Repositories with only a Dockerfile](dockerfile-projects.md): deploy without a compose file, Dockup writes one at deploy time
- [GitHub App](github-app.md): connect repositories and push-to-deploy in one click
- [Deploying another branch once](branch-deploys.md): try a branch without changing the project's saved branch
- [Trigger rules and dockup.yml](trigger-rules.md): deploy only on tags or when some paths change, and keep settings in the repository
- [Project templates and the .dockup folder](config-templates.md): download a fill-in-the-blanks template, upload it, or load .dockup/dockup.yml from git
- [Pull request previews](previews.md): a short-lived stack and link for every open pull request
- [Sync](sync.md): keep a branch in step with another repository, or send it as a zip to S3 or Google Drive; several sources into one target, each in its own branch or folder
- [Private registries and hook secrets](registries-and-secrets.md): pull private images without docker login, and give hooks saved secrets
- [Sign-in: OAuth / SSO](authentication.md): GitHub, Google, OIDC, first admin, invites, passkeys, authenticator apps, session length, server and project access
- [Build slots and deploy chains](slots-and-chains.md): cap builds per server, deploy one project after another
- [Production approvals](approvals.md): deploys that wait for an admin of the project to approve them
- [Load balancer and autoscale](load-balancer.md): one service as 1 to 3 copies that start and stop with CPU load
- [Server and service offline alerts](offline-alerts.md): hear once when a server or a service goes down, and when it is back
- [Automatic rollback and deploy timeouts](rollback-and-timeouts.md): going back to the last good deploy when the health check fails, and stopping hung builds
- [Backups and moving](moving.md): one-file backups, restoring, moving a hub or an agent to another server
- [Compose and env changes](config-diff.md): what changed in the compose file and env between two deploys
- [Build failure summary](failure-summary.md): the likely cause of a failed build, at the top of the page and in alerts
- [Build history storage](build-history.md): where builds and the audit log are kept, upgrading, going back
- [Security](security.md): what to know before you expose Dockup
- [Architecture](architecture.md): how the code is laid out
- [Research: RAM and ease of use](research/ram-and-usability.md): measured footprint, competitor comparison, optimization plan
- [Changelog](changelog.md) and [release notes](release-notes/)

[Back to the project README](../README.md)
