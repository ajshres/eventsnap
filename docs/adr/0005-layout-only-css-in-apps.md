# 0005. Apps write layout CSS only; gaps become design-system tasks

- Status: Accepted
- Date: 2026-11-11

## Context

Apps must not drift from the design system by restyling or copying components. They still need to arrange pages. Full rules: `docs/design-system-architecture.md`, sections 3, 4, 7 and 8.

## Decision

- **Layout CSS only:** apps write it in CSS Modules. Allowed: display, flex, grid, gap, alignment, margin, padding, sizes, position, overflow, aspect-ratio, container queries. No colour, type, borders, shadows or motion.
- **Tokens:** spacing values must be `var(--es-space-*)`, and layout tokens are used wherever one exists. Apps never assign `--es-*` variables.
- **No escape hatches:** no inline `style`, global CSS, CSS-in-JS, `!important` or `:global`.
- **Design-system components** take no `className` or `style`. Apps position them by wrapping them. The design system offers `Stack` and `Inline` for everyday spacing.
- **Breakpoints:** named `@custom-media` from the design system; container queries for components.
- **The design system also owns** print layouts, the venue screen and wrapped third-party widgets. Go HTML emails are out of scope.
- **Gaps and bugs** in the design system become `[ds]` tasks in `TASKS.md`. They're fixed in the design system as their own step, never overridden in an app.
- **Enforcement:** ESLint and Stylelint (`pnpm lint`), design-system tests, and TypeScript.

## Consequences

- Visual changes happen in one place and reach both apps.
- Some app work waits on a design-system step first.
- The apps' current inline styles break the lint rules until task T-001 moves them.
