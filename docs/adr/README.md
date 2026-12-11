# Architecture decision records

Current decisions only. A superseded ADR moves to `docs/archive/adr/` and is removed from this list. Its replacement restates everything still true.

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-monorepo-layout.md) | Monorepo layout with pnpm workspaces | Accepted |
| [0002](0002-go-api-deep-modules.md) | Go API built from deep modules; `uploads` first | Accepted |
| [0003](0003-design-system-prebuilt.md) | Design system consumed as a prebuilt package | Accepted |
| [0004](0004-tokens-and-type-scale.md) | Base, semantic and component tokens; modular type scale | Accepted |
| [0005](0005-layout-only-css-in-apps.md) | Apps write layout CSS only; gaps become design-system tasks | Accepted |
| [0006](0006-react-router-tanstack-query.md) | React Router and TanStack Query | Accepted |
| [0007](0007-i18n-english-nepali.md) | i18n with react-i18next, English and Nepali | Accepted |
| [0008](0008-docs-tasks-adr-archive.md) | Documentation process: TASKS.md, ADRs, archive | Accepted |
| [0009](0009-openapi-spec-first.md) | OpenAPI spec as the API contract | Accepted |
| [0010](0010-tdd-separate-test-agent.md) | TDD for all work; tests by a separate agent; sized tasks, verification, retries, run logs | Accepted |
| [0012](0012-dev-sign-in-tokens.md) | Local sign-in with fixed dev tokens for admin and clients | Accepted |
| [0013](0013-tenant-scoped-repositories.md) | MongoDB behind tenant-scoped repository ports | Accepted |
| [0014](0014-pin-lockout-device-and-venue-ip.md) | PIN lockout: device 5, IP 20, per event | Accepted |
| [0016](0016-email-over-smtp.md) | Email goes out over SMTP everywhere (Mailpit, Gmail, SES) | Accepted |
| [0018](0018-plans-and-admin-entitlements.md) | Plans Free, Pro, Premium and admin-edited entitlements | Accepted |
| [0019](0019-sign-in-google-facebook-outlook.md) | Sign-in with Google, Facebook and Outlook through Cognito | Accepted |
| [0020](0020-zip-of-all-or-selected-files.md) | Download as ZIP: all files or a selection, background job, polled, cleaned up after a day | Accepted |
| [0021](0021-gallery-justified-row-mosaic.md) | Host gallery as a justified-row mosaic of equal square tiles | Accepted |
| [0022](0022-browser-made-gallery-thumbnails.md) | Gallery thumbnails made in the guest's browser (512 px square JPEG), a second object of the same upload | Accepted |
| [0023](0023-sticky-bars-take-turns-below-the-app-header.md) | Sticky bars: the app header stays; one page bar at a time sits under it (action bar, then gallery toolbar) | Accepted |

## Template

```
# NNNN. Title

- Status: Proposed | Accepted
- Date: YYYY-MM-DD

## Context
What forces the decision. Self-contained: never rely on archived ADRs.

## Decision
What we do.

## Consequences
What gets easier, what gets harder, what follows.
```
