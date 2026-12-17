# Contributing to Dockup

Thanks for helping make Dockup better. Bug reports, ideas, docs fixes and code are all welcome.

## Before you start

- **Bugs and ideas**: open an [issue](https://github.com/RamizMohammad/dockup/issues/new/choose) using the bug or
  feature form. Search existing issues first.
- **Security problems**: do not open a public issue. See [SECURITY.md](SECURITY.md).
- **Larger changes**: open an issue first so we can agree on the approach before you write code.

## Development setup

Dockup is one Go binary with an embedded web UI and **zero third-party Go dependencies**.

```bash
git clone https://github.com/RamizMohammad/dockup.git && cd dockup
go build -o dockup ./cmd/dockup     # Go 1.24+
./dockup serve                      # hub on :8100 by default
```

You need Docker with the Compose plugin to run real deploys. The web UI lives in `cmd/dockup/web/` (plain
JavaScript and CSS, no build step). See [docs/architecture.md](docs/architecture.md) for how the code is laid out.

Before you open a pull request:

```bash
go vet ./...
go test ./...
node --check cmd/dockup/web/app.js
```

## Pull requests

- Keep each pull request focused on one change.
- Keep commit messages short and descriptive.
- Add or update tests for behaviour changes, and update the docs in `docs/` when you change how something works.
- Keep the zero-dependency rule: no new third-party Go modules or UI frameworks without discussing it first.
- Fill in the pull request template.

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE) and that you
follow the [Code of Conduct](CODE_OF_CONDUCT.md).
