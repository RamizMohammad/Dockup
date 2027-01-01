# Trigger rules and dockup.yml

Two ways to control deploys from the repository side, like Jenkins'
"build on tags" / "included regions" options and its Jenkinsfile.

## Trigger rules

Set under **Configure > Triggers & Scheduling > Trigger rules for pushes**.
They apply to webhook pushes (the project webhook and the GitHub App).

| Setting | What it does |
|---|---|
| Deploy on | `Pushes to the branch` (default), `Tags only`, or both |
| Tag patterns | `v*, release-*`. Empty means any tag |
| Only when these paths change | a branch push deploys only if a changed file matches one |
| Never for these paths | changed files that never count (`docs/**`, `*.md`) |

Patterns work like `.gitignore`: `*.md` matches at any depth, `docs/**` (or
`docs/`) is everything under `docs`, and a pattern with a slash starts at the
repository root.

- A push that the rules turn away is not deployed. It is listed under
  **Skipped pushes** under **Activity & Logs → Offline & skipped** and on the project's Configuration
  tab, with the reason ("no changed file counts under the path rules: docs/a.md").
- A tag deploy checks out that tag. The build shows the tag next to its number.
- Pushes that change `.dockup/dockup.yml` (or `dockup.yml`) always deploy, so new settings are read.
- If a push does not list every changed file (a new branch, a force push, or
  more commits than the git host sends), it deploys: the rules cannot be checked.
- Path rules only apply to branch pushes. Tags, **Deploy**, the API and
  schedules ignore them.
- With **Tags only**, git polling does not deploy new branch commits; it records
  a skipped push instead. **Deploy** still deploys the head of the branch, while
  restart, pull, stop and down keep the code of the commit that is running.
- GitLab: tick **Tag push events** on the webhook. GitHub and Gitea send tags
  with push events.
- A call to the webhook without a `ref` (curl from CI) still deploys the branch.

Agents need this version to deploy a tag by name. An older agent deploys the
commit the tag pointed to when the git host says which one.

## dockup.yml

Turn it on under **Configure > Source & Compose > .dockup/dockup.yml in the source**.
Each deploy then reads `.dockup/dockup.yml` (or `.dockup/dockup.yaml`) in the
repository, or in the folder for a path project, right after the checkout.
Without a `.dockup` folder it reads `dockup.yml` (or `dockup.yaml`,
`.dockup.yml`, `.dockup.yaml`) at the top, as before.

The same file can also hold a `project:` section with the rest of the
project's settings, so it doubles as a template to upload or to load from git.
A deploy ignores that section. See [Project templates](config-templates.md).

```yaml
version: 1
compose: deploy/compose.yaml     # relative to the repository root
profiles: [web, worker]          # or "web, worker"
triggers:
  on: tags                       # branch | tags | both
  tags: [v*]
  paths: [src/**, compose.yaml]
  ignore: [docs/**, "*.md"]
health:
  url: http://web:3000/healthz   # "" turns the health check off
  timeout: 90                    # seconds
hooks:                           # only if the project allows hooks from the file
  pre: ./scripts/migrate.sh
  post: docker image prune -f
build:
  pull: true
  no_cache: false
timeout: 45                      # minutes a build may run (0 = Dockup's default)
rollback: true                   # go back to the last good deploy if the health check fails
```

### Precedence

- A key in the file replaces the project's setting for it. A key left out keeps
  the setting made in Dockup. `triggers` replaces all trigger rules at once.
- A one-off cache choice from the Deploy menu wins over `build.no_cache`.
- The file can never set the server, env file or variables, credentials,
  required files, parameters, alerts, access or approvals. Approvals still
  apply to every deploy the file's rules let through.
- `hooks` run commands on the server, so they are ignored (with a line in the
  build log) unless **Let dockup.yml set the pre and post deploy commands** is on.
- A Dockerfile-mode project ignores `compose`.
- Pull request previews and other actions than deploy and restart do not read
  the file.

### Mistakes

The file is checked strictly: an unknown key, a wrong type or a bad value fails
the deploy before anything runs, and the log names the line
(`dockup.yml has a mistake, so nothing was deployed: line 3: unknown setting "helth"`).
The project page shows the mistake until a deploy reads a good file. Pushes
keep following the trigger rules of the last good file.

### When the file's trigger rules take effect

The code is only on the server, so the hub learns the file's trigger rules
from the deploy that read it: the newest deploy of the project's own branch or
of a tag. A one-off branch deploy, a rollback or a preview never changes them.
The project's Configuration tab shows which build read the file, what it set
and what it ignored, and admins can open the file there.

`timeout` and `rollback` are applied by the hub, so like the trigger rules they
take effect from the next build after a deploy reads the file.

### Not covered yet

Registry logins and hook secrets stay in Dockup (they are secrets). Build slots
are a server setting, and deploy chains link projects, so the file does not
set them.
