# Architecture

```
cmd/dockup     entrypoint + embedded web UI
internal/hub      HTTP API, auth, OAuth, queue, scheduler, agent link
internal/agent    remote worker
internal/runner   git + docker compose execution (shared by hub-local and agents)
internal/store    JSON state, SQLite build history, encrypted secrets
internal/cron     5-field cron
internal/gitsync  branch-to-branch sync, git archives, S3 (SigV4) and Google Drive uploads
packaging/ scripts/ Dockerfile docker-compose*.yml
```

Configuration is one JSON file (`state.json`). Build history and the audit log are in a SQLite database (`history.db`, pure Go driver, no CGO), with only active and recent builds held in memory, so memory stays flat as history grows. Console logs are one file per build. See [Build history storage](build-history.md).

[Back to the docs](README.md)
