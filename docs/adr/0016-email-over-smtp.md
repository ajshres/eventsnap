# 0016. Email goes out over SMTP everywhere

- Status: Accepted
- Date: 2026-11-12

## Context

The API must send email: expiry reminders 14 and 3 days before files are deleted (BR-13), "your ZIP is ready" (FR-C7), and later verification codes. TR-10 names Amazon SES for production. Locally the stack runs Mailpit, which accepts SMTP. Early trials should not wait for a verified SES domain, so the owner wants to send from an existing mailbox. SES also accepts SMTP, and so does Gmail with an app password. Outlook.com and Microsoft 365 are moving SMTP to OAuth only, which needs an Azure app registration.

## Decision

- A `notify` module in `services/api/internal/notify` owns sending. Its port is one call: send a message (to, subject, plain text, HTML) or return an error.
- There is one real adapter, SMTP. Its settings are host, port, user name, password and sender address, read in `internal/config` (`SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`). It uses STARTTLS when the server offers it and logs in only when a user name is set.
- Where it points:
  - local: Mailpit (`mailpit:1025`, no login);
  - early trials: Gmail (`smtp.gmail.com:587`, the account address and a Google app password);
  - production: the SES SMTP endpoint with SES SMTP credentials, sending from the product's own verified domain.
- Moving between these is a settings change, not code. No AWS email SDK.
- Tests use an in-memory fake behind the same port; the SMTP adapter is tested against a local SMTP test server.
- Secrets (app password, SES credentials) live only in `.env` or the deployment's secret store, never in git.
- Outlook and Microsoft 365 are not supported.

## Consequences

- Email works today against Mailpit, and against Gmail as soon as the owner adds an app password.
- Gmail sends from the owner's address and allows about 500 recipients a day; it suits trials, not launch. Production needs a verified domain and SES out of its sandbox.
- Callers (expiry job, ZIP) depend only on the `notify` port.
