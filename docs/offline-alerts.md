# Server and service offline alerts

Dockup tells your alert channels once when a server or a service goes down, and once when it is back,
with how long it lasted. It only uses what Dockup already sees: whether a server's agent reports to the
hub, and the state of the containers of each project's stack. It is not a monitoring system: there are no
metrics, URL checks or status pages. Keep your own monitoring (Beszel, Uptime Kuma, Grafana) for those.

## What counts as down

| | Counts as down when | Default grace period |
|---|---|---|
| **Server** | Its agent is not connected, or is connected but stopped sending its 30 second report for 2 minutes, or Docker on it cannot be reached. The hub's own server only counts as down when Docker on it cannot be reached. | 2 minutes |
| **Service** | One of its containers keeps restarting (Docker shows it restarting, or it restarted 3 times in 5 minutes) or is unhealthy, or none of its containers runs: it exited with an error, never started, is paused, or was removed outside Dockup. | 1 minute |

A container that exited with code 0 finished its job (an init or migration service) and is fine. Spare
copies that the [load balancer](load-balancer.md) keeps stopped are fine too: a service with at least one
running, healthy container is up.

A server or service has to stay down for the whole grace period before it counts, so a quick restart or
a short network drop sends nothing. Each outage sends one message when it starts and one when it ends.

## When Dockup stays quiet

- While Dockup runs a deploy, restart, rollback or any other build of the project, and for 45 seconds after.
- After **Stop** or **Down** from Dockup, until the project's next deploy or restart.
- While an agent updates itself (the **Update agent** button or automatic agent updates).
- After the hub restarts, agents get the grace period to reconnect before they count as offline.
- While a server is offline, its services are not judged: the server's alert covers them.
- After the hub was moved (**Move this hub**), the old hub sends nothing.

## Setting it up

1. Save a Telegram, Discord, Slack or email credential on the **Credentials** page, if you have none.
2. In a project, open **Configure → Retention & Alerts** and, on an alert channel, tick
   **Server or service down** and **Back online**. New channels tick both. Press **Send test** to check it.
3. Optional, per project: under **Offline alerts** on the same page, turn service alerts off or change the
   grace period (in minutes).
4. Optional, per server: **Servers → ⋯ → Offline alerts…** turns server alerts on or off, sets the grace
   period and picks saved credentials that get the server's alerts beside the channels of its projects.
   This is how a server with no projects gets alerts.

A server alert goes to the channels of every project on that server that send on **Server or service
down**, and to the credentials picked for the server. Each credential gets one message, however many
projects use it. Services of one project that go down together come in one message.

## Where you see it

- **Servers**: the card says offline with the reason, how long, and whether an alert went out. The
  **Offline alerts** line shows the setting.
- **Project page and project cards**: down services are named, with the reason.
- **Dashboard**: a line at the top says what is down now and links to it.
- **Activity & Logs**: **Live now** lists what is down now; **Offline & skipped** lists what is down now and
  what came back recently.
- **Audit trail**: `server.offline`, `server.online`, `service.down` and `service.up`, by `system`.

## Agents

Service alerts need agents of the version that added them, because the agent sends its containers'
states with its report. Older agents still get server alerts; their server card says they are too old for
service alerts until they are updated (automatic agent updates do this by themselves).

## What a message holds

- Server down: the server, its host, the reason, since when, and the projects on it.
- Server back: how long it was offline.
- Service down: the project, the server and each service with its reason, for example
  `exited with code 1` or `keeps restarting`.
- Service back: each service and how long it was down.

With `DOCKUP_URL` set, messages have an **Open in Dockup** link to the server list or the project.

[Back to the docs](README.md)
