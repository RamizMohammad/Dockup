# Dockup: RAM footprint and ease of use

*Research note, December 2026. Measured on Dockup `main` at commit 94ed4e1 (v4.2).*

## Summary

- **Dockup is already small.** A fresh hub uses about **11 MB** of RAM and a connected agent about **10 MB**. The tools it competes with ask for **1 to 2 GB** (Coolify, Dokploy, CapRover, Dokku), **200 MB** (Woodpecker) or **8 to 16 GB** (GitLab).
- **Build history is the weak spot.** Every build record lives in one `state.json` file. The hub keeps all of it in memory and writes the whole file again after every change. With 20,000 stored builds the hub uses **157 to 250 MB**, and with 50,000 it uses **475 to 583 MB**.
- **The fix is structural, not tuning.** Moving build history and the audit log out of `state.json`, and writing less often, should keep Dockup near its 11 to 20 MB baseline at any history size. A default Go memory limit is a cheap safety net in the meantime.

## How this was measured

- Binary built the same way as the `Dockerfile` (`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`), Go 1.27.5, linux/amd64, on a 4 vCPU, 16 GB Linux sandbox.
- RAM is resident memory (`VmRSS`) and peak resident memory (`VmHWM`) from `/proc/<pid>/status`, shown in MiB (written MB).
- The sandbox had no Docker daemon, so **no real deploys ran**. Build history was synthetic: realistic build records (6 stages each) written into `state.json` before starting the hub.
- Store costs come from a Go test that loads and saves the real `internal/store` code.
- Image sizes are compressed sizes reported by Docker Hub for `ramizmohammad/dockup:latest` and `docker:cli`.

Competitor figures are **vendor-stated minimums** unless the table says "measured". A stated minimum includes the vendor's own database, proxy and headroom, so it is not a like-for-like measurement.

## Dockup today

| What | Result |
|---|---|
| Binary size | 9.7 MB (9,683,104 bytes) |
| Embedded web UI | 474 KB raw (`app.js` 318 KB, `style.css` 157 KB), 123 KB if gzipped |
| Docker image, compressed | 64.6 MB amd64, 59.6 MB arm64. The `docker:cli` base alone is 59.6 MB and 55.5 MB, about 92% of the image |
| Third-party Go modules | None (`go.mod` has no `require` lines) |
| Hub, fresh start, idle | 10.7 MB RSS, 9 threads |
| Hub after 3,000 UI and API requests (32 at a time) | 16.2 MB RSS |
| Agent connected to the hub, idle | 10.4 MB RSS |

### How build history drives memory

Hub process, RSS after start and peak after 10 state writes plus build-list reads:

| Projects × builds kept | Total builds | `state.json` | RSS after start | Peak RSS |
|---|---|---|---|---|
| 20 × 50 (default retention) | 1,000 | 1.2 MB | 19.1 MB | 22.8 MB |
| 20 × 1,000 | 20,000 | 23.2 MB | 157 to 193 MB | 224 to 250 MB |
| 50 × 1,000 (maximum retention) | 50,000 | 58.0 MB | 474 MB | 583 MB |

The 20,000-build case was run twice, so it shows a range.

Store test (same build records plus 5,000 audit entries):

| Total builds | Heap held by state | One state write | Memory allocated per write |
|---|---|---|---|
| 1,000 | 1.7 MB | 13 ms | 6.5 MB |
| 2,500 | 3.4 MB | 25 ms | 11.8 MB |
| 20,000 | 22.5 MB | 154 ms | 114 MB |
| 50,000 | 55.2 MB | 385 ms | 260 MB |

**What this shows.** The data itself is small: 20,000 builds need 22.5 MB of heap. The process still uses 7 to 9 times that, for three reasons in the code:

1. `store.Open` reads the whole `state.json` and decodes it in one go, so start-up briefly holds the file, the decoder's work and the result.
2. `store.Flush` re-encodes the entire state with `json.MarshalIndent` on every change. A deploy reports each stage starting and ending, so one deploy can cause up to about 15 writes (coalesced every 150 ms). At 20,000 builds that is up to roughly 1.7 GB of short-lived allocation per deploy.
3. `listBuilds` and `dashboard` build a view for every stored build, then keep only the first 50. Request cost grows with history, not with the page.

Go keeps freed memory for a while before returning it to the OS, so these spikes show up as a high steady RSS.

## How competitors compare

| Tool | What runs | RAM figure | Type | Source |
|---|---|---|---|---|
| **Dockup hub** | One Go binary | 10.7 MB idle, 19 MB with 1,000 builds | Measured (this note) | Above |
| **Dockup agent** | Same binary | 10.4 MB idle | Measured (this note) | Above |
| Woodpecker CI | Go server + agent | Server 200 MB, agent 32 MB, excluding OS and pipelines | Stated minimum | [Woodpecker docs][wp] |
| Jenkins | Java controller | 256 MB minimum, 4 GB+ for a small team | Stated minimum | [Jenkins Linux install][jk] |
| Jenkins | Java controller | "Less than 600MB" in `top` after heap settings | Measured by a Jenkins maintainer, 2023 | [Jenkins community][jkc] |
| CapRover | Node.js + nginx + Docker Swarm | 1 GiB RAM, 5 GiB disk | Stated minimum | [CapRover docs][cr] |
| Dokku | Bash + plugins | 1 GB (Docker scheduler), 2 GB per node (k3s) | Stated minimum | [Dokku docs][dk] |
| Coolify | PHP app + Postgres + Redis + realtime server | 2 GB RAM, 2 cores, 10 GB disk | Stated minimum | [Coolify docs][cf] |
| Dokploy | Node.js app + Postgres + Redis + Traefik | 2 GB RAM, 30 GB disk | Stated minimum | [Dokploy docs][dp] |
| GitLab (with GitLab CI) | Full DevOps platform | 16 GB baseline, 8 GB in constrained setups | Stated baseline | [GitLab docs][gl] |

Two more data points matter for stability. Coolify says it *can* run on 512 MB but does not recommend it, and an example 4 GB production server it describes averaged 2.6 GB in use ([Coolify docs][cf]). Portainer documents a memory leak in its Edge Agent from 2.21.3 up to 2.26, where usage "climbs again over time" until a restart ([Portainer docs][pt]). Low idle memory is only half the story; memory has to stay flat over weeks.

**Where Dockup stands.** At default retention Dockup's control plane is about 10 times lighter than Woodpecker's stated minimum and about 50 to 100 times lighter than the 1 to 2 GB the PaaS tools ask for. That lead disappears once a user keeps hundreds of builds per project, which is exactly what a long-running install does.

## Optimization plan, in priority order

*Update, December 2026: item 1 is done, with an embedded SQLite database (`history.db`) instead of JSON Lines files, so lists, filters and lookups stay fast. See [Build history storage](../build-history.md). The figures above were not measured again yet.*

| # | Change | Expected impact |
|---|---|---|
| 1 | **Move build history and the audit log out of `state.json`.** Append finished builds to one JSON Lines file per project (keeps zero dependencies), keep only queued, running and the last ~20 finished builds per project in memory, and read older pages from disk on request. | `state.json` becomes settings only. RSS should stay close to the 11 to 20 MB baseline whatever the history size (estimate: the 1,000-build case needs only 1.7 MB of heap). Start-up becomes instant. |
| 2 | **Write less, and write cheaper.** Keep stage updates in memory and persist on build start and finish (`Mutate` already supports volatile changes). Use `json.Marshal` instead of `MarshalIndent`. | Measured at 20,000 builds: `Marshal` takes 73 ms and allocates 35 MB versus 140 ms and 66 MB for `MarshalIndent`. Fewer writes per deploy (about 15 down to 2 or 3) multiplies that. |
| 3 | **Set a default soft memory limit.** Add `ENV GOMEMLIMIT=96MiB` to the image (overridable), as described in the [Go 1.19 runtime notes][go119]. | Measured at 20,000 builds with `GOMEMLIMIT=64MiB`: steady RSS 61 to 91 MB instead of 212 to 213 MB, peak 129 MB instead of 250 MB. Costs some GC CPU near the limit, so it is a safety net, not the fix. |
| 4 | **Make list endpoints cost what they return.** Sort and slice before `buildViews`; keep a per-project index so `dashboard` does not scan every build for every project. | Request allocations follow the page size (50) instead of total history. |
| 5 | **Compress and cache the UI.** Pre-gzip `app.js` and `style.css` at build time and send an `ETag` so the browser gets `304 Not Modified`. Today every page load downloads 474 KB with `Cache-Control: no-cache` and no validator. | 74% less to download (474 KB to 123 KB), near zero on repeat visits. Helps users on slow links and small VPS bandwidth plans. |
| 6 | **Guide retention.** The project form allows up to 1,000 builds. Show the estimated memory and disk next to the field, and suggest 50 to 200. | Stops users from walking into the 500 MB case by accident. |

Keep what already works: one static binary, no third-party Go modules, no database server, build logs streamed to files on disk instead of memory, and a 5,000-entry cap on the audit log. The image size is mostly the Docker CLI, Compose and Buildx that deploys need, so there is little to gain there.

## Stability and ease of use

What the code already does well: state writes are atomic (`fsync` then rename), the container has a health check, the first admin is protected by a one-time setup code, and agents connect outbound and reconnect with back-off, so remote servers need no open ports.

Recommendations:

1. **Survive a bad state file.** `store.Open` refuses to start if `state.json` does not parse. Keep the last good copy (`state.json.bak`) and fall back to it with a clear log line, so a disk problem never locks the user out.
2. **Show memory in the product.** Add hub RSS, heap and `state.json` size to System Settings and to a `/metrics` endpoint. Users of small VPS plans care about this number, and it turns Dockup's lead into something they can see.
3. **Add a soak test to CI.** Start the hub with 20,000 synthetic builds, run a few hundred requests, and fail the build if RSS passes a budget (for example 64 MB). This catches regressions like the Portainer leak above before release.
4. **Publish a requirements line.** Competitors lead their docs with 1 to 2 GB. After items 1 to 3 land and a real Docker deploy is measured, Dockup can honestly state something like "Dockup itself needs under 64 MB; plan RAM for Docker and your apps".
5. **Keep setup to one command.** CapRover's install is three shell commands on the server ([CapRover docs][cr]). Dockup's is `docker compose up -d` plus the setup code from the log. Printing the sign-in URL and setup code together in that first log line would make the first run even shorter.

## Limits of this study

- No Docker daemon was available, so no real build or deploy ran; figures cover Dockup's own process, not Docker, Compose or the apps it deploys.
- Build history was synthetic. Real records with parameters and failure reasons will be slightly larger.
- Competitor figures are mostly vendor minimums. A fair head-to-head would install each tool on the same 1 vCPU, 1 GB VM and measure idle and under load.
- RSS varies run to run; ranges are shown where runs differed.

## Sources

- [Coolify installation and requirements][cf]
- [Dokploy installation][dp]
- [CapRover getting started][cr]
- [Dokku documentation][dk]
- [Jenkins on Linux: hardware requirements][jk]
- [Jenkins hardware recommendations][jkh] (controllers range from 200 MB to 70+ GB)
- [Jenkins community thread with measured memory][jkc]
- [Woodpecker deployment overview][wp]
- [GitLab installation requirements][gl]
- [Portainer Edge Agent memory FAQ][pt]
- [Go 1.19 runtime: soft memory limit][go119] and [design proposal][gomem]
- [Docker Hub: ramizmohammad/dockup][dh]

[cf]: https://coolify.io/docs/get-started/installation
[dp]: https://docs.dokploy.com/docs/core/installation
[cr]: https://caprover.com/docs/get-started.html
[dk]: https://dokku.com/docs
[jk]: https://www.jenkins.io/doc/book/installing/linux/
[jkh]: https://www.jenkins.io/doc/book/scaling/hardware-recommendations/
[jkc]: https://community.jenkins.io/t/jenkins-on-small-environment-taking-too-much-ram-too-much-processes/3975
[wp]: https://woodpecker-ci.org/docs/administration/deployment/overview
[gl]: https://docs.gitlab.com/install/requirements/
[pt]: https://docs.portainer.io/portainer-documentation/sts/faqs/troubleshooting/agents-and-environment-management/why-is-my-portainer-edge-agent-using-a-large-amount-of-memory
[go119]: https://go.dev/blog/go119runtime
[gomem]: https://go.googlesource.com/proposal/+/refs/heads/master/design/48409-soft-memory-limit.md
[dh]: https://hub.docker.com/r/ramizmohammad/dockup
