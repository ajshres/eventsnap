# Changelog

Changes to `@eventsnap/design-system`, following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Every change adds an entry here; breaking changes are listed under Breaking.

## Unreleased

### Changed

- `GalleryGrid` cells use `content-visibility: auto` with a square `aspect-ratio`, so tiles far off-screen are not rendered; layout and sizes are unchanged.
- `Thumbnail` selection circle: on an unselected tile the check mark now shows (white on the dark circle) while the tile is hovered (hover devices only) or its checkbox has keyboard focus; hidden at rest, selected tiles unchanged (T-223)

### Added

- `Pagination` molecule: Previous and Next secondary buttons with a polite-live status text between them in a named `nav`; props `page`, `pageCount`, `onPageChange`, `labels`; Previous disabled on page 1, Next on the last page, renders nothing when `pageCount` is 1 or less; First page, Middle page, Last page and Single page stories (T-240)

- `Thumbnail` with `kind: "video"` shows a static placeholder (neutral tile with a large play mark) instead of an `<img>`, so its `src` is never loaded; the duration badge stays; photos unchanged; the Video story shows it (T-228, ADR 0022)

- `GalleryGrid` and `Thumbnail` become a justified-row mosaic: tiles stay square, rows fill the width with a 3px gutter, a short last row is not stretched, at least 2 tiles per row on narrow containers, square corners; new tokens `--es-space-0-75`, `--es-gallery-grid-row-height`, `--es-gallery-grid-gap`, `--es-thumbnail-radius`; ManyPhotos, Gutter3px, NoGutter and Narrow360 stories (T-220, ADR 0021)

- `DataTable` organism: accessible table with `caption`, `columns` (`key`, `header`, `align` "start" | "end"), `rows` and `emptyText`; header row, divider between rows without zebra striping, end-aligned numeric columns, scrolls sideways inside its own box; Accounts and Empty stories (T-200)

- `paper` on `PrintCard` adds "a4" and "letter": one card centred on the page (an A6 card on A4, a 4 × 6 in card on Letter) with four thin corner crop marks (5 mm long, 0.25 mm thick, 2 mm outside the card) for hosts without card stock; pages `es-a4` and `es-letter`; other papers unchanged; A4 and Letter stories (T-193)

- `paper` on `PrintSign` adds "a3" (297 × 420 mm) and "tabloid" (11 × 17 in): new named pages `es-a3`, `es-tabloid`; QR about 55% of the short side, type and spacing scale with the page; print rules also reset `width`, `max-width` and `min-width` on sheet ancestors so a fixed-width ancestor cannot shrink the print; A3 and Tabloid stories (T-191)

- `paper` prop ("a6" | "4x6" | "5x7" | "a5", default "a6") on `PrintCard`: the sheet carries `data-paper`; new named pages `es-4x6`, `es-5x7`, `es-a5`; the card fills its page and the QR (about 55% of the short side) and type scale with it; stories per size (T-190)

- `paper` prop ("a4" | "letter", default "a4") on `PrintCardSheet`, `PrintSign` and `PrintStickers`: the sheet carries `data-paper`; new named page `es-letter` (8.5 × 11 in); Letter sheets are 215.9 × 279.4 mm with four quarter-Letter cards, a re-centred sign and a centred 4 × 5 sticker grid; Letter stories (T-188)

- `PrintPreview` molecule: shows a print sheet scaled down to fit its container's width on screen (scale = min(1, width / sheet width), recomputed on resize, box takes the scaled height); print rules keep the sheet at full size (T-186)

- `PrintCardSheet` template: four A6 table cards (2 × 2) on one A4 sheet with dashed cut guides on the centre lines; `PrintCard` and the sheet share an internal card body (T-182)

- `OptionCardGroup` molecule: a radio group drawn as cards, each with a title (its label) and a description (linked with `aria-describedby`); keyboard behaviour of a native radio group; selected card with a 2px brand border (T-174)

- Print templates `PrintCard` (A6 table card), `PrintSign` (A4 welcome sign) and `PrintStickers` (A4 sheet of 20 stickers, 5 × 5 cm), and print rules in `styles.css`: named pages `es-a6`/`es-a4`, and only `[data-print-sheet]` prints (T-173)

- Heading `tone` prop ("default" | "onBrand") (T-002)

- Component tokens `--es-button-*` and `--es-input-*` (T-004)

- CHANGELOG.md (T-013)

- Layout tokens `--es-layout-max-width`, `--es-layout-gutter` and `--es-header-height` (T-005)

- Named breakpoints `--es-narrow` and `--es-phone-small` as `@custom-media`, exported as `breakpoints.css`; built CSS has real widths (T-006)

- Named theme `[data-theme="venue"]` (dark wall for G9) redefining every semantic colour token, base tokens `--es-night-*`, `--es-mint-*`, `--es-rust-200`, and a Storybook `theme` toolbar switcher (light | venue) (T-007)

### Changed

- `PrintPreview` draws a thin page-edge outline (1px `--es-color-border-default`, drawn inside the sheet frame so the preview region does not clip it) around the scaled sheet on screen so a centred card on A4 or Letter does not float in empty space; removed in print (T-195)

### Fixed

- Printing a page with a print sheet no longer prints blank (T-180)
- Print sheets print on one page at their paper size even below page controls (T-182, closes T-181)

### Breaking

- `--es-size-header` removed; use `--es-header-height` (T-005)

- Button, Input, Textarea, Label, Text, Heading, Eyebrow, Badge and Card no longer accept `className` or `style` (T-002). Heading gains `tone="onBrand"`; FormField drops `className` too.
