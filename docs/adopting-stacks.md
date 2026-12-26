# Adopting running stacks

A server you add to Dockup often already runs apps with `docker compose up`. Instead of setting each one up
again, an admin can **adopt** a stack: Dockup makes a project from it with the same compose files and the same
compose project name. Nothing is redeployed, restarted or changed on the server. The containers keep running,
and the next deploy you start runs that same compose project through Dockup.

## How to adopt a stack

1. Open **Servers** and press **Running stacks** on the server's card (the server has to be online). The same
   list opens from **Find running stacks** at the top of *Source & Compose* when you add a project.
2. Dockup lists every Compose project with containers on that server, running or stopped, with its services,
   how many containers run and the compose files it was started with. Stacks Dockup already runs (projects and
   their pull request previews) are grouped at the end.
3. Press **Adopt** on a stack, choose the project name (the stack's name by default) and a folder if you like,
   then **Adopt as a project**. The new project opens.

Only hub admins can adopt stacks. Admins of selected projects (see [project access](authentication.md)) cannot,
because adopting makes a new project on a server.

## What the project gets

Dockup reads the labels Docker Compose puts on every container it starts:

| Compose label | Becomes |
|---|---|
| `com.docker.compose.project` | The project's compose project name (`-p`), fixed for good, so deploys update the same containers. |
| `com.docker.compose.project.config_files` | A **path** source: the first file is the compose path, any further files are layered after it with `-f`, in the same order. |
| `com.docker.compose.project.working_dir` | Compose's project folder. When it is not the folder of the first compose file, deploys pass `--project-directory` with it. |
| `com.docker.compose.project.environment_file` | The project's **env file**, when the stack was started with an `--env-file` other than the project folder's `.env` (newer Compose versions record this). |

The project's overview says it was adopted until its first deploy through Dockup, and *Configuration → Source*
shows the extra compose files and project folder kept from the stack.

What compose does not record has to be set by hand before the first deploy: **profiles** (`--profile`),
variables that were only exported in the shell that ran `docker compose up`, and inline env.

## Stacks that cannot be adopted

The list says why next to the stack:

- **Dockup's own stack** (the hub or the agent) is never offered.
- The stack was started from standard input (`docker compose -f - up`) or by a tool that did not record its
  compose files, so there is nothing on disk to deploy from.
- Its compose file is no longer on the server.

Dockup's own job helpers and load balancers are not stacks and are left out of the list.

## Containers and paths

- **Hub in Docker:** the compose folder does not need to be mounted into the Dockup container. Each deploy runs
  in a short-lived helper container that mounts the stack's folder at the same path. Extra compose files or a
  project folder outside that folder are only seen if they are mounted into Dockup at the same path, so keep a
  stack's files together where you can.
- **Agents:** remote servers list their stacks on request. An agent older than the hub does not know the request
  and does not answer; the panel then says to update it, which you can do from its server card.

## Undoing it

Deleting the project only removes it from Dockup: the containers keep running, and the stack shows up again
under **Running stacks**, ready to adopt.

[Back to the docs](README.md)
