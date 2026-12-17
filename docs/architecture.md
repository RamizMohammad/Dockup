# Architecture

```
cmd/dockup     entrypoint + embedded web UI
internal/hub      HTTP API, auth, OAuth, queue, scheduler, agent link
internal/agent    remote worker
internal/runner   git + docker compose execution (shared by hub-local and agents)
internal/store    JSON state, encrypted secrets
internal/cron     5-field cron
packaging/ scripts/ Dockerfile docker-compose*.yml
```

State is one JSON file plus per-build log files: ideal for tens of servers and thousands of builds. A SQL backend is the natural next step beyond that.

[Back to the docs](README.md)
