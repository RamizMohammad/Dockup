# Dockup asset pack v3 (final palette)

Logo: Dockhand in primary blue. His hard hat, the "up" in the wordmark and the outer ring on dark are primary blue `#2563EB`; his jacket is lime `#B4F02C` with blue vest stripes, so lime stays only as a small accent in the mascot. Ink `#101828`, night `#0B0F15`, badge field `#EFF4FF`.

All text in the SVGs is outlined, so no fonts are needed to render them.

## Folders

| Folder | What |
|---|---|
| `logo/` | Full logo (badge + wordmark) light and on-dark, compact logo (square mark + wordmark), wordmark alone, badge, square mark, one-colour black and white. SVG plus PNG (logos at 8x, badge 512/1024, marks 512). |
| `app-icon/` | `app-icon.svg` and PNG 1024/512/256/128 (rounded tile), `app-icon-full-bleed` 1024 for iOS and stores (no transparency). |
| `favicon/` | `favicon.ico` (16/32/48), `favicon.svg` (adds a faint edge in dark mode), `favicon-16` to `favicon-256`, `apple-touch-icon.png` (180), `android-chrome-192/512`, `maskable-192/512` + `maskable.svg`, `mask-icon.svg` (Safari pinned tab), `site.webmanifest`, `head-snippet.html`. |
| `social/` | `github-social-preview` 1280x640, `og-image` 1200x630, `readme-banner-light` / `-dark` 1280x320. SVG and PNG. |
| `dockerhub/` | `dockup-dockerhub-logo` (dark tile) and `-light` (white tile), SVG plus PNG 1000/400/120. |
| `icons/` | 81 UI icons. `svg/` one file per icon, `sprite.svg` (`<use href="#dk-deploy">`), `icons.js` (drop-in `ICONS_V3` map with the names app.js uses today as aliases), `icons.json`, and `status-color/light` and `dark` with the status icons in their palette colours. |

## Icons

- 24 px grid, 2 px padding, stroke 1.75, round caps and joins, `currentColor`. They read well at 16, 20 and 24 px.
- Groups: navigation (dashboard, projects, builds, logs, servers, credentials, users, settings, audit, guide, alerts, webhooks, stacks, activity, board), actions (deploy, rerun, rollback, stop, pause, play, update, add, edit, trash, copy, download, search, filter, external, link, more, logout, power, send, check, close), status (success, failed, warning, running, queued, cancelled, skipped, paused), and objects (container, image, compose, file, branch, commit, tag, variables, agent, loadbalancer, autoscale, cache, cpu, memory, globe, lock, shield, user, clock, history, calendar, eye, eyeoff, mail, chat, hash, info, help, sun, moon, list, chevrons, arrows).
- Status colours. Light: success `#059669`, failed `#DC2626`, warning `#D97706`, running `#2563EB`, queued `#848E9D`. Dark: `#10B981`, `#EF4444`, `#F59E0B`, `#3B82F6`, `#7A8596`.
- Brand marks (Google, GitHub, Slack, Discord, Telegram logos) are not redrawn; keep the official ones.
- The app's `.i` class sets its own stroke width; set it to 1.75 when swapping these in.

## Rules

- Clear space: a quarter of the badge's height on every side.
- Minimum size: badge 48 px; below that use the square mark, which works down to 16 px.
- On dark backgrounds use the `-on-dark` files.
- Don't recolour, rotate, crop or stretch the badge, and don't take Dockhand out of the ring.
