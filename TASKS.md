# Tasks

Rules: permanent IDs (`T-NNN`, never reused), one line per task:
`T-NNN [area] (size › verifier) what · reqs · seams · blocked by`. Sizes and the TDD, verify and retry loop are in root `CLAUDE.md`. Tasks under "Later" are split and sized before work starts. A task moves to Done only after its tests, type check and build pass and its verifier says `pass`. Keep the last 20 Done; move older ones to `docs/archive/tasks/done-YYYY-MM.md`. Run logs: `docs/runs/T-NNN.md`. Next ID: **T-111**.

Areas: `[ds]` design system · `[client]` · `[guest]` · `[api]` · `[api-client]` · `[infra]` · `[docs]`
Requirements: IDs from `prompt.md` / `prd.docx` (PRD v0.8).

## In progress

- T-106 [api] (haiku › sonnet) PublicEvent for a replaced slug omits type, accentColor, compression and limits (spec makes them optional when status is replaced) instead of filling defaults · QR-7 · seams: guest_routes_test (replaced slug JSON) · blocked by T-046
- T-063 [client] (sonnet › sonnet) Event page: guest link, copy, QR, close/reopen, regenerate link (confirm), delete (typed confirm) · C4, FR-C6, FR-C8, QR-6, QR-7 · blocked by T-062, T-024, T-058, T-109 (gallery, picture and print are T-059/FR-C13/C5)

## Blocked

- T-016 [api] (haiku › sonnet) Run the `uploads` storage tests and `make smoke` against the local stack; fix what fails · ADR 0002 · blocked by: Docker is not running on this machine
- T-017 [api] Replaced by T-038 to T-043 (kept for history; do not start)

## Todo

### Wave 0: foundations (no dependencies)

### Wave 1: API modules
- T-094 [api] (sonnet › sonnet) MongoDB adapters for the four repo ports with the data-model indexes, passing the T-044 contract suites when `MONGO_TEST_URI` is set; `uploads.Complete` marks ready and adds counts and storage in one transaction so a failure can't leave a ready upload uncounted (T-044 verifier note) · TR-6, MT-2, MT-6 · ADR 0013 · seams: the contract suites · blocked by T-044, T-016 (Docker) to run live · also implements `uploads.Repo.CountReady` (T-109) as one aggregation, not per-event queries on the list
- T-047 [api] (sonnet › sonnet) Composition: `cmd/server` and `cmd/lambda` wire MongoDB, S3 and dev auth by `APP_ENV`; remove `/api/dev/*`; `scripts/smoke.mjs` runs the full flow (dev client creates an event, a guest uploads) · seams: `config.Load` test; smoke · blocked by T-094, T-046

### Wave 1: API client

### Wave 1: design system (from the mockups)
- T-059 [ds] (sonnet › sonnet) `GalleryGrid` and selectable `Thumbnail` with photo/video filter · C4, FR-C7

### Wave 2: client app

### Wave 2: guest app

### Frontend rules (ADR 0005)
- T-002 [ds] Remove `className`/`style` from design-system component props (breaking: update both apps and CHANGELOG) · ADR 0005
- T-004 [ds] Component-level tokens (`--es-button-*`, `--es-input-*`, …) defaulting to semantic tokens · ADR 0004
- T-005 [ds] Layout tokens: `--es-layout-max-width`, page gutters, header height · ADR 0005
- T-006 [ds][client][guest] Named breakpoints with `@custom-media` and a Stylelint rule against raw px media queries · ADR 0005
- T-007 [ds] Named themes (`[data-theme]`), a `venue` theme for the live wall · ADR 0004
- T-012 [ds] Design-system text as props (UsageMeter) so apps pass translated strings · ADR 0007
- T-013 [ds] `CHANGELOG.md` for the design system · ADR 0005

### Later: phase 1 (split before starting)
- T-071 [api][client] Gallery: list with signed thumbnail URLs, filter, hide, delete, download one · FR-C7, SEC-1
- T-072 [api][client] ZIP of everything · FR-C7
- T-073 [api][client][ds] Event picture and thumbnail, or one of 6 sample pictures · FR-C13
- T-074 [client][ds] Print QR: templates, exports, size guidance, labels, tags and series · C5, P1–P4, QR-3 to QR-11 · includes T-020
- T-075 [api] Expiry job and reminder emails · BR-7, BR-13, FR-C9 · includes T-018
- T-076 [client] Storage meter and expiry countdown · FR-C9
- T-077 [api][client] Admin: list events and tenants, edit entitlements, disable an event, audit log · FR-C11, SEC-11
- T-078 [api][guest][client] Report and takedown · SEC-7
- T-079 [api] Rate limits on guest endpoints · SEC-4
- T-080 [guest] Browser downsizing with wasm-vips in a Web Worker, with fallback · TR-16, FR-G5, BR-3
- T-081 [api][guest] Multipart uploads for videos with resume after a dropped part · FR-G7, TR-17
- T-082 [api][client] Real sign-in with Cognito (Google, Facebook, Microsoft), identity linking, email verification · FR-C1, FR-C2, FR-C12, TR-5
- T-083 [api][client] Delete account (all events and files) · FR-C10, SEC-9
- T-084 [api] Phase 0 scripts: create an event by hand, download all files of an event
- T-085 [guest] Playwright guest flow on a mobile viewport · TR-14

### Later: phase 2
- T-086 [api][client][ds] Live wall settings · C7, FR-C14, BR-14
- T-087 [api][client][guest] Moderation queue and moderator link · G8, FR-C15, SEC-12
- T-088 [guest][ds] Live display page · G9, FR-C16, NFR-12 · includes T-023
- T-089 [guest] Live wall notice on the thank-you screen · FR-G13
- T-090 [api][guest] Guest gallery · FR-G11

### Infra and docs
- T-025 [infra] Push the repository to GitHub (the local git repository exists)
- T-026 [infra] CI: typecheck, test, lint, design-system build, `go vet`/`go test` on every push
- T-027 [docs] Add the design system and Storybook to `README-local.md`
- T-029 [ds] Accessibility pass in Storybook (a11y addon set to error) across all stories; include EventHero with a long welcome on a light accent (scrim covers only the bottom half — T-095 verifier note)
- T-021 [client][guest] Delete the stale npm `package-lock.json` files
- T-091 [infra] AWS: CDK stages, CloudFront, S3 lifecycle, SES, budgets · TR-3, TR-11, TR-13, TR-15
- T-097 [api] (sonnet › sonnet) Tries left on a wrong PIN: `pin_invalid` errors carry `attemptsLeft` (spec: optional field on Error), from `guests.Start`; the guest PIN screen shows "N tries left" · G2, FR-G3 · seams: `guests.Service`, httptest, PIN page test · blocked by T-046, T-066
- T-093 [ds] (sonnet › sonnet) `AuthLayout` template: two-panel sign-in layout with the brand panel (teal, wordmark, tagline) and a content slot, stacking on narrow screens · C1 (`client-sign-in`), FR-C1 · seams: props `brand` (ReactNode text), `children`; what the user sees · blocked by none (T-060 uses a single column until then)

## Done

- T-900 [api] Extract `uploads` deep module from the dev handler; server-side size check (BR-11); `httpapi` adapter · `go vet`, `go build` pass · ADR 0002
- T-901 [ds][client][guest] Create `@eventsnap/design-system` (atomic layers, tokens from the mockups), prebuilt `dist/`, apps consume it · typecheck, test, build pass · ADR 0003
- T-902 [ds] Storybook 10 with Foundations pages and stories for every component · Storybook build passes · ADR 0003
- T-903 [ds] Base and semantic tokens; modular type scale with h1–h6 roles; longhand font properties · tests pass · ADR 0004
- T-904 [docs] CLAUDE.md files, ADRs 0001–0009, frozen frontend rules, GLOSSARY, TASKS, archive with a read-deny rule · ADR 0008
- T-905 [infra] ESLint and Stylelint for client and guest (`pnpm lint`, `make lint`); every rule checked against sample violations; today's 4 failures are T-001 · ADR 0005
- T-030 [docs] Project definitions, screen-to-project map and the task-splitting steps in root `CLAUDE.md`; `services/api/CLAUDE.md` · ADR 0008
- T-032 [docs] TDD with a separate test agent, task sizes, `test-writer`, `implementer` and `verifier` agents, run logs; ADRs 0010–0013 · ADR 0010
- T-014 [api] (haiku › sonnet) Go 1.26: `go.mod` with the `require` block and `go.sum` from `go mod tidy`; both Dockerfiles on `golang:1.26` · seams: none (`go build`, `go vet`, `go test` pass) · go build, vet, test pass; verified by orchestrator
- T-015 [infra] (haiku › sonnet) `.env.example` with every variable `docker-compose.yml` reads · check: `docker compose --env-file .env.example config` succeeds · compose config passes with it; verified by orchestrator
- T-031 [client] (haiku › sonnet) Vitest, Testing Library, jsdom; `pnpm test` runs it · seams: `HealthPage` rendered · ADR 0010 · client test passes; typecheck ok; verified by orchestrator
- T-033 [guest] (haiku › sonnet) Vitest, Testing Library, jsdom; `pnpm test` runs it · seams: `UploadTestPage` rendered · ADR 0010 · guest test passes; typecheck ok; verified by orchestrator
- T-003 [ds] (haiku › sonnet) `Stack` and `Inline` with token `gap`/`align`/`justify` props · ADR 0005 · ds typecheck, 69 tests, build pass; verifier sonnet: pass
- T-034 [api] (sonnet › sonnet) `apperr` (PRD error codes as values) and `auth` module with the dev-token adapter · MT-4 · seams: `auth.Authenticator.Authenticate(*http.Request)`; dev tokens rejected outside `APP_ENV=local` · ADR 0012 · blocked by T-014 · gofmt, vet, tests pass; verified by orchestrator (opus)
- T-035 [client] (haiku › sonnet) react-i18next with English; `t()` keys; a test that renders a key · NFR-11 · ADR 0007 · blocked by T-031 · 4 tests, typecheck pass; verified by orchestrator (opus)
- T-036 [guest] (haiku › sonnet) react-i18next with English and Nepali, language from the browser · FR-G12, NFR-11 · ADR 0007 · blocked by T-033 · 6 tests, typecheck pass; verified by orchestrator (opus)
- T-010 [api] (sonnet › sonnet) `openapi.yaml` for phase 0–1 core: `/api/me`, `/api/events` CRUD, regenerate-link, `/api/public/events/{slug}`, session, uploads, complete; error schema with every PRD code · seams: Go test loads and validates the spec and asserts these operations exist · ADR 0009 · blocked by T-014 · 5 spec tests pass, go vet ok; verified by orchestrator (opus)
- T-037 [api] (sonnet › sonnet) `accounts`: `Ensure(principal)` creates a personal tenant on first sign-in (admins: platform tenant) with entitlements copied from the plan; `Me` returns profile, entitlements, flags and events used · MT-1, MT-5, BR-1, TR-16 · seams: `accounts.Service` with memory repo · ADR 0013 · blocked by T-034 · tests, vet, race pass; verifier sonnet: pass
- T-011 [api-client] (sonnet › sonnet) `apps/api-client`: types from `openapi-typescript`, `createApiClient({ baseUrl, getToken, getDeviceToken })` with `openapi-fetch`, an `ApiError` carrying the PRD code · seams: client against a mocked `fetch` (auth header set, error code parsed) · ADR 0009 · blocked by T-010 · 6 tests, typecheck pass; verified by orchestrator (opus)
- T-049 [ds] (haiku › sonnet) `Textarea` with a character counter and limit · C3, FR-C4 · 88 ds tests, build, app typechecks pass; verifier sonnet: pass
- T-057 [ds] (haiku › sonnet) `NoticePanel` for limit reached, closed, not open, full, expired, offline · G6, G7, FR-G9, BR-12 · replaces part of T-019 · verifier sonnet: pass
- T-038 [api] (sonnet › sonnet) `events` create, list, get: tenant-scoped; slug of 8+ base32 characters, unique; BR-1 limit (`event_limit_reached`, admins exempt, deleted events not counted); FR-C4 validation (message ≤280, PIN 4–6 digits hashed with bcrypt, window within `windowDays`) · MT-2, MT-6, QR-1, BR-1, BR-8, BR-9, FR-C4, FR-C5, SEC-5, SEC-6 · seams: `events.Service`, memory repo, fake clock · blocked by T-037 · tests, vet, race pass; verifier sonnet: pass
- T-039 [api] (sonnet › sonnet) `events` update, soft delete, close and reopen, regenerate link (old slug answers "replaced") · FR-C8, QR-7, BR-9 · seams: `events.Service` · blocked by T-038 · tests, vet, race pass; verified by orchestrator (opus)
- T-050 [ds] (sonnet › sonnet) `Select` and `Switch` · C3 · 132 ds tests, build, app typechecks pass; verifier sonnet: pass
- T-051 [ds] (sonnet › sonnet) `PinInput`: 4–6 digits, numeric keypad, touch size, error state · G2, FR-G3, FR-G12 · 132 ds tests, build, app typechecks pass; verifier sonnet: pass
- T-053 [ds] (sonnet › sonnet) `EventCard` (thumbnail or accent, status, uploads, storage) and `EmptySlotCard` · C2, FR-C3 · replaces part of T-022 · 132 ds tests, build, app typechecks pass; verifier sonnet: pass
- T-054 [ds] (sonnet › sonnet) `SignInProviders` (Google, Facebook, Microsoft buttons) · C1, FR-C1 · replaces part of T-022 · 132 ds tests, build, app typechecks pass; verifier sonnet: pass
- T-040 [api] (sonnet › sonnet) Public event by slug: status `not_open`, `open`, `closed`, `expired`, `replaced`, `disabled`; public fields only (never the PIN hash); `compression` field; guest limits · FR-G1, FR-G2, FR-G9, QR-7, QR-8, TR-16 · seams: `events.Service.Public(slug)` · blocked by T-038 · tests, vet, race pass; verified by orchestrator (opus)
- T-067 [guest] (opus › opus) Upload queue engine: queue persisted across refresh, begin → POST to storage → complete, per-file progress, retry with backoff up to 3 times then Retry · FR-G7, NFR-2 · opus because it is a resumable state machine with retries · seams: `createUploadQueue({ api, storage, persistence })` with fakes · blocked by T-011 · 19 guest tests, typecheck, lint pass; verifier opus: pass on attempt 2
- T-041 [api] (sonnet › sonnet) `guests`: start or refresh a session by device token; PIN check with lockout after 5 wrong attempts for 15 minutes per device and per IP; remaining allowance · FR-G3, FR-G4, BR-10, SEC-4, SEC-5 · seams: `guests.Service`, fake clock · blocked by T-040 · tests, vet, race pass; verifier sonnet: pass
- T-055 [ds] (sonnet › sonnet) `FilePicker` and `AllowanceCounter` ("12 of 20 photos") · G3, FR-G4 · replaces part of T-019 · 157 ds tests, build, app typechecks pass; verifier sonnet: pass on attempt 2
- T-056 [ds] (sonnet › sonnet) `UploadRow` with progress, done, failed and Retry states · G4, FR-G7 · replaces part of T-019 · 157 ds tests, build, app typechecks pass; verifier sonnet: pass on attempt 2
- T-042 [api] (sonnet › sonnet) `uploads.Begin` with a storage port (S3 adapter + fake): per-guest photo and video counts, size per kind, event storage cap, upload window, content-type allowlist, key layout, ticket ≤15 minutes · BR-2 to BR-6, BR-8, BR-10, BR-11, SEC-2, SEC-3, MT-3, TR-17 · seams: `uploads.Service.Begin`, fake storage · blocked by T-041 · tests, vet, race, build pass; S3 adapter not run live (no Docker); verifier sonnet: pass
- T-060 [client] (sonnet › sonnet) React Router, TanStack Query and the API client; `/sign-in` with "Sign in as admin" / "Sign in as client" in dev builds (provider buttons otherwise); route guard; sign out · FR-C1, ADR 0012 · seams: rendered routes with a mocked API client · blocked by T-011, T-035, T-054 · replaces T-008, T-009 for client · 10 client tests, typecheck, build, lint pass; prod bundle has no dev tokens; verifier sonnet: pass on attempt 2
- T-043 [api] (sonnet › sonnet) `uploads.Complete`: re-check size and limits, check the file type from its first bytes, update event and session counters exactly once, delete oversized files · FR-G8, BR-11, SEC-3 · seams: `uploads.Service.Complete`, fake storage · blocked by T-042 · tests, vet, race, build pass; verifier sonnet: pass (atomic ready transition → T-044)
- T-058 [ds] (sonnet › sonnet) `ConfirmDialog` with typed confirmation · FR-C8 · 173 ds tests, typecheck, build pass; verifier sonnet fail (aria-describedby) → attempt 2 verified by opus: pass
- T-024 [ds] (sonnet › sonnet) `QrCode` (SVG, error correction Q, quiet zone ≥4, black on white, accent frame only) and `CopyField` · QR-2, C4, FR-C6 · QR Q-level black on white, CopyField; verifier sonnet: pass
- T-065 [guest] (sonnet › sonnet) React Router, TanStack Query, API client, device token; landing at `/e/:slug` with picture or accent, welcome message, optional name · G1, FR-G1, FR-G2 · blocked by T-011, T-036; hero visuals by T-095 · replaces T-008, T-009 for guest · 31 guest tests, typecheck, build, pnpm lint pass; 125 KB gz JS; verifier sonnet: pass
- T-001 [client][guest] Move inline `style` props into layout CSS Modules so `pnpm lint` passes · ADR 0005 · resolved by T-060 and T-065 replacing the test pages · pnpm lint clean after T-060 and T-065 replaced the test pages
- T-095 [ds] (sonnet › sonnet) `EventHero` organism: cover image or accent-colour fill, event name, date line and welcome message, as in G1 · G1 (`guest-landing`), FR-G1 · seams: props `name`, `dateLabel`, `welcome?`, `coverUrl?`, `accentColor`, `coverAlt`; what the user sees · blocked by none · 178 ds tests, build pass; scrim keeps white text AA on light accents; verifier sonnet: pass
- T-092 [ds] (haiku › sonnet) `PinInput`: per-digit accessible label as a prop (e.g. `digitLabel(n, total)`) instead of the hard-coded English "Digit n of N"; update its test with the test-writer · FR-G12, ADR 0007 · 179 ds tests, build, app typechecks pass; verified by opus: pass
- T-061 [client] (sonnet › sonnet) Dashboard: events with status, uploads, storage, "N of 2 events used" · C2, FR-C3 · blocked by T-060, T-053 · 16 client tests, typecheck, build, lint pass; verifier sonnet: pass
- T-066 [guest] (sonnet › sonnet) PIN screen with the lockout message: one masked numeric field (4–6 digits) and Continue, as in the mockup (not digit boxes); tries left comes with T-097 · G2, FR-G3 · blocked by T-065 · 39 guest tests, typecheck, build, lint pass; verifier sonnet: pass
- T-044 [api] (sonnet › sonnet) Repository contract suites and atomic operations: one exported contract suite per port (`accounts`, `events`, `guests`, `uploads`) run against the memory adapters; tenant and user insert-if-absent (T-037 note); event insert enforces maxEvents atomically (T-038 note); upload pending→ready is a conditional transition and counts and storage are added only when it matched (T-043 note); `guests.Counter` adapter for `uploads` · TR-6, MT-2, BR-1, BR-2, BR-4, BR-6 · ADR 0013 · seams: each module's `Repo` port; contract suites `RunRepoContract(t, newRepo)` · blocked by T-043 · contract suites, race, build pass; verifier sonnet: pass
- T-096 [guest] (haiku › sonnet) Put `EventHero` on the landing page (cover or accent, name, date, welcome) in place of the plain heading · G1, FR-G1 · seams: Landing tests (heading level 1, welcome text) · blocked by T-095 · 41 guest tests, typecheck, lint pass; verified by opus: pass
- T-098 [ds] (haiku › sonnet) `UsageMeter`: the visible text comes from a `label` prop (apps pass translated "1 of 2 events used") instead of hard-coded English · FR-C3, ADR 0007 · seams: props, what the user sees · blocked by none · 186 ds tests, build, app checks pass; verifier sonnet: pass
- T-099 [ds] (sonnet › sonnet) `LinkProvider`: apps register their router link once; every design-system part with an `href` (EventCard, EmptySlotCard, AppHeader nav) renders through it, so clicks navigate without a reload; default is a plain `<a>` · FR-C3 · seams: `<LinkProvider component={...}>`, what the user sees (link role, href) and that the provided component receives href and children · blocked by none · LinkProvider; verifier sonnet: pass (AppHeader has no links yet)
- T-101 [api] (haiku › sonnet) Spec: `GET /api/public/events/{slug}/session` returns the device's existing GuestSession (allowance) without re-checking the PIN, 403 `forbidden` when the device has none; regenerate `@eventsnap/api-client` · G3, FR-G4 · check: `openapi_test.go`, `pnpm --filter @eventsnap/api-client generate`, `pnpm typecheck` · blocked by none (served by T-046) · go test, generate, typecheck pass; reviewed by opus
- T-100 [client] (haiku › sonnet) Wire T-098 and T-099 into the client: UsageMeter `label` from `dashboard.eventsUsed`, `LinkProvider` with React Router's `Link` in `AppProviders`; dashboard grid fixed at 2 columns as in the mockup; `formatBytes` switches to GB at 1000 MB so it never shows "1,024.0 MB" (T-061 verifier notes) · C2, FR-C3 · seams: Dashboard tests · blocked by T-098, T-099, T-061 · 18 client tests, typecheck, lint pass; verified by opus: pass
- T-102 [ds] (haiku › sonnet) `UploadRow`: optional `onRemove` + `removeLabel` shows a Remove button (secondary, 44px) in the failed state, alongside or instead of Retry · G4, FR-G7, BR-12 · seams: props, what the user sees · blocked by none · 190 ds tests, build pass; opus review fail (dead Retry) → attempt 2 pass
- T-064 [client] (haiku › sonnet) Account page: plan limits and sign out · FR-C10 (delete account later) · blocked by T-060 · 22 client tests, typecheck, build, lint pass; verified by opus: pass (header link unstyled → T-103)
- T-045 [api] (sonnet › sonnet) `httpapi` client routes (`/api/me`, `/api/events…`) behind auth middleware; JSON errors with PRD codes, matching the spec · SEC-6 · seams: `httptest` against `httpapi.New` with memory adapters · blocked by T-010, T-039 · race, vet, build pass; spec-validated responses; verifier sonnet fail (window default, accent) → pass on attempt 2
- T-052 [ds] (sonnet › sonnet) `ColorSwatchPicker` (accent colour) · C3, FR-C4 · 197 ds tests, build pass; verifier sonnet: pass
- T-108 [client] (haiku › sonnet) Cancel (C3), Contact us and Manage events (C6) use `ButtonLink` (primary/secondary) as in the mockups instead of TextLink · C3, C6 · seams: NewEventPage test (links keep roles and targets) · blocked by T-107, T-062
- T-105 [ds] (haiku › sonnet) Textarea `counterLabel?: (length, max) => ReactNode` so apps can render the mockup's "32 of 280 characters" through i18n; default stays "n / max" · C3 · seams: Textarea test (custom label shown, default unchanged)
- T-104 [client] (haiku › sonnet) Header Account link uses `TextLink` (nav variant); `RouterLink` type lists `data-variant` · FR-C10 · seams: Account test (link role, navigates) · blocked by T-103
- T-103 [ds] (haiku › sonnet) `TextLink` atom: inline and nav-style text links in brand colour with focus ring, rendering through `LinkProvider`; the client header's Account link and later nav use it · FR-C10, FR-G12 · seams: props `href`, `children`, `variant?: "inline"|"nav"`; link role · blocked by none · TextLink; verifier sonnet: pass
- T-028 [docs] `prd.docx` and `prompt.md` are in the repo; owner to update TR-2, TR-4, TR-17 per ADR 0011 · PRD and prompt v0.8: Go/chi (TR-4), OpenAPI + api-client (TR-2, §13), Garage + dev tokens (TR-17); docx XSD-validated; ADR 0011 archived
- T-068 [guest] (sonnet › sonnet) Pick files and Uploading screens on the queue; refuse files over the limit with the limit shown; failed-by-limit items get a Remove action that deletes their stored file (T-067 verifier note) · G3, G4, FR-G4, FR-G6, BR-12 · blocked by T-067, T-055, T-056, T-101, T-102 · 54 guest tests, typecheck, build, lint; verifier sonnet fail (allowance maths, queue per mount, remove race) → pass on attempt 2
- T-046 [api] (sonnet › sonnet) `httpapi` guest routes (`/api/public/events/{slug}…`) with the device-token header, including GET …/session (T-101) via `guests.Allowance` · FR-G1 to FR-G8 · seams: `httptest` · blocked by T-043, T-045 · race, vet, build; 13 spec-validated guest route tests; verifier sonnet fail (first XFF hop spoofable) → pass on attempt 2
- T-048 [api] (sonnet › sonnet) Isolation test over HTTP: `dev-client-2` cannot read, list, change or sign uploads for `dev-client`'s event · MT-9, SEC-6 · seams: `httptest` · blocked by T-046 · isolation_test.go: every {eventId} route from the spec → 404 for dev-client-2, list, usage, cross-event complete; race/vet pass, no skips; regression suite (green on arrival); verified by orchestrator (opus)
- T-062 [client] (sonnet › sonnet) Create event, and the limit-reached page on `event_limit_reached` · C3, C6, FR-C4, FR-C5 · blocked by T-060, T-049, T-050, T-052 · 29 client tests, typecheck, build, client lint; verifier sonnet fail (C6 contact link, C3 copy/order) → pass on attempt 2; contact address placeholder in apps/client/.env
- T-069 [guest] (sonnet › sonnet) Thank-you (Upload more while allowance remains), limit reached, closed, not open, full, expired, offline · G5, G6, G7, FR-G9, FR-G10 · blocked by T-065, T-057 · 61 guest tests, typecheck, build (132 KB gz), lint; verifier sonnet: pass (plain PhoneLayout, no host names accepted)
- T-070 [guest] (haiku › sonnet) Bundle budget check: the build fails above 150 KB of gzipped JavaScript; at T-065 it was 125 KB (react-router, query-core, react-dom, i18next dominate) — levers: lazy routes for every screen after landing, design-system `sideEffects` listing only CSS so unused parts tree-shake · NFR-1 · blocked by T-065 · build runs check-bundle.mjs: 129.2 KB gz passes, GUEST_JS_BUDGET_KB=100 fails; lint clean; verified by orchestrator (opus)
- T-110 [ds] (haiku › sonnet) Link safety: ButtonLink and TextLink share one `isExternal`/`safeHref` helper; `javascript:`, `data:` and `vbscript:` hrefs render as `#` (React 18 does not block them) · SEC · seams: ButtonLink and TextLink tests (unsafe scheme → href "#")
- T-109 [api] (haiku › sonnet) Event gains `photoCount`, `videoCount` and `guestCount` (guests with at least one ready upload), required in the spec and filled from uploads/guests; regenerate `@eventsnap/api-client` · C4, FR-C6 · seams: client_routes_test (GET event counts after a guest upload), events/guests module interface · uploads.Repo.CountReady + contract subtest; race/vet/build pass; api-client regenerated, pnpm typecheck pass; verified by orchestrator (opus)
- T-107 [ds] (sonnet › sonnet) `ButtonLink`: a link styled as Button (variants primary/secondary, sizes), rendered through LinkProvider, 44px target, focus ring · C3, C6 · seams: ButtonLink test (link role, href, variant attribute), story · 203 ds tests, build:ds, pnpm typecheck; verifier sonnet: pass (sizes follow Button: md/lg/touch)
