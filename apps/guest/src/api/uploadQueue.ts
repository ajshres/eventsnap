// Sequential guest upload queue (FR-G7, NFR-2, BR-12, SEC-5). Framework-free.
// Never log ticket URLs or fields (SEC-5).

export type Kind = "photo" | "video";
export type ItemStatus = "queued" | "uploading" | "done" | "failed";

export interface QueueItem {
  id: string;
  name: string;
  kind: Kind;
  size: number;
  contentType: string;
  status: ItemStatus;
  progress: number; // 0..1
  attempts: number;
  /** Set once begin succeeds; with `posted`, a retry or restore goes straight to complete. */
  uploadId?: string;
  posted?: boolean;
  error?: { code: string; message: string };
}

/** What is stored between page loads; blobs are kept separately via putFile. */
export type PersistedItem = QueueItem;

export interface QueueApi {
  begin(input: { kind: Kind; contentType: string; sizeBytes: number }): Promise<{
    uploadId: string;
    url: string;
    fields: Record<string, string>;
    maxBytes: number;
    thumb?: { url: string; fields: Record<string, string>; maxBytes: number };
  }>;
  complete(uploadId: string): Promise<{ allowance: { photosLeft: number; videosLeft: number } }>;
}

/** Rejects with `{ retryable: boolean }`. */
export interface QueueStorage {
  post(
    ticket: { url: string; fields: Record<string, string> },
    file: Blob,
    onProgress: (fraction: number) => void,
  ): Promise<void>;
}

export interface QueuePersistence {
  load(): Promise<PersistedItem[]>;
  save(items: PersistedItem[]): Promise<void>;
  getFile(id: string): Promise<Blob | undefined>;
  putFile(id: string, blob: Blob): Promise<void>;
  deleteFile(id: string): Promise<void>;
}

export interface UploadQueueOptions {
  api: QueueApi;
  storage: QueueStorage;
  persistence: QueuePersistence;
  sleep?: (ms: number) => Promise<void>;
  maxAttempts?: number;
  /** Tries of `complete` alone when the server answers upload_in_progress. */
  maxCompleteAttempts?: number;
  backoffMs?: (attempt: number) => number;
  /** Best-effort thumbnail for photos; null when none can be made. */
  makeThumbnail?: (file: Blob) => Promise<Blob | null>;
  /** Longest the whole thumbnail step may take before the upload moves on (default 10000). */
  thumbnailTimeoutMs?: number;
}

const LIMIT_CODES = new Set([
  "guest_photo_limit",
  "guest_video_limit",
  "file_too_large",
  "event_full",
  "window_closed",
  "event_expired",
  "file_type_not_allowed",
]);

/** Failures that retrying cannot fix: the guest can only remove the file. */
export function isLimitFailure(code: string): boolean {
  return LIMIT_CODES.has(code) || code === "file_missing";
}

type Failure = { retryable: boolean; error: { code: string; message: string } };

function classify(err: unknown): Failure {
  const e = (err ?? {}) as { retryable?: unknown; code?: unknown; message?: unknown };
  const code = typeof e.code === "string" ? e.code : "upload_failed";
  const message = typeof e.message === "string" ? e.message : "Upload failed";
  if (typeof e.retryable === "boolean") return { retryable: e.retryable, error: { code, message } };
  return { retryable: !LIMIT_CODES.has(code), error: { code, message } };
}

function newId(): string {
  const c = (globalThis as { crypto?: Crypto }).crypto;
  if (c && typeof c.randomUUID === "function") return c.randomUUID();
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
}

export function createUploadQueue(opts: UploadQueueOptions) {
  const { api, storage, persistence } = opts;
  const sleep = opts.sleep ?? ((ms: number) => new Promise<void>((r) => setTimeout(r, ms)));
  const thumbnailTimeoutMs = opts.thumbnailTimeoutMs ?? 10000;
  const maxAttempts = opts.maxAttempts ?? 3;
  const maxCompleteAttempts = opts.maxCompleteAttempts ?? 5;
  const backoffMs = opts.backoffMs ?? ((attempt: number) => 1000 * 2 ** (attempt - 1));

  let list: QueueItem[] = [];
  const listeners = new Set<(items: QueueItem[]) => void>();
  let running = false;
  let allowance: { photosLeft: number; videosLeft: number } | null = null;
  // Blobs added this session, so a failed putFile does not lose the file.
  const blobs = new Map<string, Blob>();

  const snapshot = () => list.map((i) => Object.freeze({ ...i, error: i.error && { ...i.error } }));

  // Persistence failures are non-fatal: the queue keeps working in memory.
  async function persist() {
    try {
      await persistence.save(snapshot());
    } catch {
      /* ignore */
    }
  }

  function emit() {
    const items = snapshot();
    listeners.forEach((l) => {
      try {
        l(items);
      } catch {
        /* a broken listener must not stop the queue */
      }
    });
  }

  function update(id: string, patch: Partial<QueueItem>) {
    list = list.map((i) => (i.id === id ? { ...i, ...patch } : i));
    void persist();
    emit();
  }

  async function uploadOnce(item: QueueItem, blob: Blob) {
    const current = list.find((i) => i.id === item.id) ?? item;
    let uploadId = current.uploadId;
    if (!(uploadId && current.posted)) {
      const ticket = await api.begin({ kind: item.kind, contentType: item.contentType, sizeBytes: item.size });
      uploadId = ticket.uploadId;
      update(item.id, { uploadId, posted: false });
      await storage.post({ url: ticket.url, fields: ticket.fields }, blob, (f) => update(item.id, { progress: f }));
      update(item.id, { posted: true });
      if (ticket.thumb && opts.makeThumbnail) {
        const thumb = ticket.thumb;
        const make = opts.makeThumbnail;
        let timer: ReturnType<typeof setTimeout> | undefined;
        try {
          const step = (async () => {
            const t = await make(blob);
            if (t) await storage.post({ url: thumb.url, fields: thumb.fields }, t, () => {});
          })();
          step.catch(() => {});
          const timeout = new Promise<void>((resolve) => {
            timer = setTimeout(resolve, thumbnailTimeoutMs);
          });
          await Promise.race([step, timeout]);
        } catch {
          /* best-effort: a thumbnail never fails the upload */
        } finally {
          clearTimeout(timer);
        }
      }
    }
    for (let tries = 1; ; tries += 1) {
      try {
        const done = await api.complete(uploadId);
        allowance = done.allowance;
        return;
      } catch (err) {
        const f = classify(err);
        if (!f.retryable) update(item.id, { uploadId: undefined, posted: undefined }); // next retry starts from begin
        if (f.error.code !== "upload_in_progress" || !f.retryable) throw err;
        // Only complete is retried: the file is already stored.
        if (tries >= maxCompleteAttempts) throw { ...f.error, retryable: true, exhausted: true };
        await sleep(backoffMs(tries));
      }
    }
  }

  async function processItem(item: QueueItem) {
    const blob = blobs.get(item.id) ?? (await persistence.getFile(item.id));
    const current = list.find((i) => i.id === item.id);
    if (!current || current.status !== "queued") return; // removed or changed while the file loaded
    if (!blob) {
      update(item.id, { status: "failed", error: { code: "file_missing", message: "File is no longer available" } });
      return;
    }
    let attempts = item.attempts;
    for (;;) {
      attempts += 1;
      update(item.id, { status: "uploading", progress: 0, attempts, error: undefined });
      try {
        await uploadOnce(item, blob);
        update(item.id, { status: "done", progress: 1 });
        blobs.delete(item.id);
        await persistence.deleteFile(item.id).catch(() => undefined);
        return;
      } catch (err) {
        const f = classify(err);
        const exhausted = (err as { exhausted?: unknown } | null)?.exhausted === true;
        if (exhausted || !f.retryable || attempts >= maxAttempts) {
          update(item.id, { status: "failed", error: f.error });
          return;
        }
        await sleep(backoffMs(attempts));
      }
    }
  }

  async function run() {
    if (running) return; // single processing loop
    running = true;
    try {
      for (let next = list.find((i) => i.status === "queued"); next; next = list.find((i) => i.status === "queued")) {
        try {
          await processItem(next);
        } catch {
          update(next.id, { status: "failed", error: { code: "upload_failed", message: "Upload failed" } });
        }
      }
    } finally {
      running = false;
    }
  }

  return {
    /** The latest allowance from a complete response; null until one arrives. */
    get allowance() {
      return allowance;
    },
    async add(files: File[]) {
      const added: QueueItem[] = files.map((f) => ({
        id: newId(),
        name: f.name,
        kind: f.type.startsWith("video/") ? "video" : "photo",
        size: f.size,
        contentType: f.type,
        status: "queued",
        progress: 0,
        attempts: 0,
      }));
      added.forEach((item, i) => blobs.set(item.id, files[i]));
      list = [...list, ...added];
      try {
        await Promise.all(added.map((item, i) => persistence.putFile(item.id, files[i])));
      } catch {
        /* kept in memory for this session */
      }
      await persist();
      emit();
      void run();
    },
    remove(id: string) {
      const item = list.find((i) => i.id === id);
      if (!item || item.status === "uploading") return;
      list = list.filter((i) => i.id !== id);
      blobs.delete(id);
      try {
        persistence.deleteFile(id).catch(() => undefined);
      } catch {
        /* the stored blob is cleaned up later */
      }
      void persist();
      emit();
    },
    retry(id: string) {
      const item = list.find((i) => i.id === id);
      if (!item || item.status !== "failed") return;
      update(id, { status: "queued", attempts: 0, progress: 0, error: undefined });
      void run();
    },
    async restore() {
      let loaded: PersistedItem[] = [];
      try {
        loaded = await persistence.load();
      } catch {
        /* nothing to restore */
      }
      const known = new Set(list.map((i) => i.id));
      const restored = loaded
        .filter((i) => !known.has(i.id))
        // An interrupted attempt does not count against maxAttempts.
        .map((i) =>
          i.status === "uploading" ? { ...i, status: "queued" as const, progress: 0, attempts: 0 } : { ...i },
        );
      list = [...list, ...restored];
      await persist();
      emit();
      void run();
    },
    subscribe(listener: (items: QueueItem[]) => void) {
      listeners.add(listener);
      return () => void listeners.delete(listener);
    },
    items: snapshot,
  };
}

export type UploadQueue = ReturnType<typeof createUploadQueue>;
