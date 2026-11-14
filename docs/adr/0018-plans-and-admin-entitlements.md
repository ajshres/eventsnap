# 0018. Plans Free, Pro, Premium and admin-edited entitlements

- Status: Accepted
- Date: 2026-11-14

## Context

Every tenant carries its own entitlements record, copied from a plan seed when the tenant is created and read at enforcement time (ADR 0013, MT-5): events per account (BR-1), photos and videos per guest per event, photo and video size, event storage cap, retention, upload window and live-wall size. Until now there was one client plan (Free) and no way to change a tenant's limits. FR-C11 asks for an admin view that lists clients and edits entitlements. The owner wants three selectable plans (Free, and the paid Pro and Premium) and also hand-set values for one account.

## Decision

- **Plans** are named presets of all nine entitlements, defined in one place (`services/api/internal/accounts/plans.go`) and served to the admin app by `GET /api/admin/plans`, so the app never hard-codes them:

  | Entitlement | Free | Pro | Premium |
  |---|---|---|---|
  | Events per account (`maxEvents`, 0 = unlimited) | 2 | 5 | 20 |
  | Photos per guest per event | 20 | 50 | 100 |
  | Videos per guest per event | 5 | 10 | 20 |
  | Photo size (MB) | 15 | 15 | 25 |
  | Video size (MB) | 50 | 150 | 300 |
  | Storage per event (GB) | 5 | 10 | 25 |
  | Retention (days) | 90 | 180 | 365 |
  | Upload window (days) | 30 | 60 | 90 |
  | Live wall photos (0 = unlimited) | 50 | 200 | 0 |

- A tenant's `plan` is `free`, `pro`, `premium` or `custom` (admins' platform tenant stays `platform`). New client tenants start on Free.
- **Setting entitlements** (`PATCH /api/admin/tenants/{tenantId}/entitlements`, admin only):
  - with a preset plan and no values, the preset's values are copied onto the tenant;
  - with `custom` and all nine values, those values are stored as given, each within its allowed range (below); anything else is `invalid_request`.
  - Only personal (client) tenants can be edited; the platform tenant is `forbidden`.
- **Ranges** for custom values: events 0–1000, photos per guest 1–1000, videos per guest 0–200, photo size 1–100 MB, video size 1–2048 MB, storage 1–1000 GB, retention 1–3650 days, window 1–365 days, live wall 0–10000.
- Copy semantics stay: changing a preset's numbers later never changes tenants already on it. A new value applies to the tenant's existing events from the next upload (limits are read at confirm time). Lowering events per account never deletes events; it only blocks new ones.
- `GET /api/admin/tenants` lists every client tenant with its owner's email, plan, entitlements and active event count. Non-admins get `forbidden` on every `/api/admin/*` route; the role comes from the verified principal only.
- Payment is out of scope: an admin sets the plan by hand after payment arrives.

## Consequences

- Paid plans can be sold before any payment integration: the admin switches the plan.
- Preset numbers are a one-file change, reviewed like code.
- `custom` loses which paid plan the account started from; an audit log of admin actions (SEC-11) will record who changed what and is its own task.
- Compression bypass for paid plans (BR-3: originals for premium) is not decided here; today only the per-tenant flag and admins bypass.
