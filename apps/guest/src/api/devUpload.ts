// Talks to the local-only /api/dev endpoints. Replace with the real guest upload flow (FR-G4, FR-G7).
type Ticket = { uploadId: string; url: string; fields: Record<string, string>; maxBytes: number; expiresAt: string };
export type StoredUpload = { uploadId: string; size: number; contentType: string };

/** Asks for a presigned POST, sends the file straight to storage, then confirms it with the API. */
export async function devUpload(file: File, onStep: (line: string) => void): Promise<StoredUpload> {
  const res = await fetch("/api/dev/presign", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ contentType: file.type || "application/octet-stream" }),
  });
  if (!res.ok) throw new Error(`presign failed: HTTP ${res.status}`);
  const t: Ticket = await res.json();
  onStep(`Got upload permission ${t.uploadId} (limit ${t.maxBytes} bytes)`);

  const form = new FormData();
  for (const [k, v] of Object.entries(t.fields)) form.append(k, v);
  form.append("file", file); // the file field must come last
  const up = await fetch(t.url, { method: "POST", body: form });
  onStep(`Upload to storage: HTTP ${up.status}`);
  if (!up.ok) throw new Error(await up.text());

  const c = await fetch(`/api/dev/confirm?uploadId=${encodeURIComponent(t.uploadId)}`);
  const body = await c.json();
  if (!c.ok) throw new Error(body.error ?? `confirm failed: HTTP ${c.status}`);
  return body;
}
