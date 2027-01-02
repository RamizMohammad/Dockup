<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="branding/v3/logo/svg/dockup-logo-on-dark.svg"><img src="branding/v3/logo/svg/dockup-logo.svg" alt="Dockup" height="64"></picture></p>

<p align="center"><b>Push-to-deploy for Docker Compose.</b><br>A self-hosted hub with a clean web UI, and a tiny agent for every other server.</p>

<p align="center">
  <a href="https://github.com/RamizMohammad/dockup/releases"><img src="https://img.shields.io/github/v/release/RamizMohammad/dockup?sort=semver" alt="Release"></a>
  <a href="https://github.com/RamizMohammad/dockup/actions/workflows/ci.yml"><img src="https://github.com/RamizMohammad/dockup/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/RamizMohammad/dockup" alt="License: MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/RamizMohammad/dockup" alt="Go version"></a>
  <a href="https://hub.docker.com/r/ramizmohammad/dockup"><img src="https://img.shields.io/docker/pulls/ramizmohammad/dockup" alt="Docker pulls"></a>
</p>

**Dockup is a self-hosted CI/CD tool for Docker Compose: push to GitHub, and it builds and deploys your stack.**
Point it at a git repository or a folder on a server, and you get live logs, one-click rollback, webhooks and
schedules. Agents dial *out* to the hub, so remote servers need no open ports.

[Features](#features) · [Why Dockup](#why-dockup) · [Requirements](#requirements) · [Quick start](#quick-start) · [Docs](docs/README.md)

## Features

- **Projects**: one Compose stack on one server, from a git repo/branch or a path on disk
- **Live console**: streaming logs folded by pipeline stage, with secrets masked
- **Triggers**: manual, git webhooks (GitHub, Gitea, GitLab), cron schedules and git polling
- **GitHub App**: pick repositories in one click and deploy on every push
- **Rollback**: redeploy any earlier successful commit, or go back by itself when the health check fails
- **Pull request previews**: a short-lived stack and link for every open pull request
- **Production approvals**: deploys that wait for a project admin to say yes
- **Load balancer**: one service as 1 to 3 copies, started and stopped by CPU load
- **Backups**: one encrypted file to restore the hub or move it, and its agents, to another server
- **Sync**: keep a branch in step with another repository, or zip it to S3 or Google Drive; several sources can share one target, each in its own branch or folder
- **Agents**: deploy to any Linux host with Docker over one outbound connection
- **Alerts**: Telegram, Discord, Slack, email or any JSON webhook
- **Team access**: local accounts or SSO (GitHub, Google, OIDC), passkeys and authenticator apps, admin / operator / viewer roles on all or chosen servers and projects, audit log
- **Secrets**: tokens, SSH keys and env encrypted at rest (AES-256-GCM)

## Why Dockup

- **Built for Compose**: no Kubernetes and no new file format. Your existing `docker-compose.yml` is the pipeline.
- **One small binary**: the same image runs as the hub or as an agent, with a pure Go build (no CGO) and build history in an embedded SQLite file, so memory stays flat as history grows.
- **No inbound ports on your servers**: agents connect out to the hub over one connection.
- **Jenkins-style jobs without the weight**: build history, parameters, triggers, credentials and audit in one
  clean UI. See the [feature comparison](docs/features.md).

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
Pull requests are welcome too; see [CONTRIBUTING.md](CONTRIBUTING.md). Please report security problems privately, as
[SECURITY.md](SECURITY.md) explains.

## License

Dockup is released under the [MIT License](LICENSE).
