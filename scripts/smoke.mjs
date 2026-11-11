// Smoke test for the local stack. Run with: node scripts/smoke.mjs   (or: make smoke)
// Checks: API health, a real presigned-POST upload to S3, the stored size, and that an oversized file is refused
// (by storage, or by the server-side check on confirm).
// Needs Node 22 (built-in fetch and FormData).

const API = process.env.API_URL ?? "http://localhost:8080";
let failed = 0;
const ok = (msg) => console.log(`PASS  ${msg}`);
const bad = (msg) => {
  failed++;
  console.log(`FAIL  ${msg}`);
};
const warn = (msg) => console.log(`WARN  ${msg}`);

async function presign() {
  const r = await fetch(`${API}/api/dev/presign`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ contentType: "application/octet-stream" }),
  });
  if (!r.ok) throw new Error(`presign HTTP ${r.status}: ${await r.text()}`);
  return r.json();
}

const confirm = (p) => fetch(`${API}/api/dev/confirm?uploadId=${encodeURIComponent(p.uploadId)}`);

async function upload(p, bytes) {
  const form = new FormData();
  for (const [k, v] of Object.entries(p.fields)) form.append(k, v);
  form.append("file", new Blob([bytes], { type: "application/octet-stream" }), "test.bin"); // file field last
  return fetch(p.url, { method: "POST", body: form });
}

const main = async () => {
  // 1. Health
  const h = await fetch(`${API}/api/healthz`);
  const hb = await h.json().catch(() => ({}));
  if (h.ok) ok(`health: ${JSON.stringify(hb.checks)}`);
  else bad(`health: ${JSON.stringify(hb)}`);

  // 2. Upload a small file with a presigned POST
  const p = await presign();
  const small = new Uint8Array(1024).fill(7);
  const up = await upload(p, small);
  if (up.status >= 200 && up.status < 300) ok(`upload accepted (HTTP ${up.status})`);
  else bad(`upload refused (HTTP ${up.status}): ${await up.text()}`);

  // 3. The object exists with the right size
  const head = await confirm(p);
  const hj = await head.json().catch(() => ({}));
  if (head.ok && hj.size === small.length) ok(`stored size matches (${hj.size} bytes)`);
  else bad(`stored object check failed: ${JSON.stringify(hj)}`);

  // 4. An oversized file must be refused (SEC-2: content-length-range)
  const p2 = await presign();
  const big = new Uint8Array(p2.maxBytes + 1024);
  const upBig = await upload(p2, big);
  if (upBig.status >= 400) ok(`oversized file refused by storage (HTTP ${upBig.status})`);
  else {
    // This storage server ignores content-length-range, so the server check on confirm must catch it (BR-11).
    const c = await confirm(p2);
    if (c.status === 422) ok("oversized file accepted by storage but rejected and deleted on confirm (HTTP 422)");
    else bad(`oversized file was not rejected on confirm (HTTP ${c.status}): ${await c.text()}`);
  }

  console.log(failed === 0 ? "\nAll required checks passed." : `\n${failed} check(s) failed.`);
  process.exit(failed === 0 ? 0 : 1);
};

main().catch((e) => {
  console.error(`FAIL  ${e.message}`);
  process.exit(1);
});
