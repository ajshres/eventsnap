# Design system: authoring rules

You are working on `@eventsnap/design-system`. The rules it must follow are in `docs/design-system-architecture.md` (frozen; do not edit it). How to use the package is in `README.md` here. What it owns, and what it hands to the apps, is in the Projects table in the root `CLAUDE.md`.

- **Scope:** data and text arrive as props; components never fetch, route or translate on their own.

- **Visual source:** `eventsnap-mockups/`. Take values from there, then express them as tokens.
- **Tokens** (`src/styles/`):
  - `base-tokens.css` holds the raw palette and scales.
  - `theme.css` and `typography.css` hold the semantic tokens.
  - Components read colour, font and font size only from semantic or component tokens. Never use hex values, base colours or raw px font sizes.
  - Use longhand font properties only.
- **Component tokens:** a component exposes its own variables (`--es-button-height`), defaulting to semantic tokens.
- **Interface:**
  - Keep props small, and do the wiring for callers (the way `FormField` creates its own ids and aria attributes).
  - No `className` or `style` props.
  - User-facing text comes in as props or translation keys.
- **Layers:** atoms → molecules → organisms → templates. Import only from lower layers. Export from the layer's `index.ts`; `src/index.ts` is the only public entry point.
- **Every component needs:**
  - `Name.tsx`
  - `Name.module.css`
  - `Name.stories.tsx`
  - tests through props and what the user sees or hears (never class names)
- **Before finishing:**
  - run `pnpm --filter @eventsnap/design-system typecheck test`, then `make ds`
  - type-check both apps
- **Breaking changes:** update both apps in the same task and add an entry to `CHANGELOG.md`.
