# EventSnap local stack

Everything runs in Docker. Nothing here needs an AWS account, a LocalStack token or an internet connection after the first image pull.

## Start

```
cp .env.example .env        # once (make up does this for you)
docker compose up --build   # or: make up
```

First start takes a few minutes (images, Go modules, pnpm install). Then:

| What | URL |
| --- | --- |
| Client app (React) | http://localhost:5173 |
| Guest app (React) | http://localhost:5174 |
| API health | http://localhost:8080/api/healthz |
| Mailpit (every email the app sends) | http://localhost:8025 |
| Local test sign-in provider (`oidc`) | http://localhost:8090/cognito |
| S3 API (Garage), used by the browser for uploads | http://localhost:3900 |
| MongoDB | mongodb://localhost:27017/eventsnap |

Check it end to end (needs Node 22 on your machine):

```
node scripts/smoke.mjs      # or: make smoke
```

It runs the whole flow and stops at the first failure: health; the dev host (`dev-client`) signs in and creates an event; a guest joins and gets a presigned POST; the file goes to Garage and the upload completes; the host gallery lists it; Download all builds a ZIP that the link downloads (one entry); and an oversized file is refused. It deletes its own event afterwards (and any leftover `Smoke ...` events from a crashed run), so you can run it repeatedly. If the last step prints WARN, Garage does not enforce `content-length-range`; the server's check when an upload completes (BR-11) is then the only size limit locally, and you test that rule on real AWS.

You can also open the guest app, pick a photo, and watch the log.

## Components

| Service | Image | Stands in for |
| --- | --- | --- |
| garage | dxflrs/garage:v2.5.0 | S3 (single node; creates the key and bucket from `.env`) |
| s3-init | amazon/aws-cli | One-shot job that applies CORS and lifecycle rules like production |
| mongo | mongo:7.0 | MongoDB Atlas |
| mailpit | axllent/mailpit | Amazon SES |
| oidc | ghcr.io/navikt/mock-oauth2-server:2.1.11 | Cognito (sign-in with Google, Facebook, Outlook; ADR 0019) |
| api | golang:1.24-alpine + air | Lambda (the same code runs as a plain server with hot reload) |
| web | node:22-alpine | CloudFront and S3 static hosting (two Vite dev servers) |
| lambda (optional) | AWS provided.al2023 base | The real Lambda build, with the runtime emulator |

Not emulated locally: real Cognito and the social providers (see below for the stand-in), CloudFront signed cookies, Turnstile. `APP_ENV` is required (`local`, `dev` or `prod`); the API refuses to start without it, and docker-compose sets `local`. docker-compose runs the API with `APP_ENV=local`, which accepts the development tokens `dev-client` and `dev-admin` (ADR 0012), so you can use the client without Google, Facebook or Microsoft. CloudFront behavior, lifecycle timing, versioning, Cognito and the 100-device burst test run on a real AWS dev stack before production (TR-17).

**Production lifecycle:** the production bucket needs the same rules as `infra/local/lifecycle.json`, including `zips/` objects expiring after 1 day (ADR 0017). S3 runs lifecycle rules about once a day, so a zip can outlive its day by some hours.

## Day to day

```
make logs      # follow all logs
make down      # stop, keep data
make reset     # stop and delete the database and uploaded files
```

The Go API reloads when you save a `.go` file. The React apps reload through Vite. Edit files on your machine as usual.

Run the Go API without Docker (needs Go 1.26 and the other services running): `cd services/api && S3_ENDPOINT_INTERNAL=http://localhost:3900 MONGO_URI="mongodb://localhost:27017/eventsnap?directConnection=true" SMTP_HOST=localhost SMTP_PORT=1025 S3_ACCESS_KEY=... S3_SECRET_KEY=... go run ./cmd/server` (use the values in `.env`).

**MongoDB is a single-node replica set** (`rs0`), so transactions work as on Atlas. Inside Docker the address is `mongodb://mongo:27017/eventsnap?replicaSet=rs0`; from your machine add `?directConnection=true`, because the set advertises the in-Docker name `mongo`.

**Repository tests against MongoDB** are skipped unless `MONGO_TEST_URI` is set:

```
cd services/api && MONGO_TEST_URI="mongodb://localhost:27017/?directConnection=true" go test ./...
```

**Storage tests against Garage** are skipped unless `UPLOADS_TEST_S3_ENDPOINT` is set:

```
set -a; . ./.env; set +a
cd services/api && UPLOADS_TEST_S3_ENDPOINT=http://localhost:3900 go test ./internal/uploads/
```

## Sign in with the local test provider

`oidc` (mock-oauth2-server) stands in for Cognito on http://localhost:8090. Its issuer is `http://localhost:8090/cognito` and its ID tokens carry Cognito-shaped claims: `email`, `email_verified`, `identities`, `token_use=id` and `aud=eventsnap-local`. It never contacts Google, Facebook or Microsoft. The real redirect flow runs against it (ADR 0019).

Wiring (defaults in `docker-compose.yml`, override in `.env`):

- API: `OIDC_ISSUER=http://localhost:8090/cognito`, `OIDC_CLIENT_ID=eventsnap-local`, `OIDC_JWKS_URL=http://oidc:8080/cognito/jwks`.
- Client: `VITE_OIDC_AUTHORITY` (same as `OIDC_ISSUER`) and `VITE_OIDC_CLIENT_ID`.
- Why `OIDC_JWKS_URL`: the token `iss` is the address the caller used, so browser tokens say `localhost:8090`, which inside the API container is not the provider. The API must compare `iss` with `OIDC_ISSUER` exactly, but fetch the signing keys from `OIDC_JWKS_URL` when it is set (otherwise from the issuer's discovery document).

To sign in as a particular user, start the sign-in; on the provider's login page type any username and paste claims JSON in the claims box. Defaults (Google user `host@example.com`) apply when you paste nothing. `sub` should be unique per person.

Google user:

```
{"sub":"g-1","email":"ann@gmail.com","email_verified":true,"token_use":"id","aud":["eventsnap-local"],"identities":[{"providerName":"Google","userId":"g-1"}]}
```

Facebook user:

```
{"sub":"f-1","email":"bob@example.com","email_verified":true,"token_use":"id","aud":["eventsnap-local"],"identities":[{"providerName":"Facebook","userId":"f-1"}]}
```

Outlook user (Cognito names an OIDC provider by the name you gave it):

```
{"sub":"o-1","email":"cy@outlook.com","email_verified":true,"token_use":"id","aud":["eventsnap-local"],"identities":[{"providerName":"Outlook","userId":"o-1"}]}
```

Facebook user with no email (the app shows the `email_required` message):

```
{"sub":"f-2","token_use":"id","aud":["eventsnap-local"],"identities":[{"providerName":"Facebook","userId":"f-2"}]}
```

Get a token without the browser (for curl): `curl -s -d grant_type=client_credentials -d client_id=eventsnap-local -d client_secret=x localhost:8090/cognito/token`; it returns the default claims.

## Design system and Storybook

The shared UI lives in `apps/design-system`. The client and guest apps use its built `dist/` folder, not its source. After you change it, run `make ds` before you run or type-check the apps. See [apps/design-system/README.md](apps/design-system/README.md) for details.

```
make storybook   # opens Storybook on http://localhost:6006
pnpm test        # runs the tests of the workspace packages (the design system's included)
```

Storybook runs on your machine, not in Docker, so it needs Node 22 and pnpm on the host.

## The upload address rule

The browser uploads straight to S3 with a presigned POST. The signature covers the host, so the API signs for `S3_ENDPOINT_PUBLIC` (http://localhost:3900, what your browser can reach) while its own storage calls use `S3_ENDPOINT_INTERNAL` (http://garage:3900, inside Docker). Do not use one address for both.

## Lambda packaging check (optional)

```
make lambda
curl -s "http://localhost:9000/2015-03-31/functions/function/invocations" \
  -d '{"version":"2.0","rawPath":"/api/healthz","requestContext":{"http":{"method":"GET","path":"/api/healthz"}},"headers":{},"isBase64Encoded":false}'
```

The image is linux/arm64, as in production. On an Intel machine Docker runs it under emulation, which is slower but works.

## Troubleshooting

- **A port is already in use:** change the left side of the port mapping in `docker-compose.yml` (for example `"3901:3900"`). If you change the S3 port, also change `S3_ENDPOINT_PUBLIC` and the origins in `infra/local/cors.json`.
- **api keeps restarting:** run `docker compose logs api`. The most common cause is s3-init failing; run `docker compose logs s3-init`.
- **Uploads fail in the browser with a CORS error:** the page origin must be listed in `infra/local/cors.json`; re-run `docker compose up s3-init`.
- **pnpm install fails or is stale:** `docker compose down -v` removes the cached modules, then start again.
- **Every guest shares one IP (PIN lockouts hit everyone):** `TRUST_PROXY` must be `true` when the API runs behind CloudFront or another proxy, otherwise all guests share the proxy's IP.

## Sending real email

By default the API sends mail to Mailpit (inbox at http://localhost:8025), and nothing leaves your machine. For example, "Your ZIP is ready" goes to the event owner (`client@eventsnap.local` for the `dev-client` token) and links to the event page at `CLIENT_URL`. To send through Gmail instead:

1. Turn on 2-step verification for the Google account, then create an app password at https://myaccount.google.com/apppasswords.
2. In `.env`, uncomment and fill `SMTP_HOST=smtp.gmail.com`, `SMTP_PORT=587`, `SMTP_USER`, `SMTP_PASSWORD` (the app password) and `SMTP_FROM`.
3. Restart the API: `docker compose up -d api`.

The API uses STARTTLS when the server offers it and logs in only when `SMTP_USER` is set. To go back to Mailpit, comment the lines out again.
