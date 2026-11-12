# Tasks

Rules: permanent IDs (`T-NNN`, never reused), one line per task:
`T-NNN [area] (size › verifier) what · reqs · seams · blocked by`. Sizes and the TDD, verify and retry loop are in root `CLAUDE.md`. Tasks under "Later" are split and sized before work starts. A task moves to Done only after its tests, type check and build pass and its verifier says `pass`. Keep the last 20 Done; move older ones to `docs/archive/tasks/done-YYYY-MM.md`. Run logs: `docs/runs/T-NNN.md`. Next ID: **T-133**.

Areas: `[ds]` design system · `[client]` · `[guest]` · `[api]` · `[api-client]` · `[infra]` · `[docs]`
Requirements: IDs from `prompt.md` / `prd.docx` (PRD v0.8).

## In progress

- T-125 [api] (sonnet › sonnet) Gallery contract in `openapi.yaml` (spec only, T-071 split): `GET /api/events/{id}/uploads?kind=photo|video&cursor&limit` (newest first, limit ≤ 60) → `{ items: GalleryUpload[], nextCursor? }`, GalleryUpload = `{ id, kind, contentType, sizeBytes, createdAt, hidden, thumbUrl, url }` (signed, 15-minute GET URLs; thumbUrl falls back to the photo itself until TR-8 thumbnails exist); `PATCH /api/events/{id}/uploads/{uploadId}` `{ hidden: boolean }` → GalleryUpload; `DELETE /api/events/{id}/uploads/{uploadId}` → 204; `GET /api/events/{id}/uploads/{uploadId}/download` → `{ url }` (signed, attachment). Other tenant's event or upload → 404. `openapi_test.go` stays green · FR-C7, SEC-1, MT-9 · seams: spec + openapi tests · blocked by T-118

## Blocked

- T-016 [api] (haiku › sonnet) Run the `uploads` storage tests and `make smoke` against the local stack; fix what fails · ADR 0002 · blocked by: Docker is not running on this machine
- T-017 [api] Replaced by T-038 to T-043 (kept for history; do not start)

## Todo

- T-126 [api] (haiku › sonnet) `uploads.Storage` port gains `PresignGet(ctx, key, ttl, downloadName string) (url string, err error)` (empty downloadName = inline; else Content-Disposition attachment); S3 adapter presigns against the public endpoint; fake returns a deterministic URL. URLs never logged (SEC-5) · SEC-1 · seams: Storage contract (fake always; S3 when `UPLOADS_TEST_S3_ENDPOINT` set) · blocked by T-118
- T-127 [api] (sonnet › sonnet) `uploads.Service` gallery operations, tenant-scoped: `List(ctx, tenantID, eventID, Filter{Kind, Cursor, Limit})` returns ready and hidden uploads newest first with signed thumb and full URLs; `SetHidden(ctx, tenantID, eventID, uploadID, hidden)` (ready ↔ hidden); `Delete(ctx, tenantID, eventID, uploadID)` (status deleted, object removed, event storage bytes given back; guest allowance not refunded); `DownloadURL(...)`. Memory repo + contract suite; another tenant's upload is NotFound · FR-C7, SEC-1, MT-9, ADR 0013 · seams: `uploads.Service`, repo contract · blocked by T-126
- T-128 [api] (sonnet › sonnet) HTTP routes for the T-125 endpoints in `httpapi` (decode, call `uploads.Service`, map errors only); add them to the isolation test's route table, substituting a real `{uploadId}` (today the test skips unrouted paths and never fills `{uploadId}`, so the four routes must answer an intruder with 404 `not_found`) · FR-C7, MT-9 · seams: httptest against the spec · blocked by T-125, T-127
- T-129 [api-client] (haiku › sonnet) Regenerate `@eventsnap/api-client` from the T-125 spec; `pnpm --filter @eventsnap/api-client test` and typecheck · seams: generated types · blocked by T-125
- T-131 [client] (haiku › sonnet) Gallery hooks in `src/api/`: `useEventUploads(eventId, kind)` (infinite query over cursor), `useSetUploadHidden`, `useDeleteUpload`, `useUploadDownload` (fetch the URL, then navigate to it); invalidate the list and the event counts on change · FR-C7 · seams: hooks with a fake fetch · blocked by T-129
- T-132 [client] (sonnet › sonnet) Gallery section on the event page (C4, `event-page` mockup): `GalleryGrid` with All/Photos/Videos filter, multi-select, a selection bar (Hide or Unhide, Download when exactly one is selected, Delete with `ConfirmDialog`), Load more, empty state, English text keys; Download all (ZIP) button stays for T-072 · FR-C7, C4 · seams: page tests with a fake API · blocked by T-128, T-130, T-131
- T-124 [api] (sonnet › opus) PIN lockout groups IPv6 clients by /64 prefix for the IP counter · FR-G3, SEC-4, ADR 0014 · seams: `guests.Service` · from T-117 review
### Wave 0: foundations (no dependencies)

### Wave 1: API modules
- T-094 [api] (sonnet › sonnet) MongoDB adapters for the four repo ports with the data-model indexes, passing the T-044 contract suites when `MONGO_TEST_URI` is set; `uploads.Complete` marks ready and adds counts and storage in one transaction so a failure can't leave a ready upload uncounted (T-044 verifier note) · TR-6, MT-2, MT-6 · ADR 0013 · seams: the contract suites · blocked by T-044, T-016 (Docker) to run live · also implements `uploads.Repo.CountReady` (T-109) as one aggregation, not per-event queries on the list
- T-047 [api] (sonnet › sonnet) Composition: `cmd/server` and `cmd/lambda` wire MongoDB, S3 and dev auth by `APP_ENV`; remove `/api/dev/*`; `scripts/smoke.mjs` runs the full flow (dev client creates an event, a guest uploads) · seams: `config.Load` test; smoke · blocked by T-094, T-046

### Wave 1: API client

### Wave 1: design system (from the mockups)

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
- T-029 [ds] Accessibility pass in Storybook (a11y addon set to error) across all stories; include EventHero with a long welcome on a light accent (scrim covers only the bottom half — T-095 verifier note)
- T-091 [infra] (note from T-117: run the API with TRUST_PROXY=true behind CloudFront, and if an ALB sits in front, trust only the hop CloudFront appends; ADR 0014) AWS: CDK stages, CloudFront, S3 lifecycle, SES, budgets · TR-3, TR-11, TR-13, TR-15

## Done

- T-099 [ds] (sonnet › sonnet) `LinkProvider`: apps register their router link once; every design-system part with an `href` (EventCard, EmptySlotCard, AppHeader nav) renders through it, so clicks navigate without a reload; default is a plain `<a>` · FR-C3 · seams: `<LinkProvider component={...}>`, what the user sees (link role, href) and that the provided component receives href and children · blocked by none · LinkProvider; verifier sonnet: pass (AppHeader has no links yet)
- T-101 [api] (haiku › sonnet) Spec: `GET /api/public/events/{slug}/session` returns the device's existing GuestSession (allowance) without re-checking the PIN, 403 `forbidden` when the device has none; regenerate `@eventsnap/api-client` · G3, FR-G4 · check: `openapi_test.go`, `pnpm --filter @eventsnap/api-client generate`, `pnpm typecheck` · blocked by none (served by T-046) · go test, generate, typecheck pass; reviewed by opus
- T-100 [client] (haiku › sonnet) Wire T-098 and T-099 into the client: UsageMeter `label` from `dashboard.eventsUsed`, `LinkProvider` with React Router's `Link` in `AppProviders`; dashboard grid fixed at 2 columns as in the mockup; `formatBytes` switches to GB at 1000 MB so it never shows "1,024.0 MB" (T-061 verifier notes) · C2, FR-C3 · seams: Dashboard tests · blocked by T-098, T-099, T-061 · 18 client tests, typecheck, lint pass; verified by opus: pass
- T-102 [ds] (haiku › sonnet) `UploadRow`: optional `onRemove` + `removeLabel` shows a Remove button (secondary, 44px) in the failed state, alongside or instead of Retry · G4, FR-G7, BR-12 · seams: props, what the user sees · blocked by none · 190 ds tests, build pass; opus review fail (dead Retry) → attempt 2 pass
- T-064 [client] (haiku › sonnet) Account page: plan limits and sign out · FR-C10 (delete account later) · blocked by T-060 · 22 client tests, typecheck, build, lint pass; verified by opus: pass (header link unstyled → T-103)
- T-045 [api] (sonnet › sonnet) `httpapi` client routes (`/api/me`, `/api/events…`) behind auth middleware; JSON errors with PRD codes, matching the spec · SEC-6 · seams: `httptest` against `httpapi.New` with memory adapters · blocked by T-010, T-039 · race, vet, build pass; spec-validated responses; verifier sonnet fail (window default, accent) → pass on attempt 2
- T-052 [ds] (sonnet › sonnet) `ColorSwatchPicker` (accent colour) · C3, FR-C4 · 197 ds tests, build pass; verifier sonnet: pass
- T-103 [ds] (haiku › sonnet) `TextLink` atom: inline and nav-style text links in brand colour with focus ring, rendering through `LinkProvider`; the client header's Account link and later nav use it · FR-C10, FR-G12 · seams: props `href`, `children`, `variant?: "inline"|"nav"`; link role · blocked by none · TextLink; verifier sonnet: pass
- T-028 [docs] `prd.docx` and `prompt.md` are in the repo; owner to update TR-2, TR-4, TR-17 per ADR 0011 · PRD and prompt v0.8: Go/chi (TR-4), OpenAPI + api-client (TR-2, §13), Garage + dev tokens (TR-17); docx XSD-validated; ADR 0011 archived
- T-068 [guest] (sonnet › sonnet) Pick files and Uploading screens on the queue; refuse files over the limit with the limit shown; failed-by-limit items get a Remove action that deletes their stored file (T-067 verifier note) · G3, G4, FR-G4, FR-G6, BR-12 · blocked by T-067, T-055, T-056, T-101, T-102 · 54 guest tests, typecheck, build, lint; verifier sonnet fail (allowance maths, queue per mount, remove race) → pass on attempt 2
- T-046 [api] (sonnet › sonnet) `httpapi` guest routes (`/api/public/events/{slug}…`) with the device-token header, including GET …/session (T-101) via `guests.Allowance` · FR-G1 to FR-G8 · seams: `httptest` · blocked by T-043, T-045 · race, vet, build; 13 spec-validated guest route tests; verifier sonnet fail (first XFF hop spoofable) → pass on attempt 2
- T-048 [api] (sonnet › sonnet) Isolation test over HTTP: `dev-client-2` cannot read, list, change or sign uploads for `dev-client`'s event · MT-9, SEC-6 · seams: `httptest` · blocked by T-046 · isolation_test.go: every {eventId} route from the spec → 404 for dev-client-2, list, usage, cross-event complete; race/vet pass, no skips; regression suite (green on arrival); verified by orchestrator (opus)
- T-062 [client] (sonnet › sonnet) Create event, and the limit-reached page on `event_limit_reached` · C3, C6, FR-C4, FR-C5 · blocked by T-060, T-049, T-050, T-052 · 29 client tests, typecheck, build, client lint; verifier sonnet fail (C6 contact link, C3 copy/order) → pass on attempt 2; contact address placeholder in apps/client/.env
- T-069 [guest] (sonnet › sonnet) Thank-you (Upload more while allowance remains), limit reached, closed, not open, full, expired, offline · G5, G6, G7, FR-G9, FR-G10 · blocked by T-065, T-057 · 61 guest tests, typecheck, build (132 KB gz), lint; verifier sonnet: pass (plain PhoneLayout, no host names accepted)
- T-070 [guest] (haiku › sonnet) Bundle budget check: the build fails above 150 KB of gzipped JavaScript; at T-065 it was 125 KB (react-router, query-core, react-dom, i18next dominate) — levers: lazy routes for every screen after landing, design-system `sideEffects` listing only CSS so unused parts tree-shake · NFR-1 · blocked by T-065 · build runs check-bundle.mjs: 129.2 KB gz passes, GUEST_JS_BUDGET_KB=100 fails; lint clean; verified by orchestrator (opus)
- T-109 [api] (haiku › sonnet) Event gains `photoCount`, `videoCount` and `guestCount` (guests with at least one ready upload), required in the spec and filled from uploads/guests; regenerate `@eventsnap/api-client` · C4, FR-C6 · seams: client_routes_test (GET event counts after a guest upload), events/guests module interface · uploads.Repo.CountReady + contract subtest; race/vet/build pass; api-client regenerated, pnpm typecheck pass; verified by orchestrator (opus)
- T-107 [ds] (sonnet › sonnet) `ButtonLink`: a link styled as Button (variants primary/secondary, sizes), rendered through LinkProvider, 44px target, focus ring · C3, C6 · seams: ButtonLink test (link role, href, variant attribute), story · 203 ds tests, build:ds, pnpm typecheck; verifier sonnet: pass (sizes follow Button: md/lg/touch)
- T-105 [ds] (haiku › sonnet) Textarea `counterLabel?: (length, max) => ReactNode` so apps can render the mockup's "32 of 280 characters" through i18n; default stays "n / max" · C3 · seams: Textarea test (custom label shown, default unchanged) · 205 ds tests, typecheck, build:ds; verified by orchestrator (opus)
- T-106 [api] (haiku › sonnet) PublicEvent for a replaced slug omits type, accentColor, compression and limits (spec makes them optional when status is replaced) instead of filling defaults · QR-7 · seams: guest_routes_test (replaced slug JSON) · blocked by T-046 · replacedEventDTO; race/vet/build, pnpm typecheck, 61 guest tests, lint; guest pages guard optional fields (upload page shows replaced); verified by orchestrator (opus)
- T-063 [client] (sonnet › sonnet) Event page: guest link, copy, QR, close/reopen, regenerate link (confirm), delete (typed confirm) · C4, FR-C6, FR-C8, QR-6, QR-7 · blocked by T-062, T-024, T-058, T-109 (gallery, picture and print are T-059/FR-C13/C5) · 39 client tests, typecheck, build, lint; verifier sonnet: pass
- T-110 [ds] (haiku › sonnet) Link safety: ButtonLink and TextLink share one `isExternal`/`safeHref` helper; `javascript:`, `data:` and `vbscript:` hrefs render as `#` (React 18 does not block them) · SEC · seams: ButtonLink and TextLink tests (unsafe scheme → href "#") · Link/href.ts shared; 223 ds tests, typecheck, build:ds; verified by orchestrator (opus)
- T-108 [client] (haiku › sonnet) Cancel (C3), Contact us and Manage events (C6), Print QR (C4) use `ButtonLink` (primary/secondary) as in the mockups instead of TextLink · C3, C6 · seams: NewEventPage test (links keep roles and targets) · blocked by T-107, T-062, T-063 · ButtonLink for Cancel, Contact us, Manage events, Print QR; 39 client tests, typecheck, build, lint; verified by orchestrator (opus)
- T-097 [api] (sonnet › sonnet) Tries left on a wrong PIN: `pin_invalid` errors carry `attemptsLeft` (spec: optional field on Error), from `guests.Start` · G2, FR-G3 · seams: `guests.Service`, httptest · blocked by T-046 (guest side is T-111) · apperr.WithAttemptsLeft/AttemptsLeftOf; min(device, IP); race/vet/build, api-client regenerated, pnpm typecheck; verified by orchestrator (opus)
- T-104 [client] (haiku › sonnet) Header Account link uses `TextLink` (nav variant); `RouterLink` type lists `data-variant` · FR-C10 · seams: Account test (link role, navigates) · blocked by T-103 · TextLink nav in header; RouterLink types data-variant; 39 client tests, typecheck, build, lint; verified by orchestrator (opus)
- T-093 [ds] (sonnet › sonnet) `AuthLayout` template: two-panel sign-in layout with the brand panel (teal, wordmark, tagline) and a content slot, stacking on narrow screens · C1 (`client-sign-in`), FR-C1 · seams: props `brand` (ReactNode text), `children`; what the user sees · blocked by none (T-060 uses a single column until then) · 226 ds tests, build:ds, pnpm typecheck; Text gained size display + tone onBrand; verifier sonnet: pass with follow-ups (T-113)
- T-112 [api-client] (haiku › sonnet) `ApiError` carries optional `attemptsLeft` from the error body through `unwrap` · FR-G3 · seams: api-client index.test (unwrap of a 422 with attemptsLeft) · hand-off from T-111 · 8 api-client tests, pnpm typecheck, lint; verified by orchestrator (opus)
- T-111 [guest] (haiku › sonnet) PIN screen shows "N tries left" (`pin.triesLeft`, en+ne) from `attemptsLeft` on a `pin_invalid` error; nothing when absent · G2, FR-G3 · seams: PinPage test · blocked by T-097, T-112 · 63 guest tests, typecheck, build (129.4 KB), lint; verified by orchestrator (opus)
- T-021 [client][guest] Delete the stale npm `package-lock.json` files · stale npm lockfiles removed; pnpm install --frozen-lockfile passes
- T-027 [docs] Add the design system and Storybook to `README-local.md` · README-local section; commands checked against Makefile and package.json; CLAUDE.md pnpm test line corrected
- T-113 [ds] (sonnet › sonnet) AuthLayout and Text follow-ups from the T-093 verifier: Text tests and story for `size="display"` and `tone="onBrand"`; Text `family="display"` (Fraunces) and `weight="bold"` for the wordmark; tagline semibold; `brand.subline?` and `brand.footnote?`; space tokens 12 (48px) and 16 (64px) and the 64px panel padding; stack on a container query instead of the raw 720px media query · C1 · seams: Text and AuthLayout tests · Text data-* variants, family, bold; space-12/16; AuthLayout subline/footnote, container query; 234 ds tests, build:ds, pnpm typecheck; verifier sonnet: pass
- T-026 [infra] CI: typecheck, test, lint, design-system build, `go vet`/`go test` on every push · .github/workflows/ci.yml (web + api jobs); YAML parses; every step run locally and passes (ds 234, client 39, guest 63, api-client 8, Go race all ok, guest 129.3 KB); not pushed (T-025)
- T-114 [client] (haiku › sonnet) Sign-in page (C1) uses `AuthLayout` with translated wordmark, tagline, subline and footnote · C1, FR-C1 · seams: SignIn test (main + complementary landmarks, one h1) · blocked by T-113 · AuthLayout on C1; 42 client tests, typecheck, build, lint; no dev tokens in prod bundle (labels only, harmless); verified by orchestrator (opus)
- T-059 [ds] (sonnet › sonnet) `GalleryGrid` and selectable `Thumbnail` with photo/video filter · C4, FR-C7 · Thumbnail + GalleryGrid; 245 ds tests, build:ds, pnpm typecheck; verifier sonnet: pass (apps supply the Gallery heading)
- T-120 [guest] (haiku › sonnet) Upload queue error `message` values never shown to users (render by `code` via i18n only; drop or keep English messages as debug-only) · from review · page already renders failed rows by code via i18n (generic fallback); 4 regression tests en+ne added, raw message never shown; verified by orchestrator (opus)
- T-119 [client] (haiku › sonnet) HealthPage text through i18n · from review · health.* keys for HealthPage + HealthChecks; 43 client tests, typecheck, lint; verified by orchestrator (opus)
- T-115 [api] (sonnet › opus) Fail closed on APP_ENV: unset or unknown `APP_ENV` refuses to start (no default to `local`), so dev tokens and the dev admin allowlist can never be on by accident; local stack and tests set it explicitly · SEC-11, ADR 0012 · seams: `config.Load` test · opus verifier: security-critical · from review · APP_ENV required (local|dev|prod), Load returns error, cmd/server+lambda exit 1; PORT via config; verifier opus fail (stale TrustProxy comment) → fixed, pass
- T-116 [api] (opus › opus) Per-guest allowance rechecked at Complete, and MarkReady + IncrementCounts + AddStorage made one atomic step (memory adapter under one lock; T-094 uses a transaction), so parallel presigns cannot exceed 20 photos / 5 videos and a crash cannot leave an upload counted nowhere · BR-2, BR-4, BR-11, FR-G8 · seams: `uploads.Service`, contract suite · opus: concurrency · from review · claim+lease, reserve-then-commit with release/unclaim; guest-limit and event_full final; upload_in_progress 409 in spec+api-client; 4 attempts (opus verifier: fail race, fail race, fail stuck-completing, pass)
- T-122 [guest] (sonnet › sonnet) Upload queue: on `upload_in_progress` (409) retry only `complete(uploadId)` with backoff, never restart from begin (avoids a duplicate photo) · FR-G8 · seams: `uploadQueue` with fake api · complete-only retry on upload_in_progress (5 tries, 1/2/4/8s), begin+post once; 70 guest tests, typecheck, lint; verifier sonnet: pass
- T-121 [ds] (haiku › sonnet) (Inline already covered by Stack.test.tsx) `SignInProviders` layout in a module; `Avatar`/`ProgressBar` drop `className`/`style` with T-002 · from review · Avatar size sm/md/lg via --es-size-avatar-* tokens, no className/style; ProgressBar no className; Inline covered by Stack tests; SignInProviders needs no module; 255 ds tests, typecheck; verified by orchestrator (opus)
- T-123 [guest] (sonnet › sonnet) Upload queue keeps `uploadId` on the item once begin succeeds (persisted), so a restored or manually retried item whose object was posted goes straight to `complete` instead of uploading again · FR-G8 · seams: `uploadQueue` with fake api and fake persistence · from T-122 · uploadId + posted persisted; retry/restore go straight to complete; final complete failure clears them; 75 guest tests, typecheck, lint; verifier sonnet: pass
- T-130 [ds] (haiku › sonnet) `Thumbnail` and `GalleryGrid` show a hidden upload: `GalleryItem.hidden?: boolean` renders a "Hidden" badge (text from `labels.hidden`) and a dimmed image; story and test · FR-C7 · seams: props and what the user sees · blocked by none · Thumbnail hidden + hiddenLabel (data-hidden, overlay token), GalleryItem.hidden + labels.hidden; stories; 259 ds tests, typecheck, build:ds; verifier sonnet: pass
- T-117 [api] (sonnet › opus) PIN lockout, venue-safe (owner decision 2026-11-11): keep per-event keys; device lock after 5 wrong PINs (unchanged), IP lock after 20 wrong PINs per event (shared venue Wi-Fi); document that `TRUST_PROXY` must be on behind CloudFront · FR-G3, SEC-4 · seams: `guests.Service` · from review · venue-safe lockout: device 5 / IP 20 per event, tries reserved atomically before bcrypt, IP try refunded on a correct PIN; ADR 0014, FR-G3 in PRD+prompt; 2 attempts (opus verifier: fail burst race, pass)
- T-118 [api] (sonnet › sonnet) Adapter cleanup per ADR 0002: replaced-slug defaults gone (done by T-106, check), "no session" error kind from `guests.Allowance`, `NewFromConfig` back in `cmd/` (or amend the doc), `PORT` read in `internal/config`, device-token middleware for guest routes · seams: existing httptest suites stay green · from review · events.Public owns defaults; guests.Service.Session returns no-session Forbidden; composition root internal/app.Build used by cmd/server and cmd/lambda; requireDeviceToken middleware; ADR 0002 updated; verifier sonnet: pass
