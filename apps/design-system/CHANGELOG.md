# Changelog

Changes to `@eventsnap/design-system`, following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Every change adds an entry here; breaking changes are listed under Breaking.

## Unreleased

### Added

- Heading `tone` prop ("default" | "onBrand") (T-002)

- Component tokens `--es-button-*` and `--es-input-*` (T-004)

- CHANGELOG.md (T-013)

- Layout tokens `--es-layout-max-width`, `--es-layout-gutter` and `--es-header-height` (T-005)

- Named breakpoints `--es-narrow` and `--es-phone-small` as `@custom-media`, exported as `breakpoints.css`; built CSS has real widths (T-006)

- `@eventsnap/design-system/postcss` exports `breakpointPlugins()`, the PostCSS list (shared breakpoints prepended, then `postcss-custom-media`) that the design system and the apps use to resolve `--es-*` breakpoints (T-161)

- Named theme `[data-theme="venue"]` (dark wall for G9) redefining every semantic colour token, base tokens `--es-night-*`, `--es-mint-*`, `--es-rust-200`, and a Storybook `theme` toolbar switcher (light | venue) (T-007)

### Changed

### Breaking

- `--es-size-header` removed; use `--es-header-height` (T-005)

- Button, Input, Textarea, Label, Text, Heading, Eyebrow, Badge and Card no longer accept `className` or `style` (T-002). Heading gains `tone="onBrand"`; FormField drops `className` too.
