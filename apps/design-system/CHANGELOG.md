# Changelog

Changes to `@eventsnap/design-system`, following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Every change adds an entry here; breaking changes are listed under Breaking.

## Unreleased

### Added

- Heading `tone` prop ("default" | "onBrand") (T-002)

- Component tokens `--es-button-*` and `--es-input-*` (T-004)

- CHANGELOG.md (T-013)

### Changed

### Breaking

- Button, Input, Textarea, Label, Text, Heading, Eyebrow, Badge and Card no longer accept `className` or `style` (T-002). Heading gains `tone="onBrand"`; FormField drops `className` too.
