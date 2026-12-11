# 0021. Host gallery as a justified-row mosaic of equal square tiles

- Status: Accepted
- Date: 2026-12-10

## Context

The host sees an event's photos and videos in the gallery on the event page (C4). It was a fixed grid of 6 columns (4, 3 and 2 on narrower containers) with 8 px gutters and rounded corners, so tile size changed with the container and the page looked sparse for events with few photos. The owner asked for the dense, edge-to-edge look of a wedding photo wall (reference: the Wedtrove collage) and tried two previews:

- equal tiles on a cream ground with wide gutters and a cream ring that appears around the hovered tile;
- a mosaic of tightly packed tiles in rows that end flush with the right edge.

The owner chose the mosaic, with a row height of 200 px, a 3 px gutter that is easy to set to 0, square corners, and all tiles the same width and height. The upload list does not carry a photo's width and height (it has size, type and signed URLs), so tiles of different shapes are not possible yet.

## Decision

- `GalleryGrid` lays out its tiles in a CSS grid of equal columns (`auto-fill`, each at least the row height of 200 px, sharing the leftover width). Every row ends flush with both edges, and every tile in every row has the same size.
- Every tile is square (`Thumbnail` keeps `aspect-ratio: 1 / 1` and crops the picture to fit), so all tiles in a row have the same size.
- A short last row has the same tile size as the rows above and is left-aligned; it is not stretched.
- On narrow containers there are always at least 2 tiles per row: the tile basis is the smaller of the row height and half the container width minus the gutter.
- The look comes from design-system component tokens, set in `component-tokens.css`:
  - `--es-gallery-grid-row-height: 200px`;
  - `--es-gallery-grid-gap`, defaulting to the new base token `--es-space-0-75` (3 px). Setting it to `0` removes the gutter; this is a design-system change, since apps may not assign `--es-*` variables;
  - `--es-thumbnail-radius: 0`.
- Nothing else changes: selection (check circle and ring), the All/Photos/Videos filter, the hidden and video badges, header actions, and the empty state keep their behaviour.
- The `event-page` mockup shows the same layout (3 tiles per row in its 650 px gallery column, 3 px gutters, square corners, two tiles selected).
- Not chosen: the equal-tile grid with cream gutters and a hover ring (kept as a preview only).

## Consequences

- Photos look denser and fill the width at any container size; the number of tiles per row follows the width instead of fixed breakpoints.
- Every picture is cropped to a square. A true mixed-shape mosaic needs each upload's width and height from the API and the generated client; that needs its own decision when the owner asks for it.
- Changing the gutter or the row height is one token in the design system, followed by `make ds`.
- A page that shows few photos (one or two) shows them at the same tile size as a full page would and leaves empty space to the right.
