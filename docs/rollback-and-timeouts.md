# Automatic rollback and deploy timeouts

## Rolling back when the health check fails

When a deploy fails its health check, its new containers are already running. Dockup then deploys the
last good commit again by itself, as a rollback build with the trigger **auto rollback**.

- It is **on by default** for every project. Turn it off under **Configure > Build Steps & Lifecycle >
  Roll back when the health check fails**.
- It needs a **health check URL** (no check, nothing to fail) and a **git source** (a folder project has
  no earlier commit to go back to).
- The last good deploy is the commit the project last ran successfully. A rollback goes back to the branch
  that commit was deployed from, with the project's current settings and the parameters' defaults.
- It also starts when a deploy hits its timeout while its containers were being started or checked.
- It does **not** wait for [approval](approvals.md): it only brings back code that already ran.
- An automatic rollback that fails is never rolled back again. The alert says the stack needs a look.
- It is skipped, with the reason on the build page and in the alert, when the failed deploy ran the same
  commit as the last good one, when a newer deploy is already queued (that one replaces it), or when the
  timed-out runner never stopped.
- [Pull request previews](previews.md) are never rolled back.
- With the load balancer on, the rollback goes through it as any deploy does.

A rollback brings back code, not data. If a pre-deploy hook changed the database (a migration), make sure
the older code still works with it, or turn automatic rollback off for that project.

The failed build's page links to the rollback build and the rollback links back. Alerts and webhooks say
so too: webhook payloads carry `autoRollback` (`build`, `id`, `commit`, or `note` when none started) on the
failed build and `rollbackOf` on the rollback.

## Deploy timeout

Every build of a project has a time limit, **30 minutes** unless you set another under **Configure > Build
Steps & Lifecycle > Deploy timeout** (1 to 1440 minutes). A build that runs longer is stopped and fails
with "timed out", so a hung pull, build or hook stops holding up that stack's queue. If the runner does
not stop within a minute, the hub marks the build failed anyway and starts the next one.

The timeout is kept by the hub, so it works with agents of any version.

[Back to the documentation](README.md)
