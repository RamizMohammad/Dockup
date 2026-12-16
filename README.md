<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="branding/v2/svg/dockup-logo-on-dark.svg"><img src="branding/v2/svg/dockup-logo.svg" alt="Dockup" height="64"></picture></p>

<p align="center"><b>Push-to-deploy for Docker Compose.</b><br>A self-hosted hub with a clean web UI, and a tiny agent for every other server.</p>

Point Dockup at a git repository or a folder on a server, and it builds and deploys your Compose stack with live logs,
one-click rollback, webhooks and schedules. Agents dial *out* to the hub, so remote servers need no open ports.

## Features

- **Projects**: one Compose stack on one server, from a git repo/branch or a path on disk
- **Live console**: streaming logs folded by pipeline stage, with secrets masked
- **Triggers**: manual, git webhooks (GitHub, Gitea, GitLab), cron schedules and git polling
- **GitHub App**: pick repositories in one click and deploy on every push
- **Rollback**: redeploy any earlier successful commit
- **Agents**: deploy to any Linux host with Docker over one outbound connection
- **Alerts**: Telegram, Discord, Slack, email or any JSON webhook
- **Team access**: local accounts or SSO (GitHub, Google, OIDC), admin / operator / viewer roles, audit log
- **Secrets**: tokens, SSH keys and env encrypted at rest (AES-256-GCM)

## Requirements

- A Linux server (amd64 or arm64) with Docker Engine and the Docker Compose plugin
- Docker Desktop on macOS or Windows also works, see [Configuration](docs/configuration.md#compose-file-variables)
- A public HTTPS address if you want the GitHub App, SSO or webhooks

## Quick start

**1. Start the hub**

```bash
git clone https://github.com/RamizMohammad/dockup.git && cd dockup
docker compose up -d        # http://localhost:8100
docker logs dockup          # prints the one-time setup code
```

Open `http://<server>:8100`, enter the setup code, create the admin account and follow the guide.

**2. Add another server (optional)**

In the UI, go to **Servers → Add server** to get a token, then on the remote host:

```bash
DOCKUP_HUB=https://deploy.example.com DOCKUP_TOKEN=dks_xxx docker compose -f docker-compose.agent.yml up -d
```

The agent connects out to the hub and shows up online within seconds.

Prefer a `.deb` package or building from source? See [Installation](docs/installation.md).

## Documentation

Everything else lives in [docs/](docs/README.md): configuration, the GitHub App, SSO, webhooks and the API,
security notes and the changelog.

## Contributing

Bug reports and feature requests are welcome in [Issues](https://github.com/RamizMohammad/dockup/issues).
Pull requests are welcome too; for larger changes, please open an issue first.
