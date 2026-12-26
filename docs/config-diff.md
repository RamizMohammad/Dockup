# Compose and env changes between deploys

Every deploy and rollback records the compose file and the environment it ran with. The build page then
shows what changed since the previous successful deploy of the same project, so a deploy that broke
something is easy to explain.

## What the build page shows

Open a deploy and look for **Compose & env**, under the pipeline and the commit list.

- **Compared with**: the previous successful deploy or rollback of the same project (for a pull request
  preview, the previous successful deploy of the same pull request), and the commit range between the two.
  For GitHub and GitLab repositories the range links to the compare view.
- **Compose file**: a unified diff of the compose file, with old and new line numbers. If the compose file
  path itself changed, that is shown too.
- **Env**: the variables that were added, removed or changed, with where each one came from (server env
  file, encrypted variables or a build parameter), and how many stayed the same.
- **Compose profiles**, when they changed.

The first deploy that records a snapshot has nothing to compare with: it shows the compose file and the list
of variables it ran with instead.

## What is recorded

The runner reads the files on the server, right before the stack starts:

- the compose file Dockup passed to `docker compose -f`, up to 128 KB;
- the variables of the project's server `.env` file, its encrypted variables and the build parameters
  (later sources win, as at deploy time); Dockup's own reserved variables are left out;
- the compose profiles.

A deploy that fails before it gets that far (for example a failed git checkout) records nothing.

## Secrets

A value is never stored when its name looks secret (it contains `secret`, `token`, `pass`, `pwd`, `key`,
`auth`, `credential`, `private`, `cert`, `dsn` or `api`), when it is 12 characters or longer, or when it is
a secret build parameter. In its place the runner stores a short fingerprint made with a key derived from
the hub's secret key, so Dockup can tell that a secret changed without keeping it. The page shows such a
variable as *secret, value not kept*.

Other values are stored as they are. They appear in the build log anyway.

## Who sees what

Anyone who can see the build sees the compose diff and which variables changed. The values themselves are
shown only to admins of the project, the same people who can open the project's env.

## Storage

Snapshots live in `history.db` next to the builds, in a `snapshots` table. Each compose file and each env
set is stored once, gzipped, however many deploys used it, so a project that redeploys the same compose
file a thousand times keeps one copy. Snapshots that no kept build uses any more are removed a day later,
when old builds are cleaned up.

Backups made with **Settings → Backup & move** include them, as they include the rest of `history.db`.

## Older agents

Remote servers need an agent on this version to send a snapshot. A deploy on an older agent shows *did not
record its compose file and env* until the agent updates (agents update themselves unless that was turned
off).
