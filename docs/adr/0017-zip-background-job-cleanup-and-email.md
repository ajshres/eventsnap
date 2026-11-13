# 0017. Download all (ZIP): a background job the client polls, cleaned up after a day

- Status: Accepted
- Date: 2026-11-12
- Supersedes: 0015 (adds the storage path, cleanup and email; everything else is restated here)

## Context

FR-C7 asks for a ZIP of everything in an event. An event can hold up to 5 GB of photos and videos. In production the API runs on AWS Lambda, which caps a request at about 15 minutes and a response at 6 MB, so the API cannot build or stream a large ZIP inside one request. Building the ZIP in the browser is too slow and memory-heavy on phones. ZIP objects are copies of files already stored, so they should not live long. S3 lifecycle rules (on AWS and on the local Garage) expire objects by key prefix, not by a segment in the middle of a key.

## Decision

- `POST /api/events/{eventId}/zip` starts a ZIP job for the event and returns it at once (202). An event has at most one job in progress; a second start returns that job. An event with nothing to download is refused (400).
- A worker streams every ready and hidden upload from storage into one ZIP object under `zips/{tenantId}/{eventId}/{jobId}.zip`. The `zips/` prefix comes first so one lifecycle rule can expire every ZIP. ZIP objects do not count toward the event storage cap.
- `GET /api/events/{eventId}/zip/{jobId}` returns the job: status (pending, running, ready, failed), file count, total bytes, and when ready a signed GET link valid for 15 minutes, made fresh on each read.
- The client polls that endpoint until the job is ready or failed, then downloads the link. The server tells the client how long to wait (`pollAfterMs`): a heavy job (over 500 MB, counted as 500,000,000 bytes, or over 500 files) polls every 5 seconds for its first minute and every 15 seconds after; a light job polls every 1 second for its first 10 seconds and every 3 seconds after. The rule lives in the API, so the client only follows it.
- Locally the worker runs in the API process. In production it runs as an asynchronous Lambda invocation behind the same port.
- Every job and link is scoped to the event's tenant; another tenant gets 404.
- A job unfinished 15 minutes after it starts counts as failed, so a lost worker never blocks the event.
- Cleanup needs no scheduled job:
  - a storage lifecycle rule expires objects under `zips/` after 1 day (S3 runs it about daily, so a ZIP lives 24 to 48 hours);
  - a MongoDB TTL index removes job records 24 hours after they finish or fail; a job that never finishes is removed 24 hours after it counts as failed (start + 15 minutes + 24 hours).
- When a ZIP is ready the host may get an email through the `notify` module (ADR 0016). The email links to the event page in the host app, which fetches a fresh signed link; no long-lived download link is ever emailed.

## Consequences

- Any event size works, and the API request stays short.
- The host can wait on the page, or leave and follow the email.
- ZIPs created before the path change sit under the old path and are not expired by the rule; there are none outside local development.
- The production worker (Lambda async invoke) and the production bucket's lifecycle rule are wired with the AWS work.
