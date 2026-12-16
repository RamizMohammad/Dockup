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

## From source

```bash
go build -o dockup ./cmd/dockup      # Go 1.24+, zero third-party dependencies
./dockup serve
```

For every setting, see [Configuration](configuration.md).

[Back to the docs](README.md)
