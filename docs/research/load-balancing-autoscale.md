# Load balancing and autoscaling: proof of concept

*Design note, December 2026. Prototype is on `main`, off by default.*

## Goal

Let one service of a project run as **1 to 3 copies** on its server, with traffic spread across the copies and a copy added when the service is busy. Not a cloud autoscaler: one server, one service per project, simple rules, nothing to install beyond one small proxy image.

## How it fits Dockup

Dockup deploys a Compose stack on one server, through the hub (its own server) or an agent (the others). The prototype keeps that shape:

- **Per project, per server.** A project opts in under *Build Steps & Lifecycle → Load balancing & autoscale (preview)* and names one compose service, the port it listens on inside its container, and the host port the load balancer should listen on.
- **The deploy job carries the setting.** `runner.Job` gains an optional `scale` field. Hubs and agents that do not know it ignore it, and projects without it run exactly as before.
- **The watcher runs where Docker is.** After a good deploy the runner on that server (hub or agent) starts a small watcher goroutine. Its setting is saved in `<data>/scale/<project>.json`, so it comes back when the hub or agent restarts or updates itself.
- **The hub shows what it sees.** Agents add the watcher's last reading to their regular ping; the hub reads its own directly. The project page shows, for example, `2 of 3 web copies · CPU 64% · port 8080 · CPU 82%: scaled web up to 2`.

## The load balancer: a Caddy container per stack

Options considered:

| Option | Why not / why |
|---|---|
| Reverse proxy built into the Dockup process | Dockup itself runs in a container, so it cannot open a new host port per project without being recreated. |
| Traefik with the Docker provider | Discovers copies on its own, but needs the Docker socket mounted into it, which is root on the server. |
| nginx | Needs a reload, or a resolver trick, to see new copies; no simple passive health handling for that case. |
| **Caddy `caddy:2-alpine`** | One small container, no Docker socket, re-reads the copy list from Docker DNS every 2 seconds. **Chosen.** |

Dockup starts `dockup-lb-<stack>` on the stack's own network, publishing the chosen host port. Its whole config is generated and passed in as an environment variable, so no file mount is needed:

```
reverse_proxy {
    dynamic a { name web  port 3000  refresh 2s  versions ipv4 }
    lb_policy least_conn
    lb_try_duration 5s
    fail_duration 10s
}
```

Docker's built-in DNS answers the service name (`web`) with the address of **every running copy**, so stopping or starting a copy is all it takes to remove it from or add it to the pool. The image can be changed with `DOCKUP_LB_IMAGE`.

## Making copies: create all, start some

On deploy, Dockup runs `docker compose up -d --build --remove-orphans --scale web=3`, so all copies exist with the same image, env and volumes. It then stops all but one. Scaling up is `docker start` of a stopped copy; scaling down is `docker stop -t 10` of the newest one.

Why this way rather than `compose up --scale N` on every change: compose needs the checkout, the env files and the project's decrypted secrets, which Dockup only keeps for the length of a build. Starting and stopping ready-made containers needs none of that, takes about a second, and can never deploy a different version by accident. A stopped container costs only disk.

While any job of the project runs (deploy, restart, stop, down), the watcher pauses, so it never fights compose.

## When it scales

Every 15 seconds the watcher reads `docker stats` for the running copies and averages their CPU (100% = one full core).

| Rule | Default |
|---|---|
| Copies | at least 1, at most 3 (setting: 2 or 3) |
| Add a copy | average CPU at or above 70% for 2 readings in a row (30 s) |
| Remove a copy | average CPU at or below 20% for 20 readings in a row (5 min), only if more than one runs |
| Cooldown | 1 minute after any change |
| Step | one copy at a time |
| Nothing running | left alone: someone stopped the stack on purpose |

Scaling up is quick and scaling down is slow on purpose, so a short spike adds capacity and a short lull does not take it away.

CPU is the only signal in the prototype. Request rate and latency would be better for web services that wait on a database; Caddy can expose them (`metrics` option, `caddy_http_request_duration_seconds`), which is the natural next step.

## Health and traffic

- Caddy's active health checks do not run on DNS-discovered upstreams, so the prototype relies on **passive** checks: a copy that refuses or errors is skipped for 10 seconds, and the request is retried on another copy for up to 5 seconds. A copy that is still starting is covered by that retry.
- The project's normal health check still runs after each deploy, with all copies up.
- Next step: wait until a started copy reports `healthy` (when its compose file has a `healthcheck:`) before counting it, and drain a copy before stopping it.

## Port conflicts and what cannot be scaled

Dockup checks the compose file (`docker compose config`) before the deploy and refuses, with the reason, when the service:

- **publishes a host port** (`ports: "3000:3000"`): only one container can hold it. Remove the `ports:` line (or use `expose:`); the load balancer publishes the host port instead.
- **sets `container_name`**: only one container can have that name.
- **uses `network_mode: host`**: copies would fight over the same port.

## Stateful services and sessions

Copies must be interchangeable. A service that keeps sessions, uploads or caches in its own memory or container filesystem will behave oddly behind the balancer (users logged out, files missing). Keep that state in a database, Redis or a shared volume. Databases and queues should never be scaled this way. Sticky sessions (`lb_policy cookie`) are a one-line change if needed, at the cost of uneven load.

## What the UI shows

- **Project settings:** the opt-in switch and six fields, with the limits above as hints.
- **Project page, Checks & hooks card:** an *Autoscale* row with running copies, average CPU, port and the last decision.
- **Deploy log:** a `scale` stage saying the load balancer is up and how many copies run.

## Limits of the prototype

- One server: copies run on the project's server only; no spreading across servers.
- One service per project, at most 3 copies, CPU only.
- No draining: a stopped copy gets 10 seconds to finish its requests.
- Turning it off, `stop` and `down` remove the load balancer; the extra stopped copies are removed by the next deploy (`--remove-orphans` does not touch them, a plain redeploy without `--scale` does).
- Not tested against a real Docker daemon yet: the code compiles and the paths are written to fail loudly with a reason.

## How to try it

1. In a stack's compose file, take the `ports:` line off the web service (keep the service's port with `expose:` if you like).
2. In the project, open *Build Steps & Lifecycle*, switch on *Load balancing & autoscale*, and set the service (`web`), its container port (`3000`) and a free host port (`8080`).
3. Deploy. The log shows a `scale` stage; `docker ps` shows `dockup-lb-<stack>` and three `web` containers, two of them stopped.
4. Put load on `http://<server>:8080` (for example `hey -z 2m -c 50 http://<server>:8080/`) and watch the *Autoscale* row: a second copy starts after about 30 seconds, a third a minute later, and they stop again 5 quiet minutes after the load ends.
