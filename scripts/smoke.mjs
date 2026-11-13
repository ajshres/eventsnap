// Smoke test for the local stack. Run with: node scripts/smoke.mjs   (or: make smoke)
// Full flow against the API: health, dev host, create event, guest join, presigned-POST upload to S3, complete,
// host gallery, Download all (ZIP), and an oversized file being refused.
// Needs Node 22 (built-in fetch and FormData). No dependencies.

import { randomUUID } from "node:crypto";

const API = process.env.API_URL ?? "http://localhost:8080";
const HOST = { Authorization: "Bearer dev-client" }; // ADR 0012 dev token
const log = (tag, msg) => console.log(`${tag.padEnd(5)} ${msg}`);
const pass = (msg) => log("PASS", msg);
const warn = (msg) => log("WARN", msg);
class SmokeFailure extends Error {}
function fail(msg) {
  log("FAIL", msg);
  throw new SmokeFailure(msg);
}
const PREFIX = "Smoke ";
let createdEventId;

async function deleteEvent(id) {
  const r = await call("DELETE", `/api/events/${id}`, { headers: HOST });
  return r.status === 204 || r.status === 200;
}

async function waitForApi() {
  const deadline = Date.now() + 60_000;
  for (;;) {
    try {
      const r = await fetch(`${API}/api/healthz`);
      if (r.status === 200) return;
    } catch {}
    if (Date.now() > deadline) fail("API did not answer /api/healthz with 200 within 60 s");
    await new Promise((r) => setTimeout(r, 1000));
  }
}

// Clears leftovers from a crashed run (the free plan allows one active event).
async function cleanLeftovers() {
  const l = await call("GET", "/api/events", { headers: HOST });
  if (l.status !== 200 || !Array.isArray(l.json)) return;
  for (const e of l.json.filter((e) => e.name?.startsWith(PREFIX))) await deleteEvent(e.id);
}
const check = (cond, msg) => (cond ? pass(msg) : fail(msg));

async function call(method, path, { headers = {}, body } = {}) {
  const r = await fetch(`${API}${path}`, {
    method,
    headers: { ...(body ? { "Content-Type": "application/json" } : {}), ...headers },
    body: body ? JSON.stringify(body) : undefined,
  });
  const text = await r.text();
  let json;
  try {
    json = JSON.parse(text);
  } catch {
    json = undefined;
  }
  return { status: r.status, json, text };
}

// Minimal valid-looking JPEG: SOI + JFIF APP0 header, padding, EOI. Real magic bytes so file-type sniffing passes.
function jpeg(size) {
  const b = new Uint8Array(size);
  b.set([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00]);
  b.set([0xff, 0xd9], size - 2);
  return b;
}

async function postToStorage(ticket, bytes) {
  const form = new FormData();
  for (const [k, v] of Object.entries(ticket.fields)) form.append(k, v);
  form.append("file", new Blob([bytes], { type: "image/jpeg" }), "smoke.jpg"); // file field last
  return fetch(ticket.url, { method: "POST", body: form });
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function main() {
  await waitForApi();
  await cleanLeftovers();
  // 1. Health
  const h = await call("GET", "/api/healthz");
  // "memory" is a pass for mongo only: the API runs on memory repos when MONGO_URI is empty.
  const healthy = Object.entries(h.json?.checks ?? {}).every(([k, v]) => v === "ok" || (k === "mongo" && v === "memory"));
  check(h.status === 200 && healthy, `health: ${h.text}`);

  // 2. Dev host and a new event
  const me = await call("GET", "/api/me", { headers: HOST });
  check(me.status === 200 && me.json?.user?.id, `host /api/me (${me.json?.user?.email}, plan ${me.json?.tenant?.plan})`);
  const name = `${PREFIX}${new Date().toISOString()} ${randomUUID().slice(0, 8)}`;
  const today = new Date().toISOString().slice(0, 10);
  const ev = await call("POST", "/api/events", { headers: HOST, body: { name, type: "other", eventDate: today } });
  check(ev.status === 201 || ev.status === 200, `create event "${name}" (HTTP ${ev.status}) ${ev.status < 300 ? "" : ev.text}`);
  const event = ev.json;
  createdEventId = event?.id;
  check(event?.id && event?.slug, `event id ${event?.id}, slug ${event?.slug}`);

  // 3. Guest joins through public routes
  const slug = event.slug;
  const guest = { "X-Device-Token": randomUUID() };
  const pub = await call("GET", `/api/public/events/${slug}`);
  check(pub.status === 200 && pub.json?.status === "open", `public event status: ${pub.json?.status}`);
  if (pub.json?.pinRequired) fail("event was created without a PIN but the public view says pinRequired");
  const sess = await call("POST", `/api/public/events/${slug}/session`, { headers: guest, body: { displayName: "Smoke Guest" } });
  check(sess.status === 200 && sess.json?.allowance, `guest session (allowance ${JSON.stringify(sess.json?.allowance)})`);

  // 4. Presign, POST to storage, complete
  const file = jpeg(2048);
  const begin = await call("POST", `/api/public/events/${slug}/uploads`, {
    headers: guest,
    body: { kind: "photo", contentType: "image/jpeg", sizeBytes: file.length },
  });
  check(begin.status === 200 && begin.json?.url, `presign (HTTP ${begin.status}) ${begin.status === 200 ? "" : begin.text}`);
  const ticket = begin.json;
  const up = await postToStorage(ticket, file);
  check(up.status >= 200 && up.status < 300, `storage accepted the file (HTTP ${up.status}) ${up.ok ? "" : await up.text()}`);
  const done = await call("POST", `/api/public/events/${slug}/uploads/${ticket.uploadId}/complete`, { headers: guest });
  check(done.status === 200 && done.json?.uploadId === ticket.uploadId, `complete upload (HTTP ${done.status}) ${done.status === 200 ? "" : done.text}`);

  // 5. Host gallery
  const gal = await call("GET", `/api/events/${event.id}/uploads`, { headers: HOST });
  const item = gal.json?.items?.find((i) => i.id === ticket.uploadId);
  check(gal.status === 200 && item, `host gallery lists the upload (${gal.json?.items?.length ?? 0} item(s))`);
  check(item.sizeBytes === file.length, `gallery size matches (${item.sizeBytes} bytes)`);

  // 6. Download all
  let job = await call("POST", `/api/events/${event.id}/zip`, { headers: HOST });
  check(job.status === 202 && job.json?.id, `start ZIP (HTTP ${job.status}) ${job.status === 202 ? "" : job.text}`);
  const jobId = job.json.id;
  const deadline = Date.now() + 60_000;
  while (job.json?.status !== "ready") {
    if (job.json?.status === "failed") fail(`ZIP job failed: ${job.text}`);
    if (Date.now() > deadline) fail(`ZIP not ready after 60 s (last status ${job.json?.status})`);
    await sleep(job.json?.pollAfterMs ?? 1000);
    job = await call("GET", `/api/events/${event.id}/zip/${jobId}`, { headers: HOST });
    if (job.status !== 200) fail(`poll ZIP (HTTP ${job.status}) ${job.text}`);
  }
  pass(`ZIP ready (${job.json.fileCount} file(s), ${job.json.totalBytes} bytes)`);
  const z = await fetch(job.json.url);
  const zb = new Uint8Array(await z.arrayBuffer());
  check(z.ok && zb[0] === 0x50 && zb[1] === 0x4b, `ZIP link downloads a ZIP (HTTP ${z.status}, ${zb.length} bytes, PK magic)`);
  // End-of-central-directory record: signature 50 4B 05 06, total entries at offset +10.
  let entries = -1;
  const dv = new DataView(zb.buffer);
  for (let i = zb.length - 22; i >= 0; i--) {
    if (dv.getUint32(i, true) === 0x06054b50) {
      entries = dv.getUint16(i + 10, true);
      break;
    }
  }
  check(entries === 1, `ZIP holds ${entries} entry (expected 1)`);

  // 7. An oversized file must be refused (SEC-2: content-length-range), by storage or by the server on complete
  const begin2 = await call("POST", `/api/public/events/${slug}/uploads`, {
    headers: guest,
    body: { kind: "photo", contentType: "image/jpeg", sizeBytes: 2048 },
  });
  check(begin2.status === 200, `presign for oversize test (HTTP ${begin2.status}) ${begin2.status === 200 ? "" : begin2.text}`);
  const t2 = begin2.json;
  const upBig = await postToStorage(t2, jpeg(t2.maxBytes + 1024));
  if (upBig.status >= 400) pass(`oversized file refused by storage (HTTP ${upBig.status})`);
  else {
    // Garage ignores content-length-range, so the server check on complete must catch it (BR-11).
    const c = await call("POST", `/api/public/events/${slug}/uploads/${t2.uploadId}/complete`, { headers: guest });
    if (c.status >= 400) {
      warn("storage accepted the oversized file (no content-length-range enforcement)");
      pass(`oversized file rejected on complete (HTTP ${c.status} ${c.json?.code ?? ""})`);
    } else fail(`oversized file was not rejected on complete (HTTP ${c.status}): ${c.text}`);
  }

  console.log("\nAll checks passed.");
}

let code = 0;
try {
  await main();
} catch (e) {
  code = 1;
  if (!(e instanceof SmokeFailure)) log("FAIL", e.stack ?? e.message);
} finally {
  if (createdEventId) {
    const cleaned = await deleteEvent(createdEventId).catch(() => false);
    if (cleaned) pass("cleanup: smoke event deleted");
    else {
      log("FAIL", "cleanup: could not delete the smoke event");
      code = 1;
    }
  }
}
process.exit(code);
