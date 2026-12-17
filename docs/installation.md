# Install

## Docker (hub)

```bash
docker compose pull                 # ramizmohammad/dockup from Docker Hub
docker compose up -d                # http://localhost:8100
docker logs dockup               # shows the one-time setup code for the first admin
```

Edit `docker-compose.yml` first: the data dir and stacks dir are bind-mounted at the **same path** inside and outside the container (required, because compose resolves relative bind mounts on the host).

## apt / .deb (Debian, Ubuntu; amd64 + arm64)

```bash
sudo apt install ./dockup_0.3.0_amd64.deb     # starts the hub on :8080 and prints the setup code
```

Host your own apt repo from the built packages (see [`scripts/make-apt-repo.sh`](../scripts/make-apt-repo.sh)), then clients do:

```bash
echo 'deb [trusted=yes] https://YOUR-HOST/apt ./' | sudo tee /etc/apt/sources.list.d/dockup.list
sudo apt update && sudo apt install dockup
```

Sign it for production: `GPG_KEY=<id> scripts/make-apt-repo.sh`, publish `dockup.gpg`, and use `[signed-by=/usr/share/keyrings/dockup.gpg]`.

Config: `/etc/dockup/dockup.env`. Logs: `journalctl -u dockup`.

## Add another server

In the UI: **Servers → Add server** shows a ready-to-paste command containing the token. Either:

```bash
# docker
DOCKUP_HUB=https://deploy.example.com DOCKUP_TOKEN=dks_xxx docker compose -f docker-compose.agent.yml up -d

# apt
sudo apt install ./dockup_0.3.0_amd64.deb
sudoedit /etc/dockup/agent.env           # DOCKUP_HUB and DOCKUP_TOKEN
sudo systemctl disable --now dockup      # optional: this machine is only an agent
sudo systemctl enable --now dockup-agent
```

## Update an agent

When an agent's version differs from the hub's, its card on **Servers** shows **Update to vX**. The agent pulls `<its image>:<hub version>` (for example `ramizmohammad/dockup:v4.6`) and starts a short-lived helper container that recreates the agent with the same settings, mounts, environment and networks on the new image. If the pull fails, the current agent keeps running; if the new container does not start, the helper puts the old one back. Deploys to that server wait in the queue while it restarts.

- The hub also does this by itself: when an agent runs an older version than the hub, the hub updates it as soon as no builds are queued or running on that server. It tries once per hub version, so a failed update is not repeated in a loop (use **Try again** on the card). Turn it off with **Auto-update agents** at the top of the Servers page. It never downgrades an agent that is newer than the hub.
- The hub's version must exist as an image tag, so push `ramizmohammad/dockup:<version>` (not only `latest`) for every release.
- Agents from before this feature need one manual update on their server first:

  ```bash
  docker compose -f docker-compose.agent.yml pull && docker compose -f docker-compose.agent.yml up -d
  ```

- Agents installed with apt update with `sudo apt upgrade dockup`.

## From source

```bash
go build -o dockup ./cmd/dockup      # Go 1.24+, zero third-party dependencies
./dockup serve
```

For every setting, see [Configuration](configuration.md).

[Back to the docs](README.md)
