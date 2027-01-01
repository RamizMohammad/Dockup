# Production approvals

A project can require approval. Then no deploy or rollback of it runs until an admin of the project says yes.
Use it for production stacks where a second person should agree to every release.

## Turn it on

Open the project, then **Configure → Triggers & Scheduling → Production approvals**:

- **Require approval before every deploy**: the switch for the project.
- **Let the person who started a deploy approve it**: off by default, so a second admin has to approve. Turn it on
  if you are the only admin of the project, or nobody could approve your own deploys.
- **Requests expire after (hours)**: a request nobody answers is cancelled after this long. Empty means 24 hours;
  the most is 720 (30 days).

Only project admins can change these settings, so an operator cannot switch approvals off to get a deploy through.

## What waits

Every **deploy** and **rollback** of the project waits, whatever started it: a push or webhook, a schedule, git
polling that found new commits, the Deploy button, a re-run, a deploy through the API, or **Redeploy all** after a
server move. **Restart, stop, down and pull** are not deploys and still run at once.

A waiting build has the status **Awaiting approval**. It does not hold up anything else: other projects, and
restarts of this one, run as usual. While a request waits, more pushes do not pile up: automatic deploys join the
one that is already waiting, and that one deploys the head of the branch when it runs.

## Who can approve

- A hub admin, or someone with the **admin** role on that project (see
  [Project access](authentication.md#project-access)).
- Not the person who started the deploy, unless the project allows self-approval. Deploys started by a webhook,
  a schedule or git polling have no person behind them, so any project admin can approve them.
- Operators and viewers see the request but cannot approve or reject it. An operator can still cancel it.

## Where you see it

- **Dashboard**: a line at the top says how many deploys wait and links to them.
- **Activity & Logs → Live now**: a *Waiting for approval* card with **Approve** and **Reject** on each request.
- **Top bar**: the build status shows how many deploys are waiting, for example `1 to approve`.
- **Project page**: an *approval required* badge, and a banner for each waiting build.
- **Build page**: the request, when it expires, and Approve and Reject. After a decision it shows who approved it,
  or who rejected it and why.
- **Activity & Logs → Build logs**: an *Awaiting approval* filter.

Approving asks for a confirmation, then the build joins the queue like any other. Rejecting asks for an optional
reason, which is shown on the build and in its log.

## Alerts

When a deploy starts waiting, Dockup tells **every enabled alert channel** of the project (Telegram, Discord, Slack,
email) and every **JSON webhook**, whatever events they picked, because the deploy goes nowhere until someone acts
on it. The message says which project and build, what would be deployed, who asked, when the request expires and
links to the build when `DOCKUP_URL` is set. JSON webhooks get `"event": "approval"`, `"status": "awaiting"` and an
`expires` time.

A rejected or expired request ends the build as **cancelled**. Channels that send on *Cancelled* hear about it,
with who rejected it and the reason.

## Audit trail

Each step is recorded under **Activity & Logs → Audit trail**:

| Action | When |
| --- | --- |
| `build.approval.request` | A deploy started waiting (by the person who started it, or `system`) |
| `build.approve` | An admin approved it, with the reason if one was given |
| `build.reject` | An admin rejected it, with the reason |
| `build.approval.expire` | Nobody answered in time (`system`) |
| `build.cancel` | Someone cancelled the waiting build |

## API

```
GET  /api/approvals                  deploys waiting for approval that you can see
POST /api/builds/{id}/approve        {"note": "optional"}
POST /api/builds/{id}/reject         {"note": "optional reason"}
```

`/api/approvals` returns each build with `canApprove`, and `why` when you cannot approve it. Approve and reject need
the admin role on the build's project; approving your own deploy answers `403` unless the project allows it.
Project settings take `requireApproval`, `selfApprove` and `approvalHours`.

An [automatic rollback](rollback-and-timeouts.md) after a failed health check does not wait for approval: it only brings back code that already ran.
