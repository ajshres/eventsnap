# 0001. Monorepo layout with pnpm workspaces

- Status: Accepted
- Date: 2026-11-11

## Context

EventSnap has a host app, a guest app, a shared design system and a Go API. They change together: an API change usually touches both apps, and a design-system change touches both apps.

## Decision

- One repository. JavaScript packages are pnpm workspaces under `apps/*`:
  - `apps/client`
  - `apps/guest`
  - `apps/design-system`
  - and, when built, `apps/api-client`
- The Go API is its own module in `services/api`.
- Local development runs everything in Docker Compose (`make up`).
- The static prototype lives in `eventsnap-mockups/` and is the visual source of truth.

## Consequences

- One change can update the API, the design system and both apps together.
- Root scripts (`pnpm typecheck`, `pnpm test`, `pnpm lint`, `pnpm build`) cover every JavaScript package.
- The Go module is built and tested separately (`go vet`, `go test`) and has its own Docker images.
