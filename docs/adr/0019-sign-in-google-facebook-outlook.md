# 0019. Sign-in with Google, Facebook and Outlook through Cognito

- Status: Accepted
- Date: 2026-11-14

## Context

Hosts and admins sign in with a social account; there are no email-and-password accounts (FR-C1). Cognito brokers the providers (TR-5). Today the API only knows the fixed dev tokens of ADR 0012. The owner chose three providers: Google, Facebook and **Outlook** (personal Microsoft accounts). Account linking must never let one person take over another's account (FR-C2). Cognito costs nothing at our size: Google and Facebook users count against 10,000 free monthly users, Outlook (OIDC federation) against 50, then $0.015 each.

## Decision

- **Providers:** Google and Facebook as Cognito social providers; Outlook as a Cognito OIDC provider whose issuer is Microsoft's consumers tenant (`https://login.microsoftonline.com/9188040d-6c67-4c5b-b112-36a304b66dad/v2.0`), so only personal accounts (outlook.com, hotmail.com, live.com) can sign in. Work and school accounts are not offered (narrows FR-C12).
- **One button signs up and signs in.** The first sign-in creates the user and a personal tenant (MT-1).
- **The account is the verified email**, lowercased. The API stores each sign-in identity (issuer, subject, provider) on the user. A sign-in whose identity is unknown but whose verified email matches an existing user is linked to that user; otherwise a new user and tenant are created. Linking happens in the API, so Cognito needs no Lambda.
- **Which emails are trusted:** Google's `email_verified`; Facebook's email (Facebook returns only confirmed emails); Outlook's email (the consumers tenant's email is the account name, verified by Microsoft). Any other provider or issuer is rejected.
- **No email, no account:** a Facebook account without an email gets `email_required` (403) and the app says "Your Facebook account has no email. Continue with Google or Outlook instead." There is no ask-and-verify-by-code flow in v1 (FR-C2's fallback is dropped for now).
- **Admins** are only the server-side allowlist (`ADMIN_EMAILS`), matched on the verified email. Cognito groups are ignored.
- **API:** the `auth` module gets an OIDC adapter behind the existing `Authenticator` interface. It validates the Cognito **ID token** sent as `Authorization: Bearer` on every call: signature from the issuer's JWKS (cached, refreshed on an unknown key id), RS256 only, `iss`, `aud` (the app client id), `token_use = id`, `exp`/`nbf` with 60 s skew. It then asks `accounts` to resolve the identity to a principal. Configuration: `OIDC_ISSUER`, `OIDC_CLIENT_ID`, and optional `OIDC_JWKS_URL` when the keys must be fetched from another address than the issuer's (the local stand-in, reached inside Docker as `oidc:8080`); `iss` is always compared with `OIDC_ISSUER`. `APP_ENV=dev|prod` without them fails to start.
- **Local:** `APP_ENV=local` accepts the dev tokens (ADR 0012) and OIDC tokens. Docker Compose runs `mock-oauth2-server` as a stand-in issuer whose tokens carry Cognito-shaped claims (`email`, `email_verified`, `identities`, `token_use`), so the real redirect flow runs on a laptop.
- **Client app:** `oidc-client-ts`, authorization code with PKCE. The provider buttons pass `identity_provider` (Google, Facebook, Outlook) so Cognito skips its own page. Callback route `/auth/callback`. Tokens live in `localStorage` (new tabs stay signed in) and renew silently with the refresh token. Sign out clears them and calls Cognito's logout. The guest app never loads the library.
- **Real Cognito setup** (user pool, app client, Google, Meta and Microsoft app registrations) is a separate infra task with T-091.

## Consequences

- Hosts can sign in for real once the Cognito pool exists; until then the local stand-in exercises the same code.
- One email, one account, whichever provider is used.
- Facebook users without an email must use another provider.
- Moving off Cognito later means pointing `OIDC_ISSUER` at another issuer and keeping the claim mapping.
