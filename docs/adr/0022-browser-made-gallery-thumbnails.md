# 0022. Gallery thumbnails made in the guest's browser, stored as a second object of the same upload

- Status: Accepted
- Date: 2026-12-10

## Context

The host gallery (C4) shows tiles about 200 to 330 CSS px wide (ADR 0021). The API's `thumbUrl` is the original photo, so a tile downloads the full file, several MB for a phone photo. Videos have no picture at all: their `thumbUrl` is the video file, which an `<img>` cannot show.

The owner asked for thumbnails made in the browser at upload time, stored in a separate folder, counted as one upload. Research (`docs/research/browser-thumbnails.md`) found that wasm-vips needs cross-origin isolation (COOP/COEP), which would break the guest app's cross-origin storage images unless the bucket sends extra headers. It also weighs about 12 MB and cannot decode HEIC, the one thing it would add over the browser. The owner chose the browser's own decoder and canvas.

## Decision

- **Where:** the guest app makes the thumbnail from the chosen photo before upload, with `createImageBitmap` (resizing while decoding, so a 48 MP photo is never drawn full size) and a canvas, falling back to an `<img>` element when `createImageBitmap` fails. It does not use wasm-vips.
- **Size and format:** one thumbnail, 512 x 512 px, a square cut from the centre of the picture (the tiles are square and use cover, so nothing visible is lost), JPEG at quality about 0.8. JPEG because Safari cannot encode WebP on a canvas. A picture smaller than 512 px on its short side is not enlarged: the square is cut and kept at its size.
- **Orientation:** the thumbnail is drawn upright (EXIF orientation applied) and carries no EXIF.
- **Storage:** the thumbnail is a second object at `thumbs/tenants/{tenantId}/events/{eventId}/{uploadId}.jpg`, a top-level prefix like `zips/`, so a lifecycle rule can match it alone. The existing 90-day expiry rule for all objects already covers it. The original keeps its key.
- **One upload:** `begin` returns the ticket for the original and, for photos only, an optional second ticket `thumb` (presigned POST pinned to the thumbnail key, content type `image/jpeg`, at most 200 KB). The client posts the original and the thumbnail; the upload record stays one record, with one id, one progress value in the guest UI and one count in "N of M".
- **Complete:** the original is verified exactly as today and decides whether the upload is ready. The thumbnail is checked afterwards: it must exist, be at most 200 KB and start with JPEG magic bytes. A missing or invalid thumbnail never fails the upload: the invalid object is deleted and the upload is marked as having no thumbnail.
- **Reading:** `thumbUrl` is a signed link to the thumbnail when the upload has one, else to the original (today's behaviour), so the contract does not change. Videos have no thumbnail object.
- **Videos:** no poster frame. The design-system `Thumbnail` shows a static placeholder with a play mark for `kind: "video"` and does not load `src` for it. A poster frame can come later as its own decision.
- **Counting:** thumbnails do not count toward event storage or the photo and video counts. Deleting an upload deletes both objects; the event's storage is given back for the original only.
- **Trust:** a thumbnail made by a guest's device is untrusted. The server fixes the key, content type and size cap, sniffs the bytes, and never trusts dimensions or content. It cannot check that the thumbnail shows the same picture as the original; this is accepted because the same guest uploaded both and the host can hide or delete the upload.
- **Not chosen:** wasm-vips (isolation headers, size, no HEIC); a server worker with libvips (more infrastructure, kept as a later fallback if the share of uploads without a thumbnail proves high, or for HEIC on Chrome); one thumbnail per layout size.

## Consequences

- A tile downloads roughly 30 to 60 KB instead of the full photo, and `loading="lazy"` plus `content-visibility` (T-224) now save much more.
- A photo the browser cannot decode (HEIC on Chrome, huge files on weak phones) uploads without a thumbnail and the gallery shows the original, as it does today. Old uploads are not backfilled.
- The `begin` response and the gallery's `thumbUrl` semantics change in `openapi.yaml`; the generated client is regenerated.
- Uploads cost one extra small request per photo, and a little CPU on the phone.
- Every guest device must be tested for orientation (older Safari) and memory (48 MP photos) before release.
- The guest upload flow, the API and the design system each change; see tasks T-228 to T-235 in `TASKS.md`.
