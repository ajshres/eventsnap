# 0013. MongoDB behind tenant-scoped repository ports

- Status: Accepted
- Date: 2026-11-11

## Context

Every query on user content must be scoped by the tenant id from the verified principal, never from request input (MT-2, SEC-6, non-negotiable 3). The data lives in MongoDB (TR-6). Module tests must run without a database.

## Decision

- Each Go module (`accounts`, `events`, `guests`, `uploads`) owns its data behind a small repository port inside the module. Client-facing methods take the tenant id as a required argument; there is no unscoped variant for client calls. Public guest lookups go through the global slug index (MT-6) and return only public fields.
- Two adapters per port: **memory** (module tests) and **mongo** (production and local stack). One contract test suite per port runs against memory always and against MongoDB when `MONGO_TEST_URI` is set.
- Storage follows the same pattern: an object-storage port with an S3 adapter (Garage locally, S3 in AWS) and a fake for tests (TR-7).
- Time comes from an injected clock, so windows, expiry and PIN lockouts are testable.
- Limits are read from the tenant's entitlements record. Plan defaults are seed values copied onto a tenant when it is created, never read at enforcement time (BR-1 to BR-8, MT-5).
- Errors are values with the PRD's error codes (`event_limit_reached`, `guest_photo_limit`, …), mapped to HTTP statuses only in `httpapi`.

## Consequences

- MT-9 can be checked both at module level and over HTTP.
- Each new collection needs both adapters and passes the shared contract tests.
