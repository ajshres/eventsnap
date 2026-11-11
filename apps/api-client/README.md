# @eventsnap/api-client

Typed client for the EventSnap API, built on `openapi-fetch`. Types come from `services/api/openapi.yaml` (ADR 0009).

Run `pnpm generate` after every spec change to refresh `src/schema.d.ts`.
Use `createApiClient({ baseUrl, getToken, getDeviceToken })` and `unwrap(result)` to get data or an `ApiError`.
