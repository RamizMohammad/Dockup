# Dockup brand pack (v2, "Lift")

The mark is a lowercase **d** whose stem is an up arrow: dock + up. It sits on a lime tile with an ink glyph.
The app still uses the old logo in `cmd/dockup/web/brand/`; nothing here is wired in yet.

![Brand sheet](brand-sheet.png)

## Files

| Folder | What |
|---|---|
| `svg/` | `dockup-mark` (lime tile), `dockup-mark-ink` (ink tile, for lime or bright backgrounds), `dockup-mark-black` / `-white` (one-colour glyph), `dockup-logo` (light backgrounds), `dockup-logo-on-dark`, `dockup-logo-black`, `dockup-logo-white` |
| `png/` | The same logos as PNG (mark at 512 px, lockups at 8x) |
| `favicon/` | `favicon.svg`, `favicon.ico` (16/32/48), `icon-16` to `icon-512`, `apple-touch-icon.png` (180, full bleed), `maskable-192/512.png`, `site.webmanifest` |
| `social/` | `og-image` (1200x630), `github-social-preview` (1280x640), `readme-banner-dark` / `-light` (1280x320), SVG and PNG |
| `brand-sheet.svg/.png` | Colours, clear space, minimum size, type |

All text in the SVGs is outlined, so no fonts are needed to render them.

## Colours

| Name | Hex | Use |
|---|---|---|
| Lime | `#B4F02C` | Mark tile, active state, accents on dark |
| Ink | `#111318` | Glyph, wordmark on light |
| Night | `#0C0E13` | Dark surfaces |
| Indigo | `#4F46E5` | "up" in the wordmark on light, links, primary buttons |
| White | `#FFFFFF` | Wordmark on dark |

Status colours (emerald `#10C26E`, pink `#FF63EA`, yellow `#FFE135`) stay in the UI and never go in the logo.

## Rules

- **Clear space:** keep a quarter of the mark's height empty on every side of the mark and of the full logo.
- **Minimum size:** mark 16 px; full logo 20 px mark height (about 90 px wide). Smaller than that, use the mark alone.
- Don't recolour, rotate, outline or stretch the mark. On a lime or very bright background, use `dockup-mark-ink`.
- **Type:** wordmark and headings in Wix Madefor Display Bold; UI text in Inter; code and logs in JetBrains Mono (all SIL OFL, already in `cmd/dockup/web/fonts/`).

## Wiring it in later

```html
<link rel="icon" href="/brand/favicon.ico" sizes="any">
<link rel="icon" type="image/svg+xml" href="/brand/favicon.svg">
<link rel="apple-touch-icon" href="/brand/apple-touch-icon.png">
<link rel="manifest" href="/brand/site.webmanifest">
<meta property="og:image" content="/brand/og-image.png">
```
