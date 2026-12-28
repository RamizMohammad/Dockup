# Build slots and deploy chains

## Build slots per server

A small VPS can run out of memory when several stacks build at the same time. Each server, the hub's own
included, can cap how many builds run on it at once.

- **Set it:** Servers page, the server's **⋯** menu, **Build slots…**. Hub admins only. Empty or 0 means no limit
  (the default, as before). At most 64.
- **What waits:** deploys, rollbacks, restarts, pulls, stop/down and pull request previews each use a slot while
  they run. SCM polls never wait for a slot, since they only ask git whether the branch moved.
- **Order:** builds over the cap stay queued and start oldest first when a slot frees up. The build, the build
  queue and the server card say "waiting for a build slot on *server* (2 of 2 in use)".
- One build per stack still applies on top of this, as before.
- The hub decides when a build starts, so agents need no update. A queued build still fails if its server stays
  offline for 5 minutes; waiting for a slot does not count as offline.
- API: `PUT /api/servers/{id}/slots` with `{"slots": 2}` (admin). `GET /api/servers` shows `slots` and `slotWait`.

## Deploy chains

A project can deploy by itself after another project deploys successfully, like Jenkins' "build after other
projects are built". For example, deploy the frontend after the API.

- **Set it:** on the project that should follow, **Configure → Triggers & Scheduling → Deploy chain**, tick the
  projects it deploys after. The project page's Triggers card shows "Deploys after" and "Then deploys".
- **What starts it:** a successful deploy of the earlier project's saved branch, from any trigger. Rollbacks
  (automatic ones too), pull request previews, one-off branch deploys, restarts and failed, timed-out or cancelled
  deploys do not.
- **How it runs:** an ordinary queued deploy with trigger **deploy chain**, using the project's default parameters.
  It follows the project's own rules: approvals (it waits for an admin of that project if it requires approval),
  build slots, one build per stack, and Disabled (a disabled project is skipped). Its log and header say which
  deploy started it, and the earlier deploy's log lists what it queued.
- **No loops:** saving a chain that leads back to the same project is refused. A chain also stops after 10
  deploys in a row. While the hub is paused for a move, chains start nothing.
- **Access:** only admins of a project can set what it deploys after, and only to projects they can see. Links to
  projects an editor cannot see are kept when they save. Deleting a project removes it from every chain.
- API: the project's `after` field, a list of project IDs (`PUT /api/projects/{id}`; leave it out to keep the
  saved list).
