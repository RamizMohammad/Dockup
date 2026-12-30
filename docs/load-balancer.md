# Load balancer and autoscale

A project can run one of its services as **1 to 3 copies** behind a small load balancer on the project's
server. Copies start and stop with CPU load. It is off by default and set per project, on the project's
**Load balancer** tab (project admins).

## Settings

| Setting | What it does |
|---|---|
| Service to scale | The compose service name. |
| Port inside the container | The port that service listens on. |
| Load balancer port on the server | The host port the load balancer listens on. Point your domain or reverse proxy here. |
| Most copies | 2 or 3 (default 3). |
| Add a copy above CPU % | Average CPU per copy, 100 = one full core (default 70). |
| Remove a copy below CPU % | Default 20. |

Changes apply on the next deploy. Turning it off removes the load balancer on the next deploy.

## What the service needs

- No `container_name`, so more than one copy can exist.
- No published host port: remove its `ports:` line (`expose:` is fine). The load balancer publishes the port.
- No `network_mode: host`.
- Copies must be interchangeable: keep sessions and uploads in a database, Redis or a shared volume.

A deploy that breaks one of these rules fails with the reason, for example
`autoscale: service "web" publishes host port 3000 ...`.

## How it runs

- Each deploy creates every copy and keeps one running; the rest wait, stopped and ready.
- A copy starts when average CPU stays above the upper limit for 30 seconds, and stops after 5 minutes
  below the lower one, newest first. One change at a time, at least a minute apart.
- The load balancer is a `caddy:2-alpine` container named `dockup-lb-<stack>` on the stack's network. It
  needs no Docker socket and finds the running copies through Docker's DNS. Change the image with
  `DOCKUP_LB_IMAGE`.
- The tab shows the copies running, average CPU and the last change, live from the server every 10 seconds.
- The health check runs after the load balancer starts, so the health check URL can be its port
  (`http://127.0.0.1:<load balancer port>/health`) from the first deploy.
- Rollbacks, automatic ones too, go through the load balancer like any deploy.
- Backups keep the load balancer's state. The port may not overlap a pull request preview port range on the
  same server.

The design note is in [research/load-balancing-autoscale.md](research/load-balancing-autoscale.md).

[Back to the documentation](README.md)
