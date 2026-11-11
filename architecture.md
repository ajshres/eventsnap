# EventSnap architecture

A map of what exists today. The reasons are in `docs/adr/`; the frontend rules are in `docs/design-system-architecture.md`.

## Repository

```
apps/client          host app (desktop): sign-in, dashboard, events, print, live wall settings
apps/guest           guest app (phone): landing, PIN, upload, live moderator and display
apps/design-system   @eventsnap/design-system: tokens, components, templates, Storybook   ADR 0003, 0004
apps/api-client      @eventsnap/api-client, generated from the OpenAPI spec (planned)     ADR 0009
services/api         Go API: local server and AWS Lambda                                   ADR 0002
eventsnap-mockups    static HTML prototype (PRD v0.7), the visual source of truth
infra/local          Docker Compose support files (Garage, CORS, lifecycle)
docs/                ADRs, frozen frontend rules, archive (never read)
```

## Frontend

- **Design system:** client and guest consume the design system's prebuilt `dist/` (ADR 0003).
- **Styling:** everything visual comes from the design system; apps write layout-only CSS Modules (ADR 0005).
- **Tokens:** base → semantic → component, with a modular type scale (ADR 0004).
- **Data and text:** React Router and TanStack Query (ADR 0006); react-i18next for English and Nepali (ADR 0007). Both are planned, not yet installed.
- **App folders:** `src/pages/`, `src/organisms/`, `src/molecules/` and `src/api/`.

Design-system contents today:

| Layer | Contents |
|---|---|
| atoms | Button, Input, Label, Text, Heading, Eyebrow, Badge, Avatar, ProgressBar, Card |
| molecules | FormField, Stat, UsageMeter |
| organisms | AppHeader |
| templates | PhoneLayout, DesktopLayout |

## API

```
services/api/
  cmd/server, cmd/lambda   composition roots
  internal/
    config/    reads the environment
    httpapi/   HTTP adapter (routes, decoding, error → status)
    uploads/   deep module: Begin / Confirm / Ping       (built)
    events/    deep module: events, PIN check-in        (planned)
    notify/    Mailer port: smtp locally, ses in prod    (planned)
```

Endpoints today:
- `GET /api/healthz`
- local only: `POST /api/dev/presign`, `GET /api/dev/confirm`

## Local stack

Docker Compose runs Garage (S3), MongoDB, Mailpit (SES), the Go API with hot reload, and both Vite apps. See `README-local.md`.
