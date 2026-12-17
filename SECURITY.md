# Security Policy

Dockup drives the Docker daemon on your servers, so we take security reports seriously.

## Supported versions

Security fixes go into the latest release. Please upgrade before reporting, and run the same version on the hub
and its agents.

## Reporting a vulnerability

Please **do not open a public issue** for security problems.

Report it privately through GitHub: open the repository's **Security** tab and choose
**[Report a vulnerability](https://github.com/RamizMohammad/dockup/security/advisories/new)**.

Include what you can:

- the Dockup version and how it is installed (Docker, `.deb`, source)
- steps to reproduce, and what an attacker gains
- any logs or a proof of concept

You'll get an acknowledgement as soon as possible. Once a fix is released, the advisory is published with credit
to you unless you prefer otherwise.

## Hardening

See [docs/security.md](docs/security.md) for how to run Dockup safely: TLS in front, backing up `secret.key`, and
why access to Dockup is root-equivalent on the servers it manages.
