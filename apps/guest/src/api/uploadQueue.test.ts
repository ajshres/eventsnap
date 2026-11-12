import { describe, expect, it } from "vitest";
import { createUploadQueue, isLimitFailure } from "./uploadQueue";
import type { QueueItem } from "./uploadQueue";

type ApiErr = { status: number; code: string; message: string };
type Ticket = { url: string; fields: Record<string, string> };

function file(name: string, type = "image/jpeg") {
  return new File([name], name, { type });
}

type RetryableErr = ApiErr & { retryable: boolean };

function fakeApi(opts: { beginErrors?: (ApiErr | undefined)[]; completeErrors?: (RetryableErr | undefined)[]; completeAlways?: RetryableErr } = {}) {
  const completeErrors = [...(opts.completeErrors ?? [])];
  const calls: string[] = [];
  const errors = [...(opts.beginErrors ?? [])];
  let n = 0;
  return {
    calls,
    async begin() {
      n += 1;
      const id = `up-${n}`;
      calls.push(`begin:${n}`);
      const err = errors.shift();
      if (err) throw err;
      return { uploadId: id, url: `https://s3.test/${id}`, fields: { key: id }, maxBytes: 10_000_000 };
    },
    async complete(uploadId: string) {
      calls.push(`complete:${uploadId}`);
      const cerr = opts.completeAlways ?? completeErrors.shift();
      if (cerr) throw cerr;
      return { allowance: { photosLeft: 1, videosLeft: 1 } };
    },
  };
}

function fakeStorage(
  behaviour: { retryableFailures?: number; hangFirst?: boolean; alwaysFail?: boolean } = {},
  log: string[] = [],
) {
  let failures = behaviour.retryableFailures ?? 0;
  let hang = behaviour.hangFirst ?? false;
  const state = { alwaysFail: behaviour.alwaysFail ?? false, posts: 0, blobs: [] as Blob[] };
  return {
    state,
    async post(ticket: Ticket, blob: Blob, onProgress: (f: number) => void) {
      state.posts += 1;
      state.blobs.push(blob);
      log.push(`post:${ticket.fields.key}`);
      if (hang) {
        hang = false;
        return new Promise<void>(() => {});
      }
      if (state.alwaysFail) throw { retryable: true };
      if (failures > 0) {
        failures -= 1;
        throw { retryable: true };
      }
      onProgress(0.5);
      onProgress(1);
    },
  };
}

type Persisted = { id: string } & Record<string, unknown>;
function fakePersistence(
  opts: { seed?: Persisted[]; seedFiles?: string[]; failSave?: boolean; failPutFile?: boolean } = {},
) {
  let items: Persisted[] = opts.seed ?? [];
  const files = new Map<string, Blob>((opts.seedFiles ?? []).map((id) => [id, new Blob([id])]));
  const deleted: string[] = [];
  const fetched: string[] = [];
  return {
    deleted,
    fetched,
    async load() {
      return structuredClone(items) as never;
    },
    async save(next: Persisted[]) {
      if (opts.failSave) throw new Error("save failed");
      items = structuredClone(next);
    },
    async getFile(id: string) {
      fetched.push(id);
      return files.get(id);
    },
    async putFile(id: string, blob: Blob) {
      if (opts.failPutFile) throw new Error("putFile failed");
      files.set(id, blob);
    },
    async deleteFile(id: string) {
      deleted.push(id);
      files.delete(id);
    },
  };
}

function fakeSleep() {
  const delays: number[] = [];
  return { delays, sleep: async (ms: number) => void delays.push(ms) };
}

type Queue = ReturnType<typeof createUploadQueue>;

function untilIdle(queue: Queue): Promise<QueueItem[]> {
  return new Promise((resolve) => {
    const check = (items: QueueItem[]) => {
      if (items.length > 0 && items.every((i) => i.status === "done" || i.status === "failed")) {
        unsubscribe();
        resolve(items);
        return true;
      }
      return false;
    };
    const unsubscribe = queue.subscribe((items) => void check(items));
    check(queue.items());
  });
}

function untilStatus(queue: Queue, status: string): Promise<void> {
  return new Promise((resolve) => {
    const check = (items: QueueItem[]) => {
      if (items.some((i) => i.status === status)) {
        unsubscribe();
        resolve();
      }
    };
    const unsubscribe = queue.subscribe(check);
    check(queue.items());
  });
}

function build(parts: {
  api?: ReturnType<typeof fakeApi>;
  storage?: ReturnType<typeof fakeStorage>;
  persistence?: ReturnType<typeof fakePersistence>;
  sleep?: ReturnType<typeof fakeSleep>;
}) {
  const api = parts.api ?? fakeApi();
  const storage = parts.storage ?? fakeStorage();
  const persistence = parts.persistence ?? fakePersistence();
  const sleeper = parts.sleep ?? fakeSleep();
  const queue = createUploadQueue({ api, storage, persistence, sleep: sleeper.sleep } as never);
  return { queue, api, storage, persistence, sleeper };
}

describe("uploadQueue", () => {
  it("processes files one at a time in the order added", async () => {
    const log: string[] = [];
    const api = fakeApi();
    const origBegin = api.begin.bind(api);
    const origComplete = api.complete.bind(api);
    api.begin = async () => {
      const r = await origBegin();
      log.push(`begin:${r.uploadId}`);
      return r;
    };
    api.complete = async (id) => {
      log.push(`complete:${id}`);
      return origComplete(id);
    };
    const { queue } = build({ api, storage: fakeStorage({}, log) });

    const idle = untilIdle(queue);
    await queue.add([file("a.jpg"), file("b.jpg")]);
    const items = await idle;

    expect(log).toEqual([
      "begin:up-1", "post:up-1", "complete:up-1",
      "begin:up-2", "post:up-2", "complete:up-2",
    ]);
    expect(items.map((i) => i.status)).toEqual(["done", "done"]);
    expect(items.map((i) => i.progress)).toEqual([1, 1]);
  });

  it("reports progress 0.5 then 1 while the file is posted", async () => {
    const { queue } = build({});
    const seen: number[] = [];
    queue.subscribe((items) => {
      const p = items[0]?.progress;
      if (p !== undefined && seen[seen.length - 1] !== p) seen.push(p);
    });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    await idle;

    const i05 = seen.indexOf(0.5);
    expect(i05).toBeGreaterThanOrEqual(0);
    expect(seen.indexOf(1)).toBeGreaterThan(i05);
  });

  it("retries a retryable storage failure with doubling backoff", async () => {
    const sleeper = fakeSleep();
    const { queue } = build({ storage: fakeStorage({ retryableFailures: 2 }), sleep: sleeper });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    const [item] = await idle;

    expect(item.status).toBe("done");
    expect(item.attempts).toBe(3);
    expect(sleeper.delays).toEqual([1000, 2000]);
  });

  it("gives up after 3 attempts and lets the guest retry", async () => {
    const storage = fakeStorage({ alwaysFail: true });
    const { queue } = build({ storage });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    const [failed] = await idle;

    expect(failed.status).toBe("failed");
    expect(failed.attempts).toBe(3);

    storage.state.alwaysFail = false;
    queue.retry(failed.id);
    const idleAgain = untilIdle(queue);
    const [item] = await idleAgain;
    expect(item.status).toBe("done");
  });

  it("fails immediately on a limit error, keeps its code, and runs the next file", async () => {
    const sleeper = fakeSleep();
    const api = fakeApi({
      beginErrors: [{ status: 422, code: "guest_photo_limit", message: "Photo limit reached" }],
    });
    const { queue } = build({ api, sleep: sleeper });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg"), file("b.jpg")]);
    const [first, second] = await idle;

    expect(first.status).toBe("failed");
    expect(first.attempts).toBe(1);
    expect(first.error?.code).toBe("guest_photo_limit");
    expect(sleeper.delays).toEqual([]);
    expect(second.status).toBe("done");
  });

  it("resumes an interrupted upload after a refresh using the stored file", async () => {
    const persistence = fakePersistence();
    const first = build({ persistence, storage: fakeStorage({ hangFirst: true }) });
    await first.queue.add([file("a.jpg")]);
    await untilStatus(first.queue, "uploading");
    const id = first.queue.items()[0].id;

    const storage2 = fakeStorage();
    const second = build({ persistence, storage: storage2 });
    const idle = untilIdle(second.queue);
    await second.queue.restore();
    const [item] = await idle;

    expect(item.id).toBe(id);
    expect(item.status).toBe("done");
    expect(persistence.fetched).toContain(id);
    expect(storage2.state.blobs).toHaveLength(1);
    expect(storage2.state.blobs[0]).toBeInstanceOf(Blob);
  });

  it("deletes the stored file once an item is done", async () => {
    const persistence = fakePersistence();
    const { queue } = build({ persistence });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    const [item] = await idle;

    expect(persistence.deleted).toContain(item.id);
  });

  it("keeps strictly one upload in flight when files are added during an upload", async () => {
    let inFlight = 0;
    let maxInFlight = 0;
    const storage = {
      async post(_t: Ticket, _b: Blob, onProgress: (f: number) => void) {
        inFlight += 1;
        maxInFlight = Math.max(maxInFlight, inFlight);
        await new Promise((r) => setTimeout(r, 5));
        onProgress(1);
        inFlight -= 1;
      },
    };
    const { queue } = build({ storage: storage as never });
    await queue.add([file("a.jpg")]);
    await untilStatus(queue, "uploading");
    await queue.add([file("b.jpg")]);
    const items = await untilIdle(queue);

    expect(maxInFlight).toBe(1);
    expect(items.map((i) => i.status)).toEqual(["done", "done"]);
  });

  it("retries a non-limit API error with backoff and ends done", async () => {
    const sleeper = fakeSleep();
    const err = { status: 503, code: "unknown_error", message: "x" };
    const api = fakeApi({ beginErrors: [err, err] });
    const { queue } = build({ api, sleep: sleeper });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    const [item] = await idle;

    expect(item.status).toBe("done");
    expect(sleeper.delays).toEqual([1000, 2000]);
  });

  it.each([
    ["save", { failSave: true }],
    ["putFile", { failPutFile: true }],
  ])("still processes the item when persistence.%s rejects during add", async (_n, opts) => {
    const { queue } = build({ persistence: fakePersistence(opts) });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]).catch(() => {});
    const [item] = await idle;

    expect(item.status).toBe("done");
  });

  it("keeps processing when a subscriber throws", async () => {
    const { queue } = build({});
    queue.subscribe(() => {
      throw new Error("listener broke");
    });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg"), file("b.jpg")]).catch(() => {});
    const items = await idle;

    expect(items.map((i) => i.status)).toEqual(["done", "done"]);
  });

  it("restores an interrupted item as queued with attempts reset, then gives it the full 3 attempts", async () => {
    const persistence = fakePersistence({
      seed: [
        {
          id: "x1", name: "a.jpg", kind: "photo", size: 1, contentType: "image/jpeg",
          status: "uploading", progress: 0.3, attempts: 2,
        },
      ],
      seedFiles: ["x1"],
    });
    const { queue } = build({ persistence, storage: fakeStorage({ retryableFailures: 2 }) });
    const idle = untilIdle(queue);
    await queue.restore();
    const [item] = await idle;

    expect(item.status).toBe("done");
    expect(item.attempts).toBe(3);
  });

  it("remove drops a failed item and deletes its stored file, but ignores an uploading item", async () => {
    const persistence = fakePersistence();
    const api = fakeApi({ beginErrors: [{ status: 422, code: "guest_photo_limit", message: "limit" }] });
    const { queue } = build({ api, persistence, storage: fakeStorage({ hangFirst: true }) });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    const [failed] = await idle;
    expect(failed.status).toBe("failed");

    queue.remove(failed.id);
    expect(queue.items()).toEqual([]);
    expect(persistence.deleted).toContain(failed.id);

    // second queue: the item hangs while uploading, remove must do nothing
    const p2 = fakePersistence();
    const second = build({ persistence: p2, storage: fakeStorage({ hangFirst: true }) });
    await second.queue.add([file("b.jpg")]);
    await untilStatus(second.queue, "uploading");
    const id = second.queue.items()[0].id;
    second.queue.remove(id);
    expect(second.queue.items().map((i) => i.id)).toEqual([id]);
    expect(p2.deleted).not.toContain(id);
  });

  it("exposes allowance via a getter: null at first, then the last complete response, also when subscribers run", async () => {
    let n = 0;
    const api = fakeApi();
    api.complete = async () => {
      n += 1;
      return { allowance: { photosLeft: 10 - n, videosLeft: 3 } };
    };
    const { queue } = build({ api });
    expect(queue.allowance).toBeNull();

    const seen: unknown[] = [];
    queue.subscribe((items) => {
      if (items.every((i) => i.status === "done")) seen.push(queue.allowance);
    });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    await idle;
    expect(queue.allowance).toEqual({ photosLeft: 9, videosLeft: 3 });
    expect(seen).toContainEqual({ photosLeft: 9, videosLeft: 3 });

    const idle2 = new Promise<void>((resolve) => {
      const un = queue.subscribe((items) => {
        if (items.length === 2 && items.every((i) => i.status === "done")) {
          un();
          resolve();
        }
      });
    });
    await queue.add([file("b.jpg")]);
    await idle2;
    expect(queue.allowance).toEqual({ photosLeft: 8, videosLeft: 3 });
  });

  it("never posts a restored queued item that is removed while its stored file is still loading", async () => {
    const base = fakePersistence({
      seed: [
        { id: "x1", name: "a.jpg", kind: "photo", size: 1, contentType: "image/jpeg", status: "queued", progress: 0, attempts: 0 },
      ],
      seedFiles: ["x1"],
    });
    let release!: (b: Blob | undefined) => void;
    const gate = new Promise<Blob | undefined>((r) => (release = r));
    const persistence = { ...base, getFile: async () => gate } as unknown as ReturnType<typeof fakePersistence>;
    const storage = fakeStorage();
    const { queue } = build({ persistence, storage });
    await queue.restore();
    queue.remove("x1");
    release(new Blob(["x"]));
    await new Promise((r) => setTimeout(r, 20));

    expect(storage.state.posts).toBe(0);
    expect(queue.items()).toEqual([]);
  });

  describe("upload_in_progress on complete", () => {
    const inProgress: RetryableErr = {
      status: 409, code: "upload_in_progress", message: "Another complete is running", retryable: true,
    };

    it("retries complete with the same uploadId, without begin or a second storage post, and ends done", async () => {
      const api = fakeApi({ completeErrors: [inProgress, inProgress] });
      const storage = fakeStorage();
      const sleeper = fakeSleep();
      const { queue } = build({ api, storage, sleep: sleeper });
      const idle = untilIdle(queue);
      await queue.add([file("a.jpg")]);
      const [item] = await idle;

      expect(api.calls).toEqual(["begin:1", "complete:up-1", "complete:up-1", "complete:up-1"]);
      expect(storage.state.posts).toBe(1);
      expect(item.status).toBe("done");
      expect(sleeper.delays.length).toBe(2);
    });

    it("fails as retryable after 5 complete tries with backoff, calling begin exactly once", async () => {
      const api = fakeApi({ completeAlways: inProgress });
      const storage = fakeStorage();
      const sleeper = fakeSleep();
      const { queue } = build({ api, storage, sleep: sleeper });
      const idle = untilIdle(queue);
      await queue.add([file("a.jpg")]);
      const [item] = await idle;

      expect(api.calls.filter((c) => c.startsWith("begin"))).toHaveLength(1);
      expect(api.calls.filter((c) => c === "complete:up-1")).toHaveLength(5);
      expect(storage.state.posts).toBe(1);
      expect(sleeper.delays).toEqual([1000, 2000, 4000, 8000]);
      expect(item.status).toBe("failed");
      expect(item.error?.code).toBe("upload_in_progress");
      expect(isLimitFailure(item.error!.code)).toBe(false);
    });
  });

  it("still retries a begin failure from begin", async () => {
    const err = { status: 503, code: "unknown_error", message: "x" };
    const api = fakeApi({ beginErrors: [err] });
    const storage = fakeStorage();
    const { queue } = build({ api, storage });
    const idle = untilIdle(queue);
    await queue.add([file("a.jpg")]);
    const [item] = await idle;

    expect(api.calls).toEqual(["begin:1", "begin:2", "complete:up-2"]);
    expect(storage.state.posts).toBe(1);
    expect(item.status).toBe("done");
  });

  describe("remembers the posted upload (uploadId, posted)", () => {
    const inProgress: RetryableErr = {
      status: 409, code: "upload_in_progress", message: "Another complete is running", retryable: true,
    };
    const seedItem = (extra: Record<string, unknown>) => ({
      id: "r1", name: "a.jpg", kind: "photo", size: 1, contentType: "image/jpeg",
      status: "queued", progress: 0, attempts: 0, ...extra,
    });

    it("a manual retry after complete gave up goes straight to complete, without begin or a second post", async () => {
      const api = fakeApi({ completeErrors: Array(5).fill(inProgress) });
      const storage = fakeStorage();
      const { queue } = build({ api, storage });
      const first = untilIdle(queue);
      await queue.add([file("a.jpg")]);
      const [failed] = await first;
      expect(failed.status).toBe("failed");
      api.calls.length = 0;

      queue.retry(failed.id);
      const [item] = await untilIdle(queue);

      expect(api.calls).toEqual(["complete:up-1"]);
      expect(storage.state.posts).toBe(1);
      expect(item.status).toBe("done");
    });

    it("an item restored with uploadId and posted resumes with complete only", async () => {
      const persistence = fakePersistence({
        seed: [seedItem({ uploadId: "up-9", posted: true })],
        seedFiles: ["r1"],
      });
      const api = fakeApi();
      const storage = fakeStorage();
      const { queue } = build({ api, storage, persistence });
      const idle = untilIdle(queue);
      await queue.restore();
      const [item] = await idle;

      expect(api.calls).toEqual(["complete:up-9"]);
      expect(storage.state.posts).toBe(0);
      expect(item.status).toBe("done");
    });

    it("an item restored without uploadId still starts from begin", async () => {
      const persistence = fakePersistence({ seed: [seedItem({})], seedFiles: ["r1"] });
      const api = fakeApi();
      const storage = fakeStorage();
      const { queue } = build({ api, storage, persistence });
      const idle = untilIdle(queue);
      await queue.restore();
      const [item] = await idle;

      expect(api.calls).toEqual(["begin:1", "complete:up-1"]);
      expect(storage.state.posts).toBe(1);
      expect(item.status).toBe("done");
    });

    it.each([
      { code: "file_missing", status: 409 },
      { code: "not_found", status: 404 },
    ])("a manual retry after complete failed with $code starts fresh from begin", async ({ code, status }) => {
      const api = fakeApi({ completeErrors: [{ status, code, message: "gone", retryable: false }] });
      const storage = fakeStorage();
      const { queue } = build({ api, storage });
      const first = untilIdle(queue);
      await queue.add([file("a.jpg")]);
      const [failed] = await first;
      expect(failed.status).toBe("failed");
      expect(failed.error?.code).toBe(code);
      api.calls.length = 0;

      queue.retry(failed.id);
      const [item] = await untilIdle(queue);

      expect(api.calls).toEqual(["begin:2", "complete:up-2"]);
      expect(storage.state.posts).toBe(2);
      expect(item.status).toBe("done");
    });
  });
});
