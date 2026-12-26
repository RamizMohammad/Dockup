# Backups and moving to another server

A Dockup backup is one encrypted file. Restore it on a fresh hub and that hub carries on where the old one
stopped: the same projects, servers, credentials, users (with their passwords, authenticator apps and passkeys),
settings, project icons and, if you choose, build history.

## What a backup holds

| Part | In the backup |
|---|---|
| Configuration (`state.json` without sessions), the instance key, project icons, load balancer state | Always |
| The hub's `DOCKUP_*` settings (URL, sign-in provider secrets), handed back as a ready `dockup.env` | Always |
| Build history and audit log (read from `history.db`) | On by default |
| Server files: env files, required files and path-mode compose folders your projects use, from every server | On by default |
| Build console logs | Off by default |
| Sessions, checkouts, your apps' volumes and databases | Never |

Server files skip `.git` folders and any folder over 200 MB. Agents that are offline when you make the backup
are named in its report. Agents have to run the hub's version for their files to be collected.

The whole file is encrypted with AES-256-GCM, with a key made from your passphrase (PBKDF2-SHA256, 600,000
rounds). Without the passphrase it cannot be opened, so keep the two together and safe.

## Making a backup

- **In the browser:** System Settings > Backup & move. Admins confirm with their authenticator code or password.
- **From the shell** (works while the hub runs): `docker exec -it dockup dockup backup --out /var/lib/dockup/hub.dockup`.
  Add `--logs`, `--no-history` or `--no-files` to change what goes in. From the shell, only the hub's own
  server files are collected; agents' files need the browser or the API.
- **With an API token** (an admin's): `curl -X POST -H "Authorization: Bearer dk_..." -d '{"passphrase":"...","history":true,"serverFiles":true}' "https://deploy.example.com/api/backup?download=1" -o hub.dockup`

## Moving the hub

1. On the old hub, open System Settings > Backup & move and press **Move this hub**. Scheduled and webhook
   builds stop there, so the two hubs never deploy at the same time. Let running builds finish.
2. Make a backup with server files on.
3. On the new server, start a fresh hub with the same compose file. On its first screen choose
   **Restore from backup**, enter the setup code from `docker logs dockup`, the file and the passphrase.
   Put the `dockup.env` it gives you in place (check `DOCKUP_URL`) and restart the hub if anything changed.
4. On the old hub, enter the new address under **Point agents to the new hub**. The old hub checks that the
   new one is the restored copy, then every connected agent saves the new address in its data folder and
   reconnects there. Agents that were offline follow when they next reach the old hub.
5. On the new hub, open **Finish move**: it shows which agents are back, files that are still missing, and
   what depends on the address. Press **Redeploy all** for the projects on the hub's own server, move your
   apps' data with your usual tools, then **Finish move** to turn scheduled and webhook builds back on.
6. Stop the old hub once every agent shows online on the new one.

Restoring behind nginx? Its default upload limit is 1 MB: raise `client_max_body_size`, or restore from the
shell. Copy the file into the data folder, then `docker compose stop` and
`docker compose run --rm -it dockup restore /var/lib/dockup/hub.dockup`, and start the hub again.

### If the address changes

Keeping the same domain and moving DNS changes nothing else. With a new domain, update by hand:

- the redirect URLs at GitHub, Google or your OIDC provider;
- the GitHub App's callback URL (Finish move updates its webhook URL for you);
- project webhooks (`/hooks/<id>`) saved in other repositories or services;
- passkeys, which only work on the domain they were made for: people sign in another way once and add a new one.

### An agent that missed the switch

`docker exec dockup-agent dockup agent set-hub https://new.example.com` and `docker restart dockup-agent`.
The saved address wins over `DOCKUP_HUB`. Agents older than this release follow only a changed `DOCKUP_HUB`.

## Moving an agent

Servers > the server's menu > **Move to another machine** walks through it:

1. Save the server's files on the hub (or rely on the last backup).
2. Start the agent on the new machine with the same `DOCKUP_HUB` and `DOCKUP_TOKEN` (or rotate the token).
3. When the new machine connects, it takes the server over, the old agent stops reconnecting, and the saved
   files are written to the same paths. Files already there are left alone.
4. Press **Redeploy all** on the server card.

## Copying the data folder by hand

Stop the hub, copy its data folder and your env file to the same paths on the new server, and start it. A hub
that finds itself on another server or in another folder starts with scheduled and webhook builds paused and
opens the same Finish move page. If the hub uses `DOCKUP_SECRET_KEY`, copy that value too: a hub whose key
does not open its saved secrets refuses to start rather than run with them unreadable.
`dockup backup --plain <empty folder>` makes a consistent copy even while the hub runs, including the build
history database (`history.db`). When you copy by hand, take `history.db` with the hub stopped, or the copy may
miss recent builds.
