# Repositories with only a Dockerfile

Dockup deploys Docker Compose stacks, but many repositories only have a `Dockerfile`. For those, pick
**Dockerfile only** under *Configure → Source & Compose → How it deploys*. Dockup then writes a small compose
file for the Dockerfile at each deploy and deploys it like any other stack.

The compose file lives in Dockup's own work folder (`<data dir>/work/compose/<project>.yml` on the hub,
`<agent data dir>/compose/<project>.yml` on an agent). It is **never written into your repository or folder**.

Dockerfile mode works for git and path projects alike. For a path project, the path is the folder that holds the
Dockerfile.

## Finding it

When a project has no compose file but has a Dockerfile:

- the **pre-deploy check** says so and lists the Dockerfiles it found; pressing one turns on Dockerfile mode with
  that file, and
- a deploy that fails with *no compose file found* says that the repository has a Dockerfile and how to switch.

## Settings

| Setting | Default | What it does |
|---|---|---|
| Build context | `.` | Folder sent to the Docker build, relative to the repository root (or the path folder). |
| Dockerfile | `Dockerfile` | Relative to the build context, as in compose. |
| Container port | none | The port your app listens on inside its container. Leave it empty to publish nothing (a worker, a bot). |
| Host port | same as the container port | The port on the server that reaches it. Point your reverse proxy here. |
| Service name | `app` | The compose service name, as shown in logs and used by the load balancer and previews. |
| Restart policy | `unless-stopped` | `always`, `on-failure` or `no` also work. |

The written file looks like this, for container port 3000 on host port 8080 with env variables:

```yaml
services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:3000"
    env_file:
      - ${DOCKUP_ENV_FILE}
    restart: unless-stopped
```

The project's **Compose** tab shows the file the next deploy uses, with a copy button.

## Env variables

The project's env file and inline env reach the container through `env_file`. Dockup writes them to a file in
its work folder for the deploy and removes it afterwards; `DOCKUP_ENV_FILE` points at it. They are never written
as a `.env` beside the Dockerfile, because `COPY . .` in a Dockerfile would copy that file into the image. The
variables also work as `${VAR}` in the compose file, as for any project.

## Editing the compose file

Press **Edit it by hand** under the compose file in the settings to change it: add volumes, a healthcheck, a
second service, labels for your proxy. From then on Dockup deploys your text as it is and the fields above no
longer change it. **Use the written file** drops your edits and goes back to the generated one. Relative paths in
the file are relative to the repository root (or the path folder), because deploys pass it as compose's
`--project-directory`. Keep `${DOCKUP_ENV_FILE}` under `env_file` if the container needs the project's
variables.

Only admins of the project see a file edited by hand, as it may hold settings you consider private.

## Moving to a compose file later

Commit a `compose.yaml` to the repository, then switch *How it deploys* back to **Compose file**. The compose
project name stays the same, so the next deploy updates the same containers; keep the service name the same to
keep its container.

[Back to the docs](README.md)
