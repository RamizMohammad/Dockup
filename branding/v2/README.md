# Dockup brand pack (v2, "Dockhand")

The logo is Dockhand, a friendly dock worker in a lime hard hat and hi-vis vest, in a round badge next to the "dockup" wordmark.
For favicons, app icons and anything under 48 px, use the square mark: Dockhand's head on an ink tile.
The app still uses the old logo in `cmd/dockup/web/brand/`; nothing here is wired in yet.

![Brand sheet](brand-sheet.png)

## Files

| Folder | What |
|---|---|
| `svg/` | `dockup-badge` and `-on-dark` (the mascot badge), `dockup-mark` and `-on-dark` (square mark), `dockup-mark-black` / `-white` (one-colour head), `dockup-logo` and `-on-dark` (badge + wordmark), `dockup-logo-compact` and `-on-dark` (square mark + wordmark), `dockup-logo-black` / `-white` |
| `png/` | The same as PNG (badge at 512 and 1024, marks at 512, logos at 8x) |
| `favicon/` | `favicon.svg`, `favicon.ico` (16/32/48), `icon-16` to `icon-512`, `apple-touch-icon.png` (180, full bleed), `maskable-192/512.png`, `site.webmanifest` |
| `social/` | `og-image` (1200x630), `github-social-preview` (1280x640), `readme-banner-dark` / `-light` (1280x320), SVG and PNG |
| `brand-sheet.svg/.png` | Logo, mascot, colours, clear space, minimum size, type |

All text in the SVGs is outlined, so no fonts are needed to render them.

## Colours

| Name | Hex | Use |
|---|---|---|
| Lime | `#B4F02C` | Hard hat, vest stripes, accents on dark |
| Ink | `#111318` | Badge ring, outlines, wordmark on light |
| Night | `#0C0E13` | Dark surfaces |
| Indigo | `#4F46E5` | Jacket, "up" in the wordmark on light, links, primary buttons |
| Field | `#F3FBDF` | Inside the badge |
| Skin | `#F2C29B` | Mascot only |
| White | `#FFFFFF` | Wordmark on dark |

Status colours (emerald `#10C26E`, pink `#FF63EA`, yellow `#FFE135`) stay in the UI. The only pink in the logo is the soft cheek blush.

## Rules

- **Clear space:** keep a quarter of the badge's height empty on every side of the badge and of the full logo.
- **Minimum size:** badge 48 px; below that use the square mark, which works down to 16 px.
- On dark backgrounds use the `-on-dark` files: the badge gets a lime outer ring and the square mark a faint edge.
- Don't recolour, rotate, crop or stretch the badge, and don't take Dockhand out of the ring.
- **Type:** wordmark and headings in Wix Madefor Display Bold; UI text in Inter; code and logs in JetBrains Mono (all SIL OFL, already in `cmd/dockup/web/fonts/`).

## Wiring it in later

```html
<link rel="icon" href="/brand/favicon.ico" sizes="any">
<link rel="icon" type="image/svg+xml" href="/brand/favicon.svg">
<link rel="apple-touch-icon" href="/brand/apple-touch-icon.png">
<link rel="manifest" href="/brand/site.webmanifest">
<meta property="og:image" content="/brand/og-image.png">
```
