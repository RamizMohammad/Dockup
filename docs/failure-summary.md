# Build failure summary

When a build fails, Dockup reads its log and picks out the likely cause, so you do not have to scroll
through hundreds of lines of build output. Simple rules do this on the hub: no outside or AI service sees the
log.

## Where it shows

- **Build page**: under *Failed* at the top, a *Likely cause* box shows the failing stage, the image build
  step (for example `web 4/6`), the failing command and its exit code, then a few log lines around the error.
  Click any of those lines, or **Show in log**, to jump to that line in the full log.
- **Failure alerts** (Telegram, Discord, Slack, email): a *Failed at* line with the step, command and exit
  code, and the same log lines under the reason. *Open in Dockup* opens the build with the log at the cause
  (`#/builds/<id>?line=<n>`).
- **JSON webhooks**: a `failure` object with `stage`, `step`, `command`, `exit`, `cause`, `line` and `lines`.
- The *How to fix* hint now also looks at these log lines, so known errors such as a port that is already
  taken get a hint even when the reason is only `compose up: exit status 1`.

## How the cause is picked

The rules look at the last 3,000 lines of the log, in the stage that failed:

1. **Command and exit code**: from Docker's build errors (`process "…" did not complete successfully: exit
   code: N`, `The command '…' returned a non-zero code: N`), the build step the error belongs to, or else the
   last command Dockup printed (`$ docker compose …`). Pre- and post-deploy hooks are named as such.
2. **Cause**: the latest line of the strongest kind found: first build failures (`failed to solve`), then
   explicit errors (`Error response from daemon`, `ERROR:`, `npm ERR!`, `fatal`, `panic`, `Traceback`), then
   lines with words such as *failed*, *denied*, *not found*, *no such file*, *timed out*. Dockup's own
   closing `==> FAILED` line and lines such as `0 errors` do not count.
3. **Context**: the earliest error line in the same run of output (often the real cause that the last line
   only repeats), with a couple of lines around it and around the cause, at most 12 lines.

Log lines are numbered the way the console numbers them, so the line numbers match what you see on the page.
The log is already masked, so the summary never shows a secret the log hides.

The summary is stored with the build when it fails. Builds that failed before this version have none.
