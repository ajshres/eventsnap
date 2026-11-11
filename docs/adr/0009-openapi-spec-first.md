# 0009. OpenAPI spec as the API contract

- Status: Accepted
- Date: 2026-11-11

## Context

The Go API and two TypeScript apps share request and response shapes. Hand-written copies drift.

## Decision

- **Source of truth:** `services/api/openapi.yaml`.
- **Go side:** server types are generated with `oapi-codegen`.
- **TypeScript side:** types and typed fetch functions are generated (with `openapi-typescript`) into a shared `@eventsnap/api-client` workspace package in `apps/api-client`.
- **TanStack Query hooks** stay in each app (ADR 0006).

## Consequences

- An API change starts in the spec, and both sides get compile errors where they disagree.
- The local-only `/api/dev/*` endpoints stay out of the spec.
