# 0012. Local sign-in with fixed dev tokens

- Status: Accepted
- Date: 2026-11-11

## Context

Hosts and admins will sign in through Cognito with Google, Facebook or Microsoft (FR-C1, TR-5). Setting up those providers takes accounts and app registrations the project does not have yet, but every client and admin feature needs a signed-in caller, and the MT-9 isolation test needs two clients.

## Decision

- The API has an `auth` module with one interface: it turns a request into a **principal** (user id, tenant id, role, email; MT-4) or an error.
- **Dev adapter** (used only when `APP_ENV=local`): `Authorization: Bearer <token>` with fixed tokens.

  | Token | Principal |
  |---|---|
  | `dev-admin` | Admin, `admin@eventsnap.local`, platform tenant (unlimited events) |
  | `dev-client` | Client, `client@eventsnap.local`, own personal tenant |
  | `dev-client-2` | Client, `client2@eventsnap.local`, a second personal tenant (isolation tests) |

  Users and tenants are created on first use, exactly as a first real sign-in would (MT-1).
- In any other environment the dev adapter is not wired, so dev tokens are rejected. A test pins this.
- The client app shows a "Sign in as admin" / "Sign in as client" screen in development builds only; production builds show the provider buttons (C1).
- Admin status comes from a server-side allowlist of emails, never from the request (PRD section 2).
- Later, a Cognito adapter validates the JWT behind the same interface; no caller changes.

## Consequences

- Every client and admin feature can be built and tested now.
- Guests are unaffected: they use a device token, not these.
