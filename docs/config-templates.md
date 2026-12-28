# Project templates and the .dockup folder

A project's settings as one file: download it blank (fill in the blanks) or
filled in from a project, edit it on your own machine, and upload it to create
or update a project. Or keep the same file in the repository as
`.dockup/dockup.yml` and load it from git.

The file is `dockup.yml` (see [Trigger rules and dockup.yml](trigger-rules.md#dockupyml))
with one more section, `project:`. One schema, so one file works for an upload,
for "Load from git" and for deploys.

## The plan in short

| Question | Answer |
|---|---|
| Format | YAML, `version: 1`. Deploy keys at the top (as before), everything else under `project:` |
| Where in git | `.dockup/dockup.yml` (or `.dockup/dockup.yaml`). The old `dockup.yml`, `dockup.yaml`, `.dockup.yml`, `.dockup.yaml` at the top still work; the `.dockup` folder wins when both exist |
| Secrets | Never in the file. Env values are always written empty, credentials and servers by name, notification webhooks not at all |
| Upload | Fills in the project form and lists every change. Nothing is saved until you press Save (or Create project) |
| Who | Uploading or loading for an existing project needs admin on that project; for a new project, a hub admin. Names are only looked up among the servers, credentials and projects you can use |
| Approvals and access | Saving runs every check a normal save runs (server and credential access, chains, approvals). Approvals still apply to every deploy. Who has access to a project is never in the file |
| Precedence | At deploy time: the deploy keys of `.dockup/dockup.yml` (when the project reads it) > the project's settings. An upload or "Load from git" only changes the form; what you save is what the project has |

## In the panel

- **Configure > Template** (top of the project form), or **From a file** on the
  Projects page for a new project.
- **Blank** shows every key with an empty line to fill in and a hint for each.
  **This project** (or **What is filled in** for a new one) shows the form's
  current values, unsaved changes included. Keys a deploy also reads from git
  are marked *git*.
- **Download** saves the file (`<project>.dockup.yml`), **Copy** copies it.
- **Upload a filled file** reads a `.yml` you picked. **Load from git** reads
  `.dockup/dockup.yml` from the branch of the repository set under Source,
  with the project's credential or GitHub App.
- The next screen lists each change (`project.server: staging → prod`), any
  warning, and **Fill in the form**. The form then shows the new values with a
  note at the top; check the sections and save. On an existing project,
  **Undo** puts the form back.

## Rules for the file

- A key that is left out, or left empty (`name:`), changes nothing. `""` sets an
  empty value (`health: {url: ""}` turns the health check off).
- Lists (`profiles`, `files`, `params`, `hook_secrets`, `alerts`, `registries`,
  `after`, `triggers`) replace the whole list when they are given.
- `env:` replaces the list of names: a name left out is removed. A name with an
  empty value (`DATABASE_URL:`) keeps the value saved in Dockup; type a value
  to change it in an upload. From git, values are never used, only names.
- `server`, `source.credential`, `registries`, `hook_secrets[].credential`,
  `alerts[].credentials` and `after` are names as shown in Dockup. An unknown
  or doubled name is a mistake that names the key.
- `source.github_app: true` picks the GitHub App installation of the
  repository's owner.
- The file is checked strictly: an unknown key or a wrong type is refused with
  its line, nothing is filled in.

```yaml
version: 1

# deploy settings: also read from .dockup/dockup.yml at each deploy
compose: deploy/compose.yaml
profiles: [web]
triggers:
  on: branch
  ignore: [docs/**, "*.md"]
health:
  url: http://web:3000/healthz
  timeout: 90
build:
  pull: true
timeout: 30
rollback: true

# project settings: only an upload or "Load from git" uses them
project:
  name: shop
  server: prod
  source:
    kind: git
    repo: https://github.com/acme/shop.git
    branch: main
    credential: acme-deploy-key
  env:
    DATABASE_URL:          # keeps the saved value
    LOG_LEVEL: info        # upload only; from git the value is not used
  approvals:
    required: true
  dockup_file:
    enabled: true          # deploys read the keys above from the repository
```

## At deploy time

- With **Read .dockup/dockup.yml from the source** on (or `dockup_file.enabled`
  in the file you uploaded), each deploy reads the file after the checkout, as
  described in [Trigger rules and dockup.yml](trigger-rules.md#dockupyml).
- The `.dockup` folder must be a real folder in the repository, not a link.
- The deploy never reads `project:`. Its build log says so in one line
  (`ignored project: name, server, env ...`), so committing the whole template
  is fine.
- Pushes that change `.dockup/dockup.yml` always deploy, as pushes that change
  `dockup.yml` did.

## Agents

Agents need this version to find `.dockup/dockup.yml` and to accept a file with
a `project:` section (an older agent reports it as an unknown setting and the
deploy fails). Agents update themselves when their version differs from the
hub's; one that does not can be updated with **Update agent** on the Servers
page. Uploads and "Load from git" run on the hub only.
