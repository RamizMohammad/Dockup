# Deploying another branch once

A git project deploys its saved branch: the one set under **Configure → Source**. To try another branch on the
same server without editing the project, use **Deploy branch** on the project page (also in the Deploy menu's
arrow and in a project card's menu).

The dialog lists the repository's branches, read with the project's own GitHub App or credential. If the list
cannot be read, type the branch name. You can also pick the build cache for this deploy and, when the project
has parameters, their values.

## What happens

- The build checks out the latest commit of that branch and deploys it as usual: same compose file, env,
  hooks, health check, load balancer and server.
- The project's saved branch is **not** changed. The project page shows a "Test deploy running from branch …"
  notice, and the project card shows the branch, until a deploy of the saved branch replaces it.
- Builds from another branch carry a branch tag in the build list, the stage view, the build page and alerts.
  The build page's compose and env comparison says when the two deploys ran different branches.
- Restart, Pull, Stop and Down keep the code of the branch that is running.

## What brings the saved branch back

Anything that deploys normally: a push to the saved branch (GitHub App or webhook), a schedule, SCM polling
when the saved branch gets a new commit, or the **Deploy** button. While a test branch runs, SCM polling
compares the saved branch with the last commit deployed from it, so polling does not undo the test on its own.

To keep the test branch for good, change the branch in **Configure**. The notice goes away when you save.

## Rules

- Only an admin of the project can deploy another branch, because it changes what code runs. Operators can
  still Deploy, Restart and roll back.
- A project that requires [approval](approvals.md) asks for approval for these deploys too; the request names
  the branch.
- Rolling back to a commit that came from another branch deploys it from that branch again.
- Pull request [previews](previews.md) and path projects are not affected.
- Agents need no update: the branch travels in the job they already receive.

## API

```sh
curl -X POST -H "Authorization: Bearer dk_..." -H 'Content-Type: application/json' \
  -d '{"action":"deploy","branch":"feature/login"}' https://hub/api/projects/<id>/builds
```

`GET /api/projects/<id>/branches` lists the branches (project admins).

[Back to the docs](README.md)
