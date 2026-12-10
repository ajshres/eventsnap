# 0020. Download as ZIP: all files or a selection, a background job the client polls

- Status: Accepted
- Date: 2026-12-09
- Supersedes: 0017 (adds downloading a selection and jobs per selection; everything else is restated here)

## Context

FR-C7 asks for a ZIP of an event's files. Hosts also want only the files they picked in the gallery (C4). An event can hold up to 5 GB of photos and videos. In production the API runs on AWS Lambda, which caps a request at about 15 minutes and a response at 6 MB, so the API cannot build or stream a large ZIP inside one request. Building the ZIP in the browser is too slow and memory-heavy on phones. Browsers block a burst of separate downloads, so several files must arrive as one ZIP. ZIP objects are copies of files already stored, so they should not live long. S3 lifecycle rules (on AWS and on the local Garage) expire objects by key prefix, not by a segment in the middle of a key.

## Decision

- `POST /api/events/{eventId}/zip` starts a ZIP job and returns it at once (202). The body is optional:
  - no body, or no `uploadIds`: every ready and hidden upload of the event;
  - `uploadIds`: a list of 1 to 1,000 upload ids. Duplicates are ignored. Only those uploads that are ready or hidden go into the ZIP. An id that is not an upload of this event in this tenant is refused with 400 `invalid_request`, with one message for unknown and foreign ids so the answer never reveals another tenant's data. An empty list is 400.
  - A request that leaves nothing to download (an empty event, or a selection with no ready or hidden upload) is 400 "nothing to download".
- A job belongs to one event and one selection. The selection is identified by the sorted set of ids; the whole event is its own selection. Starting the same selection again while its job is in progress returns that job. A different selection starts a separate job. An event has at most 3 jobs in progress; a start beyond that is 400 `invalid_request` ("too many downloads in progress").
- A worker streams the chosen uploads from storage into one ZIP object under `zips/{tenantId}/{eventId}/{jobId}.zip`. The `zips/` prefix comes first so one lifecycle rule can expire every ZIP. ZIP objects do not count toward the event storage cap.
- `GET /api/events/{eventId}/zip/{jobId}` returns the job: status (pending, running, ready, failed), file count, total bytes, and when ready a signed GET link valid for 15 minutes, made fresh on each read.
- The client polls that endpoint until the job is ready or failed, then downloads the link. The server tells the client how long to wait (`pollAfterMs`): a heavy job (over 500 MB, counted as 500,000,000 bytes, or over 500 files) polls every 5 seconds for its first minute and every 15 seconds after; a light job polls every 1 second for its first 10 seconds and every 3 seconds after. The rule lives in the API, so the client only follows it.
- Locally the worker runs in the API process. In production it runs as an asynchronous Lambda invocation behind the same port.
- Every job and link is scoped to the event's tenant; another tenant gets 404.
- A job unfinished 15 minutes after it starts counts as failed, so a lost worker never blocks the event.
- Cleanup needs no scheduled job:
  - a storage lifecycle rule expires objects under `zips/` after 1 day (S3 runs it about daily, so a ZIP lives 24 to 48 hours);
  - a MongoDB TTL index removes job records 24 hours after they finish or fail; a job that never finishes is removed 24 hours after it counts as failed (start + 15 minutes + 24 hours).
- When a ZIP is ready the host may get an email through the `notify` module (ADR 0016). The email links to the event page in the host app, which fetches a fresh signed link; no long-lived download link is ever emailed.
- In the host app the gallery selection bar offers "Download selected" for one or more selected files (one file still downloads directly). A "Select all" / "Select none" toggle selects the files shown under the current filter that are loaded; files behind "Load more" stay unselected.

## Consequences

- Any event size works, and the API request stays short.
- The host can wait on the page, or leave and follow the email.
- Two different selections can build at once, bounded by 3 jobs per event, so one host cannot queue unlimited work.
- The job record must store the selection key so a repeat start can find its job.
- Jobs started before this decision have no selection and count as "whole event".
- The production worker (Lambda async invoke) and the production bucket's lifecycle rule are wired with the AWS work.
