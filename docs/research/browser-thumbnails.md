# Browser-made thumbnails: research

Question (owner): thumbnails exactly the size of the gallery tile, made in the browser (wasm-vips) at upload time, stored under a separate key prefix, tracked as ONE upload with the photo.

Convention note: the repo had no research folder (`docs/` held `adr/`, `archive/`, `runs/`, `design-system-architecture.md`), so this file starts `docs/research/`. Date of research: 2026-12-10. Items marked **[unverified]** had no primary source reachable during this pass.

## Recommendation

1. **Do not use wasm-vips for this.** It needs cross-origin isolation (COOP/COEP) because it requires `SharedArrayBuffer`, documents no single-threaded build, ships about 12 MB in its npm package, and its build disables the HEVC decoder, so it cannot read HEIC (the main thing it would add over the browser). Use the browser's own decoder: `createImageBitmap` (with `resizeWidth`/`resizeHeight`) or an `<img>` decode, then a canvas, then JPEG. Section 1 and 2.
2. **One size is enough: 512 x 512 px, square, cover-cropped from the centre, JPEG quality about 0.8.** Section 3.
3. **Thumbnail is a second object under a separate top-level prefix, e.g. `thumbs/tenants/{t}/events/{e}/{id}`**, presigned in the same `begin` call, verified in `complete`, never counted toward the event byte cap or photo count. The upload becomes ready on the original alone; a missing or bad thumbnail only means `thumbUrl` falls back to the original. Section 4.
4. Client-side is a good fit as a best-effort optimisation; server-side stays the fallback for photos the browser could not shrink (and is the only way to cover HEIC on Chrome). Section 5.
5. Videos: poster frame from `<video>` + canvas is feasible but needs its own task; start with photos only.

## 1. wasm-vips

| Fact | Source |
|---|---|
| Latest 0.0.20 (2026-12-03), libvips 8.19.0; 0.0.19 added growable WebAssembly memory up to 2 GiB; "early development" | https://raw.githubusercontent.com/kleisauke/wasm-vips/master/CHANGELOG.md ; https://registry.npmjs.org/wasm-vips/latest ; README https://github.com/kleisauke/wasm-vips |
| License MIT (wasm-vips itself) | https://registry.npmjs.org/wasm-vips/latest |
| Size: npm unpacked 12,143,443 bytes in 14 files (all variants, not the per-page download). The size of the single `.wasm` a page would fetch was **not verified**. | https://registry.npmjs.org/wasm-vips/latest |
| Browser support: Chrome/Edge 95+, Firefox 100+, Safari 16.4+; needs WebAssembly SIMD and Exception Handling | README https://github.com/kleisauke/wasm-vips |
| "Requires the `SharedArrayBuffer` API": the page must be cross-origin isolated, with `Cross-Origin-Embedder-Policy: require-corp` and `Cross-Origin-Opener-Policy: same-origin` on the document and the `vips*.js` script | README https://raw.githubusercontent.com/kleisauke/wasm-vips/master/README.md |
| No single-threaded fallback is documented. The build compiles everything with `-pthread`. Changelog only says concurrency was reduced to 1 by default on the web (0.0.10). | https://raw.githubusercontent.com/kleisauke/wasm-vips/master/build.sh ; CHANGELOG above |
| Formats built: mozjpeg, libpng, libwebp, libtiff, AVIF (aom + libheif), JXL, UltraHDR, SVG. **libde265 is off** (`-DWITH_LIBDE265=OFF`), so HEIC (HEVC) cannot be decoded. AVIF decode/encode works (HDR AVIF since 0.0.18). | build.sh above ; CHANGELOG above |
| Memory: README says it streams sections and "doesn't need to keep entire images in memory". Emscripten memory flags are not set in the build (defaults), growable to 2 GiB since 0.0.19. The real ceiling on iPhones for 12-48 MP photos is **[unverified]**; test on a device. | README ; build.sh ; CHANGELOG |
| Thumbnail API: libvips `thumbnail_buffer` takes width, optional height, a `crop` mode ("shrink and crop to fill target") and rotates upright from EXIF by default (`no_rotate` turns it off). The page does not describe shrink-on-load; that is in `vips_thumbnail`, whose docs page was unreachable. | https://www.libvips.org/API/current/ctor.Image.thumbnail_buffer.html |

What isolation would break (what MDN states):

- All cross-origin subresources must opt in. With `require-corp`, a `no-cors` load (plain `<img>`, `<script>`) from another origin needs a `Cross-Origin-Resource-Policy` header; `cors`-mode requests (fetch/XHR) are not blocked by COEP but need CORS. https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cross-Origin-Embedder-Policy
- Popups and openers from other origins are severed; iframes must opt in via COEP. https://developer.mozilla.org/en-US/docs/Web/API/Window/crossOriginIsolated
- Repo impact: the guest app shows S3 signed-URL images in `<img>` (G9 venue screen, G8 moderator). Those are cross-origin `no-cors` loads, so they would need `crossorigin="anonymous"` plus bucket CORS, or a CORP header on the objects (whether Garage/S3 can add that header is **[unverified]**). The presigned POST upload itself is an XHR (`apps/guest/src/api/storagePost.ts:3-24`), which COEP does not block as long as CORS allows it. Any third-party script (analytics, maps) must send CORS/CORP. `credentialless` COEP exists as a softer mode; Safari support is **[unverified]**.
- Safari: wasm-vips lists 16.4+, but there are no iOS-specific notes in the README. Test on a real iPhone before committing.

## 2. Alternative: browser-native decode, resize, encode

| Capability | Support | Source |
|---|---|---|
| `createImageBitmap` with `resizeWidth`/`resizeHeight`/`resizeQuality` | Chrome 54, Firefox 98 (`resizeQuality` Firefox 149), Safari/iOS 15 | https://raw.githubusercontent.com/mdn/browser-compat-data/main/api/_globals/createImageBitmap.json |
| `imageOrientation: "from-image"` (applies EXIF; default) | Chrome 112, Firefox 111, Safari/iOS 16 | same ; option semantics https://developer.mozilla.org/en-US/docs/Web/API/Window/createImageBitmap |
| Crop rectangle (`sx, sy, sw, sh`) in the same call, so a centre square can be cut while resizing | all of the above | MDN createImageBitmap page |
| Safari EXIF risks: WebKit had wrong handling of orientations 5-8 before 15.2, and an open bug says bitmaps made from a Blob lose EXIF orientation. Treat orientation as something to test on iOS. Safe fallback: decode with `<img>` and draw it. | | https://bugs.webkit.org/show_bug.cgi?id=182424 area; search summary of WebKit Bugzilla (status per bug **[unverified]**) |
| `OffscreenCanvas.convertToBlob` (works in a worker) | Chrome 69, Firefox 105, Safari/iOS 16.4 | https://raw.githubusercontent.com/mdn/browser-compat-data/main/api/OffscreenCanvas.json |
| JPEG encode via canvas | all browsers (Safari 11+) | https://raw.githubusercontent.com/mdn/browser-compat-data/main/api/HTMLCanvasElement.json |
| WebP encode via canvas | **not supported in Safari or iOS Safari** (Chrome 50, Firefox 96). Unsupported type silently falls back to PNG, so check `blob.type`. | same file ; https://developer.mozilla.org/en-US/docs/Web/API/OffscreenCanvas/convertToBlob |
| Canvas size limits on iOS: historically 16,777,216 px area (4096 x 4096); raised to 8192 x 8192 around iOS 18 per WebKit bug 271002 (resolved). A 48 MP photo (about 8000 x 6000) therefore must not be drawn full-size on a canvas; resize during decode instead. | | https://bugs.webkit.org/show_bug.cgi?id=271002 ; https://pqina.nl/blog/canvas-area-exceeds-the-maximum-limit/ (secondary, tests) |
| HEIC: Safari decodes it natively **[unverified]**; Chrome does not **[unverified]**; wasm-vips cannot (section 1). So for HEIC, wasm-vips adds nothing over the browser. |

When is wasm-vips worth its weight over this? Only if we need: AVIF/WebP thumbnails on Safari (smaller files), smart crop (`attention`), consistent colour-managed output across browsers, or decoding formats the browser lacks (JXL, TIFF). None is a requirement here, and the isolation cost is high. JPEG at 512 px is about 25-60 KB, so WebP would save little.

Whether `createImageBitmap(blob, {resizeWidth})` avoids a full-resolution decode in each browser (memory on a 48 MP phone photo) is **[unverified]**; measure on a mid-range Android and an older iPhone. If it fails, catch and fall back to the original (section 4).

## 3. Exact thumbnail size

Layout inputs: tiles are square (`aspect-ratio: 1 / 1`, `apps/design-system/src/organisms/GalleryGrid/GalleryGrid.module.css:36-38`); `flex-basis: min(200px, (100cqw - gap) / 2)` with grow, so a tile is at least 2 per row on phones (same file, line 36; ADR 0021 `docs/adr/0021-gallery-justified-row-mosaic.md`). Measured in T-224: 217.6 px at a 1100 px container (`TASKS.md` T-224).

Rendered CSS size and the pixels needed (cover crop, device pixel ratio DPR):

| Case | CSS px | DPR 1 | DPR 2 | DPR 3 |
|---|---|---|---|---|
| Phone 360 px wide, 2 per row | about 178 | 178 | 357 | 535 |
| Desktop 1100 px, 5 per row | 217.6 | 218 | 435 | 653 |
| Widest tile (a row that just fits n, stretched; about 300-330) | about 330 | 330 | 660 | 990 |

Recommendation: **one size, 512 x 512 px, centre-cropped square, JPEG about q0.8.** It is at least DPR 2 for tiles up to 256 CSS px (nearly every desktop case) and about DPR 3 on phones, with only the widest-tile/DPR 3 combination slightly soft. 640 px is the alternative if sharpness at DPR 3 on desktop matters (about +50% bytes). Exactly matching the UI size is not possible because tile size varies with the container; one fixed size avoids multiple files.

Crop vs keep aspect: tiles are square and the image uses cover, so a **square crop loses nothing the grid shows** and gives constant size; keep-aspect thumbnails would need CSS crop anyway and have variable byte size. Downside: a later layout that shows aspect ratio (e.g. a masonry) would need regeneration; store the original width/height at upload if that matters (not stored today).

## 4. Storage and API for two objects per upload

Current state (repo):

- Key today: `tenants/{tenantID}/events/{eventID}/{id}/original` (`services/api/internal/uploads/uploads.go:263`). Presign is a presigned **POST** (not PUT) restricted to `[1, maxBytes]` and an exact content type (`services/api/internal/uploads/storage.go:14-15`); the guest posts via XHR (`apps/guest/src/api/storagePost.ts`).
- Complete: HEAD, size check against entitlement cap and declared size, 16-byte magic-byte sniff, then reserves the guest slot and event bytes (`uploads.go:337-367`).
- `thumbUrl` is the original until thumbnails exist (`services/api/openapi.yaml:98`, `:518`; `TASKS.md` T-226 asks for an ADR first).
- Lifecycle today: an empty-filter 90-day expiry for everything, plus `zips/` expiring after 1 day (`infra/local/lifecycle.json`).

Design:

- **Key layout:** top-level prefix, same convention as `zips/`: `thumbs/tenants/{t}/events/{e}/{id}.jpg`. S3 lifecycle filters match key prefixes (one prefix per rule), so a leading `thumbs/` lets us set a rule for thumbnails alone; a `thumbs` folder nested inside the tenant path could not be matched by one rule. https://docs.aws.amazon.com/AmazonS3/latest/userguide/intro-lifecycle-rules.html . Garage supports prefix filters only inside `Filter`, and PostObject/HeadObject/CORS: https://garagehq.deuxfleurs.fr/documentation/reference-manual/s3-compatibility/ . The existing empty-filter 90-day rule already expires thumbnails with their originals; no new rule is required unless thumbnails should expire at a different time.
- **Tenant scoping:** tenant and event IDs stay in the key, so tenant-scoped deletion and event delete can list/delete both prefixes. `Delete` must remove both keys (today it deletes `up.Key` only, `uploads.go:475`).
- **Not counted:** `Complete` reserves event bytes and the guest slot for the original only. The thumbnail is overhead we pay for; cap its size (e.g. 200 KB) and do not add it to event bytes or photo counts. Delete gives back only the original's bytes (no change from today).
- **One presign, two POSTs:** `begin` returns the existing ticket plus an optional `thumb: {url, fields, maxBytes}`; a presigned POST policy pins one key (`eq $key`), exact `Content-Type`, and `content-length-range`, so one policy per object. https://docs.aws.amazon.com/AmazonS3/latest/API/sigv4-HTTPPOSTConstructPolicy.html (fetched page was a stub; conditions confirmed from AWS docs knowledge, re-check before building). Only issue the thumb ticket for `kind=photo`. Fixed content type `image/jpeg` and a small max.
- **Confirm verifies both:** the original exactly as today. For the thumbnail: HEAD it; if present, size <= cap and the 16-byte sniff says JPEG (reuse `matchesType`, `sniff.go`); optionally decode headers to check dimensions are at most 512. If absent or invalid, **do not fail the upload**: mark `thumb: none` and delete the bad object. The upload counts once.
- **Failure and fallback:** client uploads the original first or in parallel; a thumbnail failure never blocks the photo. List returns `thumbUrl` = thumbnail if present, else original (current behaviour), so the contract does not change. A "thumbnail missing" flag lets a later server job backfill.
- **Retry and idempotency:** Complete already claims with a lease (`uploads.go:325-330`). Thumbnail POSTs are idempotent overwrites of a fixed key; the ticket TTL covers both. The client retries the thumbnail up to its ticket expiry, then abandons it.
- **Guest progress UI:** keep one upload item and one progress value. Weight it by bytes (original dominates; the thumbnail is under 1% of it), or show the thumbnail as a hidden phase. Do not add a second queue entry or a second count to the "N of M photos" total.
- **Security (client thumbnail is untrusted):** the host opens it in the gallery, so the server must enforce: exact content type `image/jpeg` in the POST policy; byte cap in the policy and again at HEAD; magic-byte sniff at Complete; the key is server-chosen (client never supplies it); no thumbnail is trusted for dimensions or content (the server cannot check it matches the original, so a guest could upload a different image as the thumbnail; the host would see it in the grid and the original on open; accept the risk or generate server-side). Serve with `Content-Disposition`/type from the stored metadata, never as HTML.
- **Videos:** a poster could be drawn from a `<video>` element to a canvas (needs `muted`, `playsinline`, a seek, then `drawImage`); iOS and codec edge cases are **[unverified]**. Videos keep `thumbUrl` = none/placeholder until a separate task.

## 5. Client-side vs server-side

| | Client-side (browser) | Server-side (Lambda/worker, libvips or sharp) |
|---|---|---|
| Cost | no compute bill; extra S3 storage and requests either way | pay per image plus a queue and worker to run; scales with photo count |
| Reliability | depends on each phone, browser, memory; photo from a 48 MP camera may fail; HEIC works only where the browser decodes it | one environment, one result; can retry; sees every format the library has (libvips with libheif in Docker, not the wasm build) |
| Phone battery and data | extra CPU for each photo and a second upload (about 30-60 KB, negligible data) | none |
| Failure modes | missing, wrong-looking or hostile thumbnail; orientation bugs on Safari; cannot be backfilled for old uploads | worker backlog delays thumbnails; needs a "pending" state; larger blast radius if the worker is compromised by a crafted image |
| Trust | untrusted input | trusted output |

Recommendation: ship the client-side canvas path first (cheap, no new infrastructure) with the server fallback to the original; plan a server worker later if the "thumbnail missing" rate on real devices is high or HEIC on Chrome matters.

## Open decisions for the owner

1. Accept dropping wasm-vips (no COOP/COEP, no 12 MB dependency, no HEIC gain) in favour of canvas/`createImageBitmap`? Or keep wasm-vips for AVIF/WebP and accept isolating the guest app?
2. Thumbnail size: 512 px (recommended) or 640 px? Fixed centre crop acceptable, or keep aspect and crop in CSS?
3. Prefix: top-level `thumbs/` (recommended, matches `zips/`) or inside the tenant path?
4. Missing/invalid thumbnail: silently fall back to the original (recommended) or show a "thumbnail missing" state to the host?
5. Is a mismatched thumbnail (guest uploads a different image than the photo) acceptable, given only a server-made thumbnail removes that risk?
6. Retention: should thumbnails expire with originals (current empty-filter 90 days) or separately?
7. Videos: poster frames in this work or a later task?
8. Do thumbnails count toward event storage (recommended: no)? Needs a line in the ADR and the plan docs.
9. A new ADR is needed first (TASKS.md T-226) covering size, format, prefix, and the begin/complete contract change in `openapi.yaml`.
