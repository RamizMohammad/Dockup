# Sync: branch to branch, and code archives to storage

**Sync** (in the side panel) copies a git branch somewhere else. It runs on the hub, not on a deploy server.

- **Repo to repo:** keep branch `b1` of repository 1 the same as branch `b2` of repository 2. One way: the
  source is only read, the target is pushed to.
- **Repo to storage:** pack a branch into a `.zip` or `.tar.gz` and upload it to S3 (or an S3-compatible
  service: Cloudflare R2, Backblaze B2, MinIO, Wasabi, DigitalOcean Spaces…) and Google Drive, keeping the
  newest copies.

Either kind can take **several sources into one target**: up to 10 repositories (or branches), each landing in
its own branch of the one target repository, or in its own folder at every destination. See
[Several sources, one target](#several-sources-one-target).

## Who can do what

Syncs belong to the hub as a whole, like credentials.

| Role | Sync |
|---|---|
| Admin | Create, edit and delete syncs, see the webhook URL, check connections |
| Operator | Run a sync now, cancel a run |
| Viewer | See syncs, their runs and logs |
| Account limited to some projects or servers | Does not see Sync |

## Setting up a sync

**New sync** is in the header of **Projects & Sync**, beside **New compose project** (admins). It opens the
sync editor, laid out like the project editor: a rail of sections on the left, one section at a time on the
right, and a save bar at the bottom.

| Section | What it holds |
|---|---|
| General | Repo to repo or repo to storage (new syncs only), the name, and Turned on |
| Sources | For each source: the repository, branch and access to read it, and where it goes (**Into target branch**, or **Into folder**); **Add another source** |
| Target (repo to repo) | The repository and access to push to (each source picks its branch of it under Sources) |
| Commits (repo to repo) | Copy the source commits or Commit as one user, and what happens when the target has its own commits |
| Archive & destinations (repo to storage) | .zip or .tar.gz, how many to keep, and the S3 or Google Drive destinations |
| When it runs | On push, a schedule, and (when editing) a new webhook secret |
| Alerts | When it sends and the credentials it uses |
| Check | Reach every end with the saved access before saving |

The rail shows each section as done, required or optional, with a one-line summary. A new sync walks through
the sections with **Continue** and ends with **Check & create**; editing jumps straight to any section. The
address keeps the open section (`#/sync/<id>/edit?sec=alerts`), so a reload comes back to it.

## Repo to repo

Pick the source repository and branch, the target repository, the target branch the source goes to (**Into
target branch**, under Sources), and how each repository is reached:

- **Public:** no credential.
- **A saved credential:** an access token (HTTPS) or an SSH key, from **Credentials**. The target's needs
  write access: a fine-grained GitHub token with *Contents: Read and write*, a GitLab token with
  `write_repository`, or an SSH deploy key with write access.
- **The GitHub App:** the installation on the repository's owner. Dockup mints a one-hour token for that one
  repository on each run. To push, the app needs **Contents: Read and write**: apps are created read-only, so
  open the app on GitHub, **App settings → Permissions & events → Contents: Read and write**, save, then
  accept the new permission on the installation. Until then a run says so.

The two ends can use different hosts and different credentials (for example GitHub to a self-hosted Gitea).

### What a run does

1. Fetches the source branch into a cache on the hub (`<data>/sync/<sync id>`, a bare repository kept between
   runs, so later runs fetch only what is new).
2. Looks at the target branch:
   - **Same commit:** nothing to do.
   - **Missing:** the branch is created.
   - **Behind the source:** the new commits are pushed (fast-forward).
   - **Has commits the source does not:** see below.

### When the target has its own commits

- **Stop and change nothing** (the default). The run fails with how many commits only the target has, and
  nothing is pushed. Merge them into the source, or switch the sync to Mirror.
- **Mirror: overwrite them.** The target is force-pushed to equal the source. The push uses
  `--force-with-lease`, so a commit that lands on the target during the run is never lost unseen (the run
  fails and the next one starts over). The replaced tip is kept in the hub's cache as
  `refs/dockup/replaced/<time>`; the run log names it. To get those commits back, from the hub:

  ```
  git --git-dir /var/lib/dockup/sync/<sync id> push <target url> refs/dockup/replaced/<time>:refs/heads/recovered
  ```

### Commit as one user

By default the target gets the source's own commits, so its history shows the original authors. To have
the target show one person instead, open the sync's **Edit** page and in the **Commits** section pick
**Commit as one user**, then enter:

- **Name** and **Email:** the author of every commit Dockup makes on the target.
- **Use a different committer** (optional): a committer name and email. Off, the author is also the
  committer.
- **Commit message** (optional): a template. `{subject}` (the source commit's first line), `{commit}` (its
  short hash), `{sha}` (the full hash), `{branch}` (the source branch), `{repo}` (the source repository) and
  `{date}` (UTC) are filled in. Empty uses `Sync {commit}: {subject}`. Keep `{repo}` out when the source is
  private and the target is not.

Then each run:

1. Fetches the source branch, as above.
2. Compares the files at the tip of the source with the files at the tip of the target. When they match,
   nothing is committed.
3. Otherwise makes **one new commit** holding exactly the source's files, by that name and email, on top of
   the target branch's history (or as the first commit of a new branch), and pushes it. Nothing is
   force-pushed: the target's history is kept, and several source commits since the last run become one
   commit on the target. The source commits and their authors never reach the target.

The first run goes on top of whatever the target branch already has. After that, Dockup remembers the
commit it made. If someone pushes to the target outside Dockup:

- **Stop and change nothing** (the default): the run fails, says how many commits came from outside, and
  pushes nothing. Bring those changes into the source, or switch to Overwrite.
- **Overwrite: commit on top anyway:** the new commit replaces their changes with the source's files. Their
  commits stay in the target's history.

A few things to know:

- GitHub (and GitLab) show the commit under an account only when its email is one of that account's
  emails; otherwise they show the name alone. GitHub's `<id>+<login>@users.noreply.github.com` address works.
- The push still uses the target's access (a credential or the GitHub App). Commit as changes only the name
  and email written in the commit, not who is allowed to push.
- The commits are not signed, so a branch rule that requires signed commits refuses them.
- Turning Commit as on or off, or changing the target, starts afresh: the next run counts as a first run.

The sync's page shows a **Commit as** card with the author, the committer and the message. Each run in the
history shows the commit Dockup made, and alerts carry **Commit as** and a linked **New commit**.

Pushes that change `.github/workflows/` need a token with the `workflow` scope (GitHub App: *Workflows: Read and
write*). A branch protection rule on the target can also refuse the push; the run log says which.

## Several sources, one target

One sync can read up to 10 sources and put them all in one place, each kept apart:

- **Repo to repo:** every source has its own **Into target branch** of the one target repository. For example
  `org/api · main` into `backup/all · api` and `org/web · main` into `backup/all · web`.
- **Repo to storage:** every source has its own **Into folder**, made under every destination (S3: added to
  the key after the destination's folder, `<folder in the bucket>/<source folder>/<archive>`; Google Drive: a
  sub-folder of the destination folder, found or made on each upload).

In the editor, open **Sources** and press **Add another source**. Each source card has the repository, the
branch to read, its access (public, a credential or the GitHub App, each source its own) and where it goes. Two sources
can never go to the same branch or folder: the editor says which two clash, and saving is refused. Folders are
compared without case; with several sources, one of them may leave its folder empty and go straight into the
destination. The target repository, its access, Commits (copy, mirror or Commit as), the archive format and Keep
are shared by every source.

How it runs:

- **Each source runs on its own.** A run covers one source, with its own cache on the hub
  (`<data>/sync/<sync id>-<source id>`; the first source keeps `<data>/sync/<sync id>`), so several sources of
  one sync can run at the same time (still two runs at a time across the hub).
- **Run all** (the sync's page and card) starts one run for every source that is not running already. Each
  source's row on the sync's page has **Run**, **Log** and **Webhook** for that source alone.
- **On push:** a push runs only the sources it reached. With the GitHub App, Dockup matches the push's
  repository and branch. The sync's webhook does the same: add it to each source repository and Dockup picks the
  source from the push's repository and branch. Each source also has its own address (the sync's webhook with
  `&src=<source id>`, copied by **Webhook** on its row) for a host whose payload names no repository.
- **Schedule:** each source is looked at on its own and runs only when it has new commits.
- **History and alerts:** every run shows its source (the Runs table gets a **Source** column), and each
  source's result is judged against its own last run, so **Works again** means that source works again. Alerts
  name the source in **From** and its branch or folder in **To**. Commit as works per source: each target branch
  remembers its own last commit. Keep at each destination counts each source's archives apart.
- **Mirror is per branch.** Dockup never runs `git push --mirror`: every push names one branch
  (`<commit>:refs/heads/<branch>`), so a Mirror sync with several sources force-pushes only the running source's
  own target branch and never touches or deletes the branches of the other sources, or any other branch.
- **The sync's page** shows one row per source: its repository and branch, its own moving link and last run
  (number, result, when, and the reason under the row when it failed), and the target branch or folder it lands
  in with **Run**, **Log** and its webhook address.
- **Existing syncs** are unchanged: they are a sync with one source. Adding sources later keeps the first source's
  cache, history and last commit.

Removing a source stops its runs and its tracking; its branch on the target and its archives stay where they are,
and its past runs stay in the history as "a removed source".

## Repo to storage

Each run fetches only the newest commit of the branch and runs `git archive`, so the archive holds the
tracked files at that commit (no `.git` folder, nothing from `.gitignore`), all under one folder named
`<repo>-<branch>/`. The file is named

```
<repo>-<branch>-<UTC date>-<time>-<commit>.zip
```

and uploaded to every destination. If one destination fails the others still get it, and the run is marked
failed with which one.

**Keep at each destination** (default 10, 0 keeps everything) removes the oldest archives *that Dockup itself
uploaded for this sync*, after each upload. Nothing else in the bucket or folder is ever touched. Removing a
destination from a sync stops tracking its archives; they stay where they are.

### S3 and S3-compatible storage

Add an **S3 storage** credential: the endpoint (empty for Amazon S3), the region and an access key pair. Then
in the sync pick the bucket and, if you like, a folder in it.

| Service | Endpoint | Region |
|---|---|---|
| Amazon S3 | empty | the bucket's region, for example `eu-central-1` |
| Cloudflare R2 | `https://<account id>.r2.cloudflarestorage.com` | `auto` |
| Backblaze B2 | `https://s3.<region>.backblazeb2.com` | the region in the endpoint |
| MinIO | your server's `https://` address | `us-east-1` unless you set another |

Give the key only what it needs on that bucket: put, delete and list objects. Amazon S3 is addressed as
`<bucket>.s3.<region>.amazonaws.com`; every other endpoint path-style (`<endpoint>/<bucket>/…`). One upload
takes up to 5 GB.

### Google Drive

Add a **Google Drive** credential, then in the sync paste the folder's address (or just its ID, the part after
`/folders/`). Two ways to sign in:

- **Service account** (good for a team): in Google Cloud, enable the *Google Drive API*, create a service
  account and a JSON key, and paste the whole key file. A service account has no Drive space of its own, so
  upload into a folder of a **shared drive** and add the service account's email to that shared drive as
  *Content manager*.
- **OAuth refresh token** (your own My Drive): create an OAuth client (type *Web application* or *Desktop*),
  get a refresh token for it with the scope `https://www.googleapis.com/auth/drive` (Google's OAuth
  Playground works: tick *Use your own OAuth credentials*), and enter the client ID, client secret and refresh
  token. Then share nothing: the folder is yours.

Old archives are moved to Drive's trash, not deleted outright.

**Check** beside a destination, and **Check connections** in the editor's **Check** section, reach the bucket or folder with
the saved keys before you save.

## When a sync runs

- **By hand:** Run now, on the sync's card under **Projects & Sync → Sync** or on the sync's own page. Every run is listed under
  **Activity & Logs → Sync runs**.
- **On push** to the source branch:
  - GitHub repositories where the Dockup GitHub App is installed start it by themselves, whichever credential
    the sync uses.
  - Anywhere else, add the sync's webhook (shown on its page to admins) to the source repository, for push
    events. It is signed like a project webhook: GitHub's HMAC signature, GitLab's secret token header,
    `X-Webhook-Token`, or `?token=` in the URL. Pushes to other branches are ignored.
- **On a schedule:** 5-field cron in the hub's time zone. A scheduled run first looks at the source branch and
  is skipped (and not recorded) when nothing new arrived since the last run that worked.

A push that arrives while the sync is running starts one more run after it. Two syncs run at a time across the
hub; others wait. A run stops after an hour. A sync that is turned off runs only by hand. While a moved hub is
paused, pushes and schedules do not start syncs.

## Alerts

A sync can tell you about its runs on Telegram, Discord, Slack or email, through the notification credentials
saved under **Credentials** (the same ones project alerts use). In the sync's **Edit** page, in the **Alerts** section:

- **Send alerts for this sync:** on or off. Turning it off keeps the picks for later.
- **Send when:** any of
  - **When it starts:** a run began. It says what started it: a push to the source branch (GitHub App), the
    sync's webhook, the schedule, or a person by hand.
  - **Worked:** a run finished. It says what happened: already in sync, branch created, how many commits were
    pushed, force-pushed (and how many target commits were replaced), or which archive went to how many
    destinations.
  - **Failed:** a run failed, with the reason (and, for archives, each destination that refused it).
  - **Works again:** a run worked after the last finished run failed.
  - **Cancelled:** a run was stopped.
- **Send with:** one or more saved credentials. Each gets one message per alert. **Send test** sends a test
  through them before you save.

New syncs start with **Failed** and **Works again**: a sync that runs on every push stays quiet while all is
well and speaks up when something changes. Add **When it starts** or **Worked** to hear about every run.

Each alert names the sync and run number, the source and target (or destinations), what started it, the
commit with its subject (linked on GitHub, GitLab and Bitbucket), the mode, for Commit as syncs the author and
the new commit, and the duration. **Open in Dockup**
links to the sync's page when `DOCKUP_URL` is set.

The sync's page has an **Alerts** card: when it sends, the credentials it uses, and the last alert with how
many credentials took it (or why not). A credential a sync uses cannot be deleted until the sync stops using
it. A run that a hub restart cut short counts as failed and sends a Failed alert when the hub is back.

## History and logs

Each sync keeps its newest 40 runs, with the commit, what happened (fast-forwarded, force-pushed, committed as
a user, archived…),
how long it took and the log. Logs are in the hub's `logs/` folder beside build logs and are deleted with
the run or the sync. Tokens and keys are masked in every log line, also in their base64 form, and never put in
a repository URL (a URL with a token in it is refused: save the token as a credential).

## API

| Method and path | Role | |
|---|---|---|
| `GET /api/syncs` | viewer | all syncs, each with its last run |
| `GET /api/syncs/{id}` | viewer | one sync with its runs and kept archives |
| `GET /api/syncs/{id}/runs/{run}/log` | viewer | a run's log, as text |
| `POST /api/syncs` / `PUT /api/syncs/{id}` | admin | create or change a sync (the body is what the form sends; `"commitAs": {"name", "email", "committerName", "committerEmail", "message"}` or `null`; `"folder"` for the first source of an archive sync; `"more": [{"id", "repo": {"repo", "branch", "credentialId", "installation"}, "branch", "folder"}]` for the sources after the first, `branch` being the target branch and `folder` the folder) |
| `DELETE /api/syncs/{id}` | admin | delete a sync, its history and its cache |
| `POST /api/syncs/{id}/run` | operator | run every source now, or one with `{"src": "<source id>"}` (`""` is the first) |
| `POST /api/syncs/{id}/cancel` | operator | stop the running runs, or one source's with `{"src": "<source id>"}` |
| `POST /api/syncs/check` | admin | reach both ends of an unsaved sync |
| `POST /api/syncs/alerts/test` | admin | send a test alert: `{"name": "…", "credIds": ["…"]}` |
| `POST /hooks/sync/{id}` | webhook secret | start a run from a push: the sources whose repository and branch the push names, or `?src=<source id>` (`1` is the first) |

## Backups

Syncs are part of `state.json`, so they are in every backup and move with the hub. The cache of fetched
commits (`<data>/sync/`) is not backed up: the first run after a restore fetches the branches again. Mirror's
kept `refs/dockup/replaced/` refs live in that cache, so they do not survive a move.
