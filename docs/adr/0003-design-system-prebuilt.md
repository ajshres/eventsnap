# 0003. Design system consumed as a prebuilt package

- Status: Accepted
- Date: 2026-11-11

## Context

Client and guest must look like one product. The design system must not change, or be compiled, as a side effect of building an app. The full frontend rules are in `docs/design-system-architecture.md`.

## Decision

- **Package:** `@eventsnap/design-system` lives in `apps/design-system`. It builds with Vite library mode plus `tsc` into `dist/` (`index.js`, type definitions, `styles.css`).
- **Exports:** `package.json` exposes only `dist/`, so apps cannot import its source.
- **Styles:** apps import `@eventsnap/design-system/styles.css` once, in `main.tsx`.
- **Rebuilding:** `make ds`. Docker builds it once before the apps start.
- **Storybook 10** documents it (`make storybook`). It has Foundations pages read live from the token CSS, a story for every component, autodocs and accessibility checks.
- **Atomic layers:** atoms → molecules → organisms → templates in the design system; pages in the apps. `src/layers.test.ts` enforces that layers import only downward.

## Consequences

- Building an app never touches design-system source. This was verified by breaking a source file and building the client successfully.
- Design-system changes don't hot-reload into the apps. Run `pnpm --filter @eventsnap/design-system build:watch` alongside them.
- The apps type-check against the last build. Run `make ds` before type-checking them after a design-system change.
