# 0015. Download all (ZIP) is a background job the client polls

- Status: Accepted
- Date: 2026-11-11

## Context

FR-C7 asks for a ZIP of everything in an event. An event can hold up to 5 GB of photos and videos. In production the API runs on AWS Lambda, which caps a request at about 15 minutes and a response at 6 MB, so the API cannot build or stream a large ZIP inside one request. Building the ZIP in the browser is too slow and memory-heavy on phones.

## Decision

- `POST /api/events/{eventId}/zip` starts a ZIP job for the event and returns it at once (202). An event has at most one job in progress; a second start returns that job.
- A worker streams every ready and hidden upload from storage into one ZIP object under `tenants/{tenantId}/events/{eventId}/zips/{jobId}.zip`. ZIP objects do not count toward the event storage cap.
- `GET /api/events/{eventId}/zip/{jobId}` returns the job: status (pending, running, ready, failed), file count, total bytes, and when ready a signed GET link valid for 15 minutes, made fresh on each read.
- The client polls that endpoint until the job is ready or failed, then downloads the link. The server tells the client how long to wait (`pollAfterMs`): a heavy job (over 500 MB, counted as 500,000,000 bytes, or over 500 files) polls every 5 seconds for its first minute and every 15 seconds after; a light job polls every 1 second for its first 10 seconds and every 3 seconds after. The rule lives in the API, so the client only follows it.
- Locally the worker runs in the API process. In production it runs as an asynchronous Lambda invocation behind the same port.
- Every job and link is scoped to the event's tenant; another tenant gets 404.
- A job unfinished 15 minutes after it starts counts as failed, so a lost worker never blocks the event.

## Consequences

- Any event size works, and the API request stays short.
- The host waits on the page while the ZIP builds. Email when the ZIP is ready is planned for later, through the `notify` Mailer.
- ZIP objects need cleanup; a later task deletes them after 24 hours.
- The production worker (Lambda async invoke) is wired with the AWS work, not here.
