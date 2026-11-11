# 0004. Base, semantic and component tokens; modular type scale

- Status: Accepted
- Date: 2026-11-11

## Context

The look must be easy to re-theme later, and values must come from the prototype. Full rules: `docs/design-system-architecture.md`, section 5.

## Decision

- All styling uses CSS variables named `--es-*`, in three levels:
  1. **Base** (`base-tokens.css`): the raw palette (teal, sand, ink, rust, accents) and scales for spacing (4px grid), radius, control sizes, font weights, line heights and type-scale ratios.
  2. **Semantic** (`theme.css` for colour and font roles, `typography.css` for type roles): what a value is for.
  3. **Component:** each component's own variables, defaulting to semantic tokens.
- **Type scale:** modular, like typescale.com. `--es-font-size-base` (1rem) × `--es-font-scale-ratio` (Minor Third, 1.2) ^ step, computed with chained `calc()`. Steps are `--es-font-size-300` (−2) to `--es-font-size-1000` (+5).
- **Type roles:** display, h1–h6, body-lg, body, body-sm, caption, label, overline, and two control sizes. Each role picks a step and sets size, line height, weight and font.
- **What components may use:** semantic or component tokens for colour, font and font size; base tokens for spacing, radius and sizes. No hex values and no `font:` shorthand. `src/tokens.test.ts` enforces this.
- **Theming** uses named themes (`[data-theme="…"]`) in the design system, which override semantic or component tokens.

## Consequences

- Changing two values rescales all type, and changing semantic tokens re-themes everything.
- Some mockup sizes snap to the scale (14px and 15px text become 13.3px and 16px).
- Custom properties resolve where they're declared, so a theme that changes the base or ratio must declare the steps and roles again. Today `[data-type-scale]` does this; named themes will follow the same pattern.
