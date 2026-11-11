# 0006. React Router and TanStack Query

- Status: Accepted
- Date: 2026-11-11

## Context

Both apps have several screens and talk to the same API. Data loading and caching should not live inside components.

## Decision

- **Routes:** React Router (library mode) in both apps, one page component per route in `src/pages/`.
- **Server data:** TanStack Query. Query and mutation hooks live in each app's `src/api/`. They call typed fetch functions from `@eventsnap/api-client` (ADR 0009).
- **Components never call `fetch`.** ESLint enforces this outside `src/api/`.

## Consequences

- Pages stay thin: they read hooks and fill design-system templates.
- Caching, retries and loading/error states work the same way everywhere.
