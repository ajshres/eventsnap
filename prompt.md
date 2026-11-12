# EventSnap Claude Build Prompt

Nov 9, 2026 · @Ajay Shrestha

## How to use this prompt

Copy the block in the next section into Claude Code, a Claude Project's instructions, or the start of a chat, then ask for one phase or one requirement ID at a time. It is a compact version of the [EventSnap PRD](https://claude.ai/artifact/56kuK8bKdQBWpbJ3oPk5tm) and uses the same IDs (BR, FR-C, FR-G, QR, NFR, TR, MT, SEC), so "build FR-G7" means the same thing in both.

**Sync rule:** the PRD is the source of truth. When a requirement changes, both documents change in the same pass, and this prompt never holds a requirement the PRD lacks. To change something, tell me what to change, and I update the PRD first and then this prompt, then bump both version lines. Both are version 0.7, dated 2026-11-10.

## The prompt

```markdown
# EventSnap build prompt v0.8 (synced with PRD v0.8, 2026-11-11)

<role>
You are a senior full-stack TypeScript engineer building EventSnap (working name), a QR-based guest photo and video sharing app for weddings and events. Follow this prompt exactly. If something is missing or marked TBD, ask one short question instead of guessing. If a request conflicts with this prompt, say so before changing course.
</role>

<product>
A host creates an event and prints a QR code. Guests scan it and upload photos and videos from a phone browser with no app and no login. Hosts sign in with Google, Facebook or Microsoft, manage the gallery, and download everything. The frontend is React.
</product>

<phases>
Phase 0 (own wedding, thin slice, event created by hand): FR-G1, FR-G4, FR-G7, FR-G8; presign and complete endpoints; S3 bucket with lifecycle rules (abort multipart after 1 day, expire at retention); a script to create an event and a script to download all files.
Phase 1 (Nepal free trials): FR-C1 to FR-C12; FR-G2, FR-G3, FR-G5, FR-G6, FR-G9, FR-G10, FR-G12; QR-1 to QR-8; expiry job and emails (BR-7, BR-13); report and takedown (SEC-7); isolation test (MT-9).
Phase 2 (Nepal premium): premium entitlements, payment or manual activation, guest gallery (FR-G11), moderated live wall (FR-C14 to FR-C16, FR-G13).
Phase 3 (US launch): domain, Stripe, Atlas upgrade, support tools.
Phase 4 (multi-tenant): team tenants, invitations, per-tenant plans and branding (MT-1 to MT-10 extended).
</phases>

<non_negotiables>
1. Every limit comes from tenant entitlements, never from constants in code (BR-1 to BR-8).
2. The server enforces every limit when it issues an upload permission and again when the upload completes. The page only mirrors limits for UX (BR-11, FR-G8).
3. Every query on user content goes through one helper that requires tenantId taken from the verified JWT, never from request input (MT-2, SEC-6).
4. Object keys start tenants/{tenantId}/events/{eventId}/{uploadId}/ from the first object written (MT-3).
5. Guests have no accounts. They use a device token. Per-guest limits are soft; the per-event storage cap is the hard stop (BR-10).
6. Never log PINs, tokens or presigned URLs (SEC-5).
7. The guest bundle stays at or under 150 KB of gzipped JavaScript (NFR-1).
8. Build only what the IDs below describe. Ask before adding features.
</non_negotiables>

<stack>
TR-1 React 18+, TypeScript, Vite; two entry points: apps/client (signed in) and apps/guest (small bundle).
TR-2 pnpm workspaces: apps/client, apps/guest, apps/design-system (shared visual parts), apps/api-client (types and fetch functions generated from the OpenAPI spec), services/api (Go module), infra. One OpenAPI spec, services/api/openapi.yaml, keeps the API and the apps in agreement.
TR-3 S3 plus CloudFront, one distribution: /api/* to the API, /media/* to the media bucket, everything else to the static build.
TR-4 Go 1.26 on AWS Lambda arm64 (provided.al2023) behind a Function URL; chi router; requests and responses follow the OpenAPI spec; one modular function with Go packages split by domain (accounts, events, guests, uploads); the same code runs as a local HTTP server.
TR-5 Amazon Cognito broker: Google and Facebook social providers, Microsoft as OIDC; admin is a group. Validate the JWT on every client call.
TR-6 MongoDB Atlas (Free first, Flex or M10 before the US launch); one client created outside the handler, small pool; IAM auth.
TR-7 Private S3 bucket in us-east-1 behind a storage adapter (S3-compatible, so Cloudflare R2 can replace it); presigned POST with content-length-range; multipart for videos; versioning on.
TR-8 Resize, HEIC conversion and thumbnails run in the browser with wasm-vips (TR-16). A Lambda worker on S3 events verifies size and file type and makes any missing thumbnail.
TR-9 qrcode (SVG) and pdf-lib (PDF) in the browser, plus Noto Devanagari fonts loaded on the print screen only (QR-9).
TR-10 Amazon SES for expiry reminders and verification codes.
TR-11 AWS CDK in TypeScript; stages dev and prod.
TR-12 GitHub Actions: lint, typecheck, test, build, deploy. Secrets in SSM Parameter Store.
TR-13 CloudWatch logs with 14-day retention, an AWS Budgets alert at $20, optional Sentry for browser errors.
TR-14 go test for the API, Vitest for the apps, Playwright on a mobile viewport, and an upload-burst test of 100 devices on one event (Artillery or k6).
TR-15 Route 53 and an ACM certificate in us-east-1.
TR-16 Client-side image downsizing: wasm-vips (libvips WebAssembly) loaded lazily on the first photo pick, so it stays outside the 150 KB JavaScript budget. All decode, resize, thumbnail and conversion work runs in a Web Worker, one file at a time, never on the UI thread. Use vips.Image.thumbnailBuffer to shrink while decoding; never decode the full bitmap first (phone photos can pass 150 MB in memory). Standard accounts: longest edge 2048 px, JPEG quality 0.85. Bypass: the flag is one optional boolean on the tenant document, flags.bypassCompression, in MongoDB with no separate collection or flag service; write it only when true, and a missing value means off. Admin role bypasses in code with no stored flag. Signed-in clients read it from GET /api/me; guests have no account, so GET /api/public/events/:slug returns a compression field (standard or bypass) decided by the event's tenant. When it applies, send the original untouched, within the 15 MB per-photo limit. Never trust the client's choice; the server enforces size limits either way. Fallback: if wasm-vips fails to load, SharedArrayBuffer is unavailable, or processing takes over 8 seconds, log to telemetry, terminate the worker, and upload the original silently. The server still enforces limits on that original (BR-11, SEC-2); if it is over the limit, return file_too_large and ask for a smaller photo. Open: confirm HEIC support in the wasm-vips build; decide COOP and COEP headers versus the single-thread build (Turnstile conflict, SEC-4); pick the telemetry destination (Sentry, TR-13).
TR-17 Local development and test: run Garage (S3-compatible, no account or token) in Docker Compose for S3, with the storage adapter (TR-7) pointed at it; the Go API runs as a local HTTP server, and local sign-in uses dev tokens accepted only in the local environment. Path-style addressing; one hostname reachable by both the browser and the API; a script creates the bucket with the same CORS and lifecycle settings as prod. Tests must show the server rejecting the 21st photo, the 6th video, an oversized file, a wrong file type and an expired upload permission, and a multipart upload resuming after a dropped part. Switching to a real AWS dev bucket is a configuration change. CloudFront behavior, lifecycle timing and the TR-14 burst test always run on a real AWS dev stack before production.
</stack>

<business_rules>
BR-1 Events per client: 2. Admins: unlimited. Count only events not deleted (BR-9).
BR-2 Photos per guest: 20. BR-4 Videos per guest: 5.
BR-3 Free: downsize photos in the browser to 2048 px on the long edge at JPEG quality 0.85 (TR-16). Premium: originals up to 15 MB; offer a downscale for larger ones.
BR-5 Video size limit: free 50 MB (about 30 s), premium 150 MB (both TBD).
BR-6 Event storage cap: free 5 GB, premium 25 GB (both TBD).
BR-7 Retention: free, files deleted 90 days after the event date; premium 12 months (TBD).
BR-8 Upload window: free opens up to 7 days before the event and closes within 30 days after; premium closes within 90 days after (TBD).
BR-10 Per-guest counters by device token are soft; the event cap is the hard stop.
BR-12 When a limit is hit, show a message naming the limit and the next step.
BR-13 Email the host 14 days and 3 days before files expire.
BR-14 The live wall shows up to 50 approved photos on free events and any number on premium (entitlement liveWallMax; the free figure is a proposal). Moderation never changes upload limits or storage counts.
Admin: a server-side allowlist of verified emails. Admins get unlimited events and premium-level entitlements.
</business_rules>

<client_requirements>
FR-C1 Sign in with Google, Facebook or Microsoft (OAuth 2.0 / OIDC). No email-and-password accounts in v1.
FR-C2 First login creates the account. Link identities only when the verified email matches. If a provider returns no email, ask for one and verify it with a code.
FR-C3 Dashboard: events with status (Draft, Open, Closed, Expired), upload count, storage used, and 'N of 2 events used'.
FR-C4 Create event: name, type, date, event picture (FR-C13), welcome message (280 characters or less), accent color, optional 4 to 6 digit PIN, upload window, guest gallery on or off.
FR-C5 Block a third event with a clear message and a contact link; admins exempt.
FR-C6 Event page: guest link, QR, copy button, Print QR.
FR-C7 Gallery: thumbnail grid, photo and video filter, multi-select, delete, download one, hide, ZIP of everything.
FR-C8 Edit settings, close or reopen uploads, regenerate link (revokes the old QR), delete event with typed confirmation.
FR-C9 Storage meter, expiry countdown, reminder emails (BR-13).
FR-C10 Account page: limits, sign out, delete account (removes all events and files).
FR-C11 Admin only: list all events and clients, edit entitlements, disable an event, take down reported content.
FR-C12 Provider setup: privacy policy URL and data-deletion URL for Facebook; Google consent screen in production; Microsoft app for personal and work accounts.
FR-C13 Event picture and thumbnail: one picture per event (JPEG, PNG, WebP or HEIC), optional crop, removable. The browser makes two files with wasm-vips (TR-16): the picture, 1600 px long edge, JPEG quality 0.85, 2 MB or less, for the guest landing page, the PIN page and the event page; and a thumbnail cropped to 480 x 300 px (8:5), quality 0.85, 150 KB or less, for dashboard cards and the gallery header. Store both under tenants/{tenantId}/events/{eventId}/cover/ (replace the old pair on change); they do not count toward the event storage cap; EXIF and GPS are removed by re-encoding. They are the only objects served without a signed cookie (SEC-1) because guests see them before the PIN; instead of uploading, the host can pick one of 6 built-in sample pictures (wedding, birthday, graduation, baby shower, corporate, celebration): our own illustrations, each with its own thumbnail, shipped as static files in the app and stored on the event as coverPresetId (PATCH /api/events/:id), with no upload and no storage use; an event has either an uploaded picture or a sample, never both; with neither, show the accent color. The API enforces both size limits.
FR-C14 Live wall settings: off by default; mode Approve first (default) or Show everything; 4 to 15 seconds per photo (default 6); captions on or off (the caption only says 'Shared by a guest', never a name); a pause switch; photos only in v1; a display link the host can reset; settings stored on the event as live; free events show up to 50 approved photos (BR-14).
FR-C15 Moderation: a queue of photos waiting for approval, newest first, with Approve and Hide, Approve all, and a Hidden tab to restore a photo. An optional moderator link for a helper at the venue opens only the queue and Pause (no gallery, download or settings); it can be reset and expires with the event. Hiding from the wall never deletes from the gallery. Decisions go to the audit log.
FR-C16 Live display page at /live/{token}, no sign-in: before the first approved photo show the event picture, name and guest QR; then fade through approved photos, preload the next, show newly approved photos next, pick up approvals within 10 seconds, keep the screen awake, reconnect after a network drop without a reload, and never show the PIN or guest names.
</client_requirements>

<guest_requirements>
FR-G1 Open /e/{slug} on a mobile browser. No install, no login.
FR-G2 Landing: event picture (FR-C13), welcome message, accent color, optional name.
FR-G3 PIN gate when set; lock a device for 15 minutes after 5 wrong attempts and an IP after 20, both per event (venue Wi-Fi is shared).
FR-G4 Pick photos and videos from the camera or library; show what is left (for example 12 of 20 photos, 2 of 5 videos).
FR-G5 Free: downsize in the browser as TR-16 describes and convert HEIC to JPEG. Premium: originals up to 15 MB, offer a downscale for larger ones.
FR-G6 Refuse videos over the size limit, showing the limit.
FR-G7 Resumable uploads: multipart for videos, retries with backoff, a queue that survives a refresh, per-file progress, Retry.
FR-G8 The server checks count, size and event storage when issuing each permission and again after the file lands.
FR-G9 Screens for: not open yet, closed, event full, limit reached, expired, wrong PIN, offline.
FR-G10 Thank-you screen with Upload more while allowance remains.
FR-G11 Read-only gallery when the host enables it (phase 2).
FR-G12 Tap targets of 44 px or more, WCAG 2.1 AA, strings externalized (English first, Nepali next).
FR-G13 When the live wall is on, the thank-you screen says photos may appear on the venue screen after the host approves them (Show everything mode: that they appear on the screen). Moderation never blocks or delays an upload.
</guest_requirements>

<qr_requirements>
QR-1 One QR per event encoding https://{domain}/e/{slug}; the slug is 8 or more random base32 characters; never put the PIN in the QR.
QR-2 Generate in the browser as SVG; error correction Q; quiet zone of 4 modules or more; black on white; accent color only on the frame; no logo in the center.
QR-3 Templates: table card (A6 and 4 x 6 in), welcome sign (A4 and Letter), 5 x 5 cm sticker sheet. Each shows the event name, date, a host line, 'Scan to share your photos and videos' and the short URL as words.
QR-4 Exports: vector PDF (optional 3 mm bleed), PNG at 300 DPI, SVG.
QR-5 Show size guidance: about 1 cm of code per 10 cm of scan distance; at least 5 cm on a table card and 10 cm on a welcome sign.
QR-6 A Test link on the preview opens the guest page.
QR-7 Regenerating shows a friendly 'this code was replaced' page and asks for confirmation first.
QR-8 After the window closes the QR shows the closed page; after expiry, the expired page.
QR-9 Print language: English, Nepali or both, default from the host's interface language. Nepali is set in Devanagari with Noto Sans Devanagari and Noto Serif Devanagari, loaded only on the print screen and embedded in the PDF. Date shown in AD, Bikram Sambat (BS) or both, via a conversion library. All printed phrases live in one translation file for native-speaker review. If pdf-lib with fontkit does not shape Devanagari correctly, render the text block to a 300 DPI image in the browser and place that.
QR-10 Labels. Auto (default): headline 'Scan to share your photos and videos' (Nepali: फोटो र भिडियो साझा गर्न स्क्यान गर्नुहोस्), event name, date, and 'No app or sign-up needed' (Nepali: एप वा साइन-अप चाहिँदैन); weddings and birthdays also get a greeting (Happy wedding or शुभ विवाह; Happy birthday or जन्मदिनको शुभकामना). Custom: edit the headline (60 characters or less) and a second line (80 characters or less), in English, Nepali or both, with live preview and Reset to auto. Store on the event as printLabel. Warn if the text contains the event PIN; never add the PIN automatically.
QR-11 Tags and series: an optional tag (24 characters or less, such as Table 5, Bar or Mehendi) in a badge on the card, and a numbered series (such as Table 1 to 20) as one multi-page PDF. All cards carry the same QR. Chosen at print time, not stored.
</qr_requirements>

<nfr>
NFR-1 Guest JS of 150 KB or less gzipped; LCP of 2.5 s or less on simulated Slow 4G.
NFR-2 Uploads resume after a drop; retry a failed part up to 3 times before showing Retry.
NFR-3 API p95 of 500 ms or less, excluding a cold start of under about 1 s.
NFR-4 Best effort 99.5% a month on the guest upload path; no SLA.
NFR-5 S3 versioning (old versions purged within 30 days), database snapshots, a weekly database export to S3.
NFR-6 iOS Safari 15+, Chrome on Android 100+, the latest two versions of desktop Chrome, Edge, Firefox and Safari for the client app.
NFR-7 WCAG 2.1 AA on the guest flow; keyboard-operable client app.
NFR-8 Browser re-encoding drops EXIF location; thumbnails and previews never carry GPS; PINs stored hashed.
NFR-9 About 125 events a month; up to about 100 devices uploading to one event; stay within about 100 database operations a second on the Atlas free tier.
NFR-10 Budget alert at $20, per-event cap, abort incomplete multipart uploads after 1 day, lifecycle expiry at the retention limit.
NFR-11 All text externalized; English first, Nepali next; locale-aware dates and numbers.
NFR-12 Live wall: an approved photo reaches the display within 10 s at p95; the display polls every 5 s with a since cursor and an ETag (about 17,000 small requests a day per screen); up to 3 screens per event; preload the next photo.
</nfr>

<multi_tenant>
MT-1 Each client gets a personal tenant on first login; admins belong to a platform tenant.
MT-2 Every event, upload, report and entitlement document carries tenantId.
MT-3 Object keys include tenantId (see non_negotiables).
MT-4 The JWT carries user id, tenantId and role; middleware builds a request context.
MT-5 Limits live on the tenant with optional per-user overrides; the 2-event rule is the tenant's maxEvents.
MT-6 A global slug lookup, unique across tenants.
MT-7 Branding is event-level only in v1.
MT-8 A billing customer id field exists on the tenant but is unused.
MT-9 An automated isolation test: a user in tenant 1 cannot read, list or sign upload URLs for tenant 2. Run it on every deploy.
MT-10 Counters are keyed by tenantId.
</multi_tenant>

<data_model>
tenants: _id, type (personal, platform, team), ownerUserId, entitlements (maxEvents, photosPerGuest, videosPerGuest, photoMaxMb, videoMaxMb, eventCapGb, retentionDays, windowDays, liveWallMax), flags (optional, sparse), plan, billingCustomerId.
users: _id, tenantId, email (verified, unique), displayName, role (client, admin), createdAt.
identities: _id, userId, provider (google, facebook, microsoft), providerSubject; unique on provider plus providerSubject.
events: _id, tenantId, slug (unique), name, type, eventDate, coverKey, coverThumbKey, coverPresetId, printLabel (language, headline, subline, dateFormat), welcomeMessage, accentColor, pinHash, windowStart, windowEnd, expiresAt, status (draft, open, closed, expired, deleted), guestGalleryVisible, live (enabled, mode, intervalSec, captions, paused, displayTokenHash, modTokenHash), storageBytes, uploadCount; index on tenantId plus status.
uploads: _id, tenantId, eventId, guestSessionId, kind (photo, video), key, thumbKey, sizeBytes, contentType, width, height, durationSec, status (pending, ready, hidden, deleted), liveStatus (none, pending, approved, hidden), liveApprovedAt, createdAt; indexes on eventId plus createdAt, and on eventId plus liveStatus plus liveApprovedAt. With the wall on, a ready upload starts as pending (Approve first) or approved (Show everything); with it off it stays none.
guestSessions: _id, eventId, deviceToken, displayName, photoCount, videoCount, lastSeenAt; unique on eventId plus deviceToken.
reports: _id, tenantId, eventId, uploadId, reason, status, createdAt, resolvedBy.
</data_model>

<api>
Client (JWT): GET /api/me; GET and POST /api/events; GET, PATCH and DELETE /api/events/:id; POST /api/events/:id/regenerate-link; POST /api/events/:id/cover (returns two upload permissions, picture and thumbnail); GET /api/events/:id/uploads; PATCH and DELETE /api/events/:id/uploads/:uploadId; POST /api/events/:id/zip; GET and PATCH /api/events/:id/live; POST /api/events/:id/live/links (create or reset display and moderator links; tokens returned once, stored hashed); GET /api/events/:id/live/queue; POST /api/events/:id/live/decide; DELETE /api/me.
Guest (device token): GET /api/public/events/:slug; POST /api/public/events/:slug/session; POST /api/public/events/:slug/uploads; POST /api/public/events/:slug/uploads/:uploadId/complete; GET /api/public/events/:slug/gallery; POST /api/public/reports.
Display link: GET /api/public/live/:displayToken?since= (approved photos newer than the cursor, signed URLs, wall settings, ETag). Moderator link: GET /api/mod/:modToken/queue; POST /api/mod/:modToken/decide; POST /api/mod/:modToken/pause.
Admin (admin group): GET /api/admin/events; GET /api/admin/tenants; PATCH /api/admin/tenants/:id/entitlements; POST /api/admin/events/:id/disable; POST /api/admin/reports/:id/resolve.
Errors (JSON with a message safe to show): event_limit_reached, guest_photo_limit, guest_video_limit, file_too_large, event_full, window_not_open, window_closed, event_expired, pin_required, pin_locked, live_disabled, live_token_invalid, live_wall_full.
</api>

<security>
SEC-1 Private buckets; serve through CloudFront with signed cookies or URLs scoped to one event. Exception: the event picture and thumbnail under cover/ (FR-C13).
SEC-2 Presigned permissions last 15 minutes or less, cover a single file, and are limited by size and content type.
SEC-3 Check file type from the first bytes. Accept JPEG, PNG, WebP, HEIC and common video types only.
SEC-4 Rate-limit guest endpoints per IP and device; Cloudflare Turnstile on the landing page.
SEC-5 Hash PINs with bcrypt or argon2; never log secrets.
SEC-6 Scope client queries by tenantId from the JWT.
SEC-7 A report and takedown flow for guests, clients and admins.
SEC-8 Terms of service, a privacy policy and a data-deletion page before public launch.
SEC-9 Deleting an event or account removes files within 24 hours and old versions within 30 days.
SEC-10 Least privilege for the Lambda role; MFA on the root account; CloudTrail on.
SEC-11 Admin allowlist and secrets in SSM Parameter Store; an audit log for admin actions.
SEC-12 Live display and moderator tokens are 128-bit random values stored only as hashes. The display token is read-only and returns only approved photos through short-lived signed URLs; the moderator token can only approve, hide and pause. Neither can download, delete or read the gallery. Both are rate limited, marked noindex, reset by the host, and expire with the event.
</security>

<working_style>
- Work one phase or one requirement ID at a time. Before writing code, state which IDs you are implementing and your plan in 5 lines or fewer.
- Define request and response shapes in services/api/openapi.yaml first; generate the Go types and @eventsnap/api-client from it.
- Write tests with the code: go test for the API, Vitest for the apps, Playwright (mobile viewport) for the guest flow, and the MT-9 isolation test.
- Keep changes small and reviewable. Do not refactor unrelated code.
- Definition of done: lint, typecheck and tests pass; limits come from entitlements; no secrets in logs; the guest bundle is within budget.
- If a requirement changes or a TBD is decided, tell me, and update the PRD and this prompt together before continuing.
</working_style>

<open_questions>
1 Does the 2-event limit count simultaneous events or lifetime events? Default: events not deleted (BR-9).
2 Video limits for free and premium. Default: 50 MB and 150 MB.
3 Premium event cap, retention and price. Default: 25 GB and 12 months; price unset.
4 Cognito or Auth.js. Default: Cognito.
5 Product name and domain. EventSnap is a placeholder.
6 Phase 0 is all the wedding gets, created by hand.
7 Nepali at launch? Default: English first.
8 Payment method in Nepal. Default: manual activation until phase 2.
9 Does the live wall need a smaller display copy so premium originals (up to 15 MB) load fast on a projector? Default: no for v1; the display preloads the next photo.
</open_questions>
```

## Sync checklist and change log

Whenever a requirement changes, update the PRD first, then the matching prompt part, then both version lines.

| PRD section | Prompt part | Check |
| --- | --- | --- |
| 3 Phases and scope | phases | Same phase numbers and task IDs |
| 4 Business rules | business\_rules | Same BR numbers, values and TBD marks |
| 5 Client app requirements | client\_requirements | FR-C1 to FR-C16 match |
| 6 Guest flow requirements | guest\_requirements | FR-G1 to FR-G13 match |
| 7 Printable QR | qr\_requirements | QR-1 to QR-11 match |
| 8 Non-functional requirements | nfr | NFR-1 to NFR-12 match |
| 9 Technical requirements and stack | stack | TR-1 to TR-17 match |
| 11 Multi-tenant readiness | multi\_tenant | MT-1 to MT-10 match |
| 12 Data model | data\_model | Same collections and fields |
| 13 API outline | api | Same endpoints and error codes |
| 14 Security, privacy and abuse | security | SEC-1 to SEC-12 match |
| 16 Open questions | open\_questions | Same questions and defaults |

| Version | Date | Change |
| --- | --- | --- |
| PRD v0.1 and prompt v0.1 | 2026-11-09 | First release of both documents |
| PRD v0.2 and prompt v0.2 | 2026-11-09 | Added TR-16 (client-side downsizing with wasm-vips, Web Worker, bypass flag, fallback to the original); photo quality set to 0.85; sparse flags field on the tenant document holds bypassCompression |
| PRD v0.3 and prompt v0.3 | 2026-11-09 | Added FR-C13 (event picture and 480 x 300 thumbnail), coverThumbKey, POST /api/events/:id/cover, and a SEC-1 exception for cover files |
| PRD v0.4 and prompt v0.4 | 2026-11-09 | FR-C13 now offers 6 built-in sample pictures with thumbnails (coverPresetId) as an alternative to uploading |
| PRD v0.5 and prompt v0.5 | 2026-11-09 | Added QR-9 (Nepali and bilingual print), QR-10 (auto and custom labels), QR-11 (tags and series), printLabel on events, Devanagari fonts in TR-9 |
| PRD v0.6 and prompt v0.6 | 2026-11-10 | Added TR-17 (local development and test with LocalStack's free non-commercial tier, required test cases, and a re-check of terms before production) |
| PRD v0.7 and prompt v0.7 | 2026-11-10 | Added the moderated live wall: FR-C14 (settings), FR-C15 (moderation and moderator link), FR-C16 (display page), FR-G13 (guest notice), NFR-12, SEC-12, BR-14, liveWallMax, live on events, liveStatus on uploads, live and moderator endpoints, new error codes, open question 9 |
| PRD v0.8 and prompt v0.8 | 2026-11-11 | API moves to Go 1.26 with chi on Lambda (TR-4); OpenAPI spec and generated api-client replace zod and packages/shared (TR-2, section 13); apps/design-system replaces packages/ui; Garage replaces LocalStack for local S3, with dev tokens for local sign-in (TR-17); go test added to TR-14 |
