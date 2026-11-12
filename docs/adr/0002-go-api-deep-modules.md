# 0002. Go API built from deep modules; uploads first

- Status: Accepted
- Date: 2026-11-11

## Context

The API runs as a plain HTTP server locally and on AWS Lambda in production (TR-4). Its business rules (storage layout, upload limits, event state) must live in one place and be testable without HTTP.

## Decision

- **Layout:**
  - The composition root is `internal/app` (`app.Build`), called by `cmd/server` and `cmd/lambda`. It builds the modules and hands them to `internal/httpapi`.
  - `internal/httpapi` is the HTTP adapter: routes, decoding, and mapping errors to status codes. It holds no business rules.
  - Business rules live in deep modules, each with a small interface:
    - `internal/uploads` (built)
    - `internal/events` (planned): events, PIN check-in, open/closed
    - `internal/notify` (planned): a Mailer port
- **`uploads` interface:** `Begin(ctx, slug, deviceToken, BeginInput) (Ticket, error)`, `Complete(ctx, slug, deviceToken, uploadID) (Upload, error)` (T-043), `Ping(ctx) error`; errors are `apperr` codes (ADR 0013). Object storage sits behind a `Storage` port (S3 adapter, fake for tests). Hidden behind it:
  - the key layout `tenants/{tenant}/events/{event}/{upload}/original` (MT-3)
  - the 15-minute presigned POST with `content-length-range` (SEC-2)
  - the server-side checks on Begin and again on Complete, which deletes oversized objects (BR-11)
  - ID validation
  - the split between the internal and public S3 endpoints
- **Seams:** add a port only when two adapters exist.

  | Dependency | Category | Seam |
  |---|---|---|
  | MongoDB | local-substitutable (Docker Mongo) | internal; tests use real Mongo |
  | S3 | local-substitutable (Garage) | internal; Garage and AWS are one adapter with different config |
  | Email | true external (SES in prod, SMTP locally) | `notify.Mailer` port |
  | Clock, IDs | in-process | unexported fields |

- **Tests** go through module interfaces against the Docker Compose stack.

## Consequences

- `uploads` storage tests skip unless `UPLOADS_TEST_S3_ENDPOINT` is set. `make smoke` runs the real guest flow end to end once T-047 lands (the old `/api/dev/*` endpoints are removed).
- When `events` exists, `uploads.Begin` takes a guest session from it and enforces the per-guest limit, the closed-event rule and a content-type allowlist.
