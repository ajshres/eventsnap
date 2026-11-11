# 0011. Where the build differs from the PRD stack

- Status: Accepted
- Date: 2026-11-11

## Context

`prd.docx` (PRD v0.7) and `prompt.md` (its compact copy) are the source of truth for **what** EventSnap does: the requirement IDs BR, FR-C, FR-G, QR, NFR, TR, MT and SEC. Some TR items name technologies that this repository had already decided differently before the build started (ADRs 0002, 0003, 0009).

## Decision

Requirement IDs stay the reference for behaviour. Where a TR item names a technology, the repository uses:

| PRD | This repository | Why |
|---|---|---|
| TR-4 Node.js 22, Hono, zod on Lambda | Go (chi) on Lambda, the same code as a local server | ADR 0002 |
| TR-2 `packages/shared` zod schemas | `services/api/openapi.yaml`, generating Go types and `apps/api-client` | ADR 0009 |
| TR-2 `packages/ui` | `apps/design-system` (prebuilt) | ADR 0003 |
| TR-17 LocalStack | Garage (S3-compatible) in Docker Compose | Already in the local stack, no account token |
| TR-5 Cognito | Cognito later; local development signs in with dev tokens | ADR 0012 |

Everything else in the TR list applies as written (presigned POST, MongoDB, SES via Mailpit locally, Vitest, Playwright, CDK later).

## Consequences

- The PRD sync rule asks for TR-2, TR-4 and TR-17 to be updated in the PRD and `prompt.md` together. That is the owner's change to make; until then, this ADR records the difference.
- Shared request and response shapes come from the OpenAPI spec, not zod, so both the Go API and the apps derive from one file.
