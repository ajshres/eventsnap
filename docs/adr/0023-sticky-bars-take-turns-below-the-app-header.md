# 0023. Sticky bars: the app header stays, one page bar at a time sits under it

- Status: Accepted
- Date: 2026-12-10

## Context

On long pages (the host gallery, C4) the header, the page's action bar (event name, Settings, Close uploads) and the gallery toolbar (filter, Select all, Actions) scrolled away, so the host lost the page actions and the selection controls. Stacking all three would use about 200 px of a laptop screen.

## Decision

- The app header is sticky on every page, at top 0, z-index 3, with an opaque surface background.
- Below it, only one bar is stuck at a time:
  - the page action bar sticks at `--es-header-height` inside the block that holds the page's top part (everything above the gallery), so it scrolls away when that block ends;
  - the gallery toolbar sticks at `--es-header-height` from the point where the gallery starts, so it takes the bar's place.
- The page action bar is the design-system part `PageActionBar` (z-index 2); the gallery toolbar is `GalleryGrid`'s header row (z-index 1). Both have an opaque canvas background so content does not show through.
- The hand-off needs no JavaScript and no shared height token: it comes from where the sticky bar's containing block ends. A page that uses `PageActionBar` must wrap everything above its gallery in one element and put the bar inside it.

## Consequences

- The host always sees at most two bars: the app header and one more.
- A page with a `GalleryGrid` and no action bar works as is: the toolbar sticks under the app header.
- Sticky cannot be tested in jsdom; it is checked in the browser.
