# Build history storage

Dockup keeps its build history and audit log in a small SQLite database, `history.db`, in the data folder
(`/var/lib/dockup` in the container). `state.json` holds only configuration: projects, servers, users,
credentials and settings.

## Why

Before this, every build record lived in `state.json`. The hub held all of it in memory and wrote the whole file
again after every change, so memory grew with history: about 160 to 250 MB at 20,000 builds and up to 580 MB at
50,000 (see the [RAM research note](research/ram-and-usability.md)). With the database, memory stays close to
the hub's baseline whatever the history size.

## How it works

- **In memory:** every build that is waiting for approval, queued or running, plus the newest 25 finished builds of each project. That is
  what the dashboard, the queue and the agents need.
- **In `history.db`:** every build Dockup keeps (each project's **Builds to keep** setting still applies) and the
  newest 5,000 audit entries.
- Each time the hub saves, builds that changed are written to the database in one transaction, then finished
  builds beyond the newest 25 of a project leave memory. `state.json` is written only when the configuration
  itself changed.
- The build list, build pages, logs, rollback checks, the dashboard's 7-day chart and the audit log read from the
  database, so they show the whole history, not just what is in memory.
- Per-project access works as before: a limited account only sees builds of its own projects, whichever store
  they come from.
- The driver is pure Go (`modernc.org/sqlite`), so the image still needs no C compiler or system SQLite. The
  database runs in WAL mode, so the command line backup can read it while the hub writes.

Files in the data folder:

| File | What it is |
|---|---|
| `state.json` | Configuration, no builds and no audit log |
| `history.db`, `history.db-wal`, `history.db-shm` | Build history and audit log (the last two exist while the hub runs) |
| `state.json.pre-sqlite` | Your `state.json` from before the upgrade, kept once (see below) |
| `logs/` | Console logs of builds, one file per build, as before |

## Upgrading

Nothing to do. On the first start of this version the hub moves the builds and audit entries from `state.json`
into `history.db` in one transaction and writes `state.json` again without them. Your old file is kept as
`state.json.pre-sqlite` (a hard link, so it takes no extra space until the new `state.json` replaces it). If the
hub stops part way, the next start simply moves them again; nothing is counted twice.

Once you are happy with the new version you can delete `state.json.pre-sqlite`. It holds the same sealed
secrets as `state.json`, so keep it private while it exists.

## Going back to an older version

An older Dockup does not read `history.db`. Started on the same data folder it would show no build history. To go
back, stop the hub, copy `state.json.pre-sqlite` over `state.json` and start the older version. Changes made
since the upgrade are lost, so a backup made with the newer version and restored is usually the better way.

## Backups and moving

Backups keep the same format. With **Build history and audit log** on, the backup's state holds every build and
audit entry, read from the database, so any Dockup version can restore it. A restore deletes the folder's
`history.db` and the next start builds it again from the restored state. `dockup backup --plain` copies the
database with SQLite's `VACUUM INTO`, so the copy is consistent even while the hub writes. See
[Backups and moving](moving.md).

[Back to the docs](README.md)
