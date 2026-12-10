# EventSnap architecture

A map of what exists today. The reasons are in `docs/adr/`; the frontend rules are in `docs/design-system-architecture.md`.

## Repository

```
apps/client          host app (desktop): sign-in, dashboard, events, print, live wall settings
apps/guest           guest app (phone): landing, PIN, upload, live moderator and display
apps/design-system   @eventsnap/design-system: tokens, components, templates, Storybook   ADR 0003, 0004
apps/api-client      @eventsnap/api-client, generated from the OpenAPI spec               ADR 0009
services/api         Go API: local server and AWS Lambda                                   ADR 0002
eventsnap-mockups    static HTML prototype (PRD v0.7), the visual source of truth
infra/local          Docker Compose support files (Garage, CORS, lifecycle)
docs/                ADRs, frozen frontend rules, archive (never read)
```

## Frontend

- **Design system:** client and guest consume the design system's prebuilt `dist/` (ADR 0003).
- **Styling:** everything visual comes from the design system; apps write layout-only CSS Modules (ADR 0005).
- **Tokens:** base → semantic → component, with a modular type scale (ADR 0004).
- **Data and text:** React Router and TanStack Query (ADR 0006); react-i18next for English and Nepali (ADR 0007).
- **App folders:** `src/pages/`, `src/organisms/`, `src/molecules/` and `src/api/`.

Design-system contents today:

| Layer | Contents |
|---|---|
| atoms | Avatar, Badge, Button, ButtonLink, Card, Eyebrow, Heading, Inline, Input, Label, Link, ProgressBar, QrCode, Select, Stack, Switch, Text, Textarea, TextLink |
| molecules | AllowanceCounter, ColorSwatchPicker, ConfirmDialog, CopyField, FilePicker, FormField, NoticePanel, PinInput, SignInProviders, Stat, Thumbnail, UploadRow, UsageMeter |
| organisms | AppHeader, EmptySlotCard, EventCard, EventHero, GalleryGrid |
| templates | AuthLayout, DesktopLayout, PhoneLayout |

## API

```
services/api/
  cmd/server, cmd/lambda   composition roots
  internal/
    apperr/    PRD error codes as values
    auth/      principal from the request; dev tokens locally (ADR 0012)
    config/    reads the environment
    httpapi/   HTTP adapter (routes, decoding, error → status)
    accounts/  tenants, users, entitlements, compression flag
    events/    events: create, edit, close, new link, public lookup; edits are versioned (stale write is ErrConflict, Service retries once, then 409 edit_conflict; ADR 0013)
    guests/    guest sessions, PIN check and lockout (IP counter keyed by IPv4 or IPv6 /64), allowance
    uploads/   Begin and Complete behind a Storage port (S3 / fake); Complete claims the upload (2-min lease), reserves the guest slot and event bytes atomically, then marks it ready; host gallery (tenant-scoped): List (cursor paged, newest first), SetHidden (hidden is finished, frees nothing), Delete (gives event bytes back, never the guest slot), DownloadURL; 15-min signed GET URLs
    zips/      ZIP of an event, all files or a selection, as a background job (ADR 0020): Start and StartSelected (1 to 1,000 ids; one job per selection, at most 3 active per event, enforced atomically by `InsertWithinCap`; Mongo uses the `zip_guards` collection), Get with poll hint and 15-min link, Build streams the chosen ready and hidden uploads; when a job is ready it emails the tenant owner a link to the event page (`CLIENT_URL/events/{id}`, never a download link)
    notify/    Mailer port over SMTP: Mailpit locally, Gmail for trials, SES SMTP in prod (ADR 0016, T-168)
```

Endpoints today:
- `GET /api/healthz`
- client routes (`/api/me`, `/api/events…`, gallery `/api/events/{id}/uploads…`, `/api/events/{id}/zip…` (T-138)) behind auth (T-045, T-128); guest routes (`/api/public/events/{slug}…`, device token, PIN lockout: device 5 / IP 20 per event, `TRUST_PROXY` for the last forwarded hop) (T-046); services built in `app.Build` (`internal/app`) on the MongoDB repos when `MONGO_URI` is set (required for `dev`/`prod`), on memory repos otherwise (T-047)

## CI

`.github/workflows/ci.yml` runs on every push and pull request: job `web` (design-system build, typecheck, tests, lint, client and guest builds with the bundle budget) and job `api` (`gofmt`, `go vet`, `go test -race`).

## Local stack

Docker Compose runs Garage (S3), MongoDB, Mailpit (SES), the Go API with hot reload, and both Vite apps. See `README-local.md`.
