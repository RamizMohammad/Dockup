# Private registries and secrets in hooks

## Registry logins

A **Registry login** credential lets deploys pull private images, and build from private base images, without
running `docker login` on the server. Add one under **Credentials → Add credential → Registry login**:

| Registry | You enter |
|---|---|
| Docker Hub | your user name and a personal access token (Read-only is enough) |
| GitHub (ghcr.io) | your GitHub login and a classic token with `read:packages` |
| Amazon ECR | the registry (`123456789012.dkr.ecr.eu-west-1.amazonaws.com`), an access key ID and its secret key |
| Other registry | its host (`registry.example.com:5000`), a user name and a password or token |

For ECR the key needs `ecr:GetAuthorizationToken` and pull rights on the repositories. Before a deploy the hub
trades it for a 12-hour registry password, so the key itself never leaves the hub.

**Where it is used.** Under **Log in on**, pick every server or some servers: every deploy there logs in with it.
A project can also pick logins for its own deploys only, under **Configure → Build Steps → Registry logins**. When
the server and the project both have a login for the same registry, the project's wins.

**Check login** in the credential dialog signs in from the hub without pulling anything. A registry that only
your servers can reach may fail this check and still work for deploys.

**How it works.** For each deploy, pull, restart and rollback, the runner writes a docker client folder of the
run's own (a copy of the server's `config.json` with the logins added) and points `DOCKER_CONFIG` at it for
compose, builds and hooks. It is deleted when the run ends; the server's own `~/.docker` is never changed.
If the server's config uses a credential store (`credsStore`), that store is not used during the run, so other
private registries it holds need a registry login in Dockup too. Passwords are masked in the build log.

A login picked by the project that cannot be used (for example an ECR key that AWS turns down) fails the build
with the reason. A server-wide login that cannot be used is left out with a line in the log, and the deploy goes on.

## Secrets in hooks

A **Secret text** credential holds one value, such as an API key. Under **Configure → Build Steps → Hook
secrets**, give it an environment variable name: the pre- and post-deploy commands get it, as in

```sh
./scripts/notify-release.sh --token "$RELEASE_TOKEN"
```

Only the hooks see it: compose interpolation and the containers do not. Its value, and its URL-encoded and
base64 forms, are masked in the build log (values shorter than 4 characters are not). A name can't be one of
Dockup's reserved names or the name of a deploy parameter. Pull request previews skip hooks, so they get no
secrets.

## Access

Registry logins and secrets are hub-wide credentials that only hub admins add, edit and point at servers. A
project admin limited to some projects can pick only the ones their projects already use.

## Agents

Agents get the logins and secrets with each job. An agent older than the hub ignores them (the build log says so),
so update agents from **Servers** first.
