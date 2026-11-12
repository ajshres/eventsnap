import { afterEach, describe, expect, it, vi } from "vitest";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { getDeviceToken } from "../device";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";
import { UploadQueueProvider, createQueueApi } from "../api/queueAdapter";
import { createUploadQueue, type QueueItem } from "../api/uploadQueue";

function fakeStorage(): Storage {
  const data = new Map<string, string>();
  return {
    get length() {
      return data.size;
    },
    clear: () => data.clear(),
    getItem: (k: string) => data.get(k) ?? null,
    key: (i: number) => [...data.keys()][i] ?? null,
    removeItem: (k: string) => void data.delete(k),
    setItem: (k: string, v: string) => void data.set(k, v),
  };
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

const publicEvent = {
  slug: "asha-wedding",
  name: "Asha and Ravi's Wedding",
  type: "wedding",
  eventDate: "2026-12-12",
  welcomeMessage: "Share your favourite moments with us!",
  accentColor: "#C2410C",
  status: "open",
  pinRequired: false,
  compression: "standard",
  limits: { photosPerGuest: 20, videosPerGuest: 5, photoMaxMb: 15, videoMaxMb: 50 },
};

// A controllable queue the test can push states into.
function fakeQueue(initial: QueueItem[] = []) {
  let items = initial;
  const listeners = new Set<(i: QueueItem[]) => void>();
  const set = (next: QueueItem[]) => {
    items = next;
    listeners.forEach((l) => l(items));
  };
  return {
    set,
    allowance: null as { photosLeft: number; videosLeft: number } | null,
    add: vi.fn(async (files: File[]) => {
      set([
        ...items,
        ...files.map((f, n) => ({
          id: `q-${items.length + n}`,
          name: f.name,
          kind: (f.type.startsWith("video/") ? "video" : "photo") as "photo" | "video",
          size: f.size,
          contentType: f.type,
          status: "queued" as const,
          progress: 0,
          attempts: 0,
        })),
      ]);
    }),
    retry: vi.fn(),
    remove: vi.fn(),
    restore: vi.fn(async () => {}),
    subscribe: (l: (i: QueueItem[]) => void) => {
      listeners.add(l);
      return () => void listeners.delete(l);
    },
    items: () => items,
  };
}

const item = (over: Partial<QueueItem>): QueueItem => ({
  id: "i1",
  name: "a.jpg",
  kind: "photo",
  size: 10,
  contentType: "image/jpeg",
  status: "queued",
  progress: 0,
  attempts: 0,
  ...over,
});

function setup(opts: { photosLeft?: number; noSession?: boolean; queue?: ReturnType<typeof fakeQueue> } = {}) {
  const queue = opts.queue ?? fakeQueue();
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path.endsWith("/session")) {
      if (opts.noSession) return json({ code: "session_required", message: "no" }, 403);
      return json({ allowance: { photosLeft: opts.photosLeft ?? 8, videosLeft: 5 } });
    }
    return json(publicEvent);
  }) as typeof fetch;
  const i18n = createI18n("en");
  const storage = fakeStorage();
  const router = createAppRouter({ initialEntries: ["/e/asha-wedding/upload"] });
  render(
    <AppProviders
      apiClient={makeApiClient(() => getDeviceToken(storage), fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <UploadQueueProvider queue={queue as never}>
        <RouterProvider router={router} />
      </UploadQueueProvider>
    </AppProviders>,
  );
  const user = userEvent.setup({ applyAccept: false });
  const pick = async (files: File[], shownBefore = opts.photosLeft ?? 8) => {
    await screen.findAllByText(i18n.t("upload.left", { count: shownBefore }));
    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, files);
  };
  return { queue, i18n, router, user, pick };
}

const MB = 1024 * 1024;
function jpeg(name: string, bytes = 1000) {
  const f = new File(["x"], name, { type: "image/jpeg" });
  Object.defineProperty(f, "size", { value: bytes });
  return f;
}

describe("guest upload page (G3, G4)", () => {
  it("shows the photo and video counters from the allowance and limits", async () => {
    const { i18n } = setup();
    expect(await screen.findByText(i18n.t("upload.left", { count: 8 }))).toBeTruthy();
    expect(screen.getByText(i18n.t("upload.ofPhotos", { total: 20 }))).toBeTruthy();
    expect(screen.getByText(i18n.t("upload.left", { count: 5 }))).toBeTruthy();
    expect(screen.getByText(i18n.t("upload.ofVideos", { total: 5 }))).toBeTruthy();
  });

  it("queues two small JPEGs and drops the photos counter to 6", async () => {
    const { queue, pick, i18n } = setup();
    const a = jpeg("a.jpg");
    const b = jpeg("b.jpg");
    await pick([a, b]);
    expect(queue.add).toHaveBeenCalledTimes(1);
    expect(queue.add.mock.calls[0][0]).toEqual([a, b]);
    expect(await screen.findByText(i18n.t("upload.left", { count: 6 }))).toBeTruthy();
  });

  it("refuses an oversize JPEG and a PDF without queueing them", async () => {
    const { queue, pick, i18n } = setup();
    const big = jpeg("big.jpg", 16 * MB);
    const pdf = new File(["x"], "doc.pdf", { type: "application/pdf" });
    await pick([big, pdf]);
    expect(await screen.findByText(i18n.t("upload.refusedSize", { name: "big.jpg", limit: 15 }))).toBeTruthy();
    expect(screen.getByText(i18n.t("upload.refusedType", { name: "doc.pdf" }))).toBeTruthy();
    expect(queue.add).not.toHaveBeenCalled();
  });

  it("queues only what the allowance allows and refuses the rest", async () => {
    const { queue, pick, i18n } = setup({ photosLeft: 1 });
    const files = [jpeg("a.jpg"), jpeg("b.jpg"), jpeg("c.jpg")];
    await pick(files);
    expect(queue.add.mock.calls[0][0]).toEqual([files[0]]);
    const refusals = await screen.findAllByText(i18n.t("upload.refusedCount", { name: "b.jpg" }));
    expect(refusals.length).toBeGreaterThan(0);
    expect(screen.getByText(i18n.t("upload.refusedCount", { name: "c.jpg" }))).toBeTruthy();
  });

  it("renders a row per queue item in each state, with Retry and Remove actions", async () => {
    const queue = fakeQueue();
    const { i18n, user } = setup({ queue });
    await screen.findByText(i18n.t("upload.left", { count: 8 }));
    act(() =>
      queue.set([
        item({ id: "u", name: "up.jpg", status: "uploading", progress: 0.4 }),
        item({ id: "d", name: "done.jpg", status: "done", progress: 1 }),
        item({ id: "r", name: "retry.jpg", status: "failed", error: { code: "upload_failed", message: "x" } }),
        item({ id: "l", name: "limit.jpg", status: "failed", error: { code: "guest_photo_limit", message: "x" } }),
      ]),
    );
    expect(await screen.findByRole("progressbar")).toBeTruthy();
    expect(screen.getByText(i18n.t("upload.status.done"))).toBeTruthy();

    const retryBtns = screen.getAllByRole("button", { name: i18n.t("upload.retry") });
    expect(retryBtns).toHaveLength(1);
    await user.click(retryBtns[0]);
    expect(queue.retry).toHaveBeenCalledWith("r");

    await user.click(screen.getByRole("button", { name: i18n.t("upload.remove") }));
    expect(queue.remove).toHaveBeenCalledWith("l");
  });

  it("shows Finish only when something is done and nothing is queued or uploading, then goes to thanks", async () => {
    const queue = fakeQueue();
    const { i18n, user, router } = setup({ queue });
    await screen.findByText(i18n.t("upload.left", { count: 8 }));
    const finish = () => screen.queryByRole("button", { name: i18n.t("upload.finish") });

    expect(finish()).toBeNull();
    act(() => queue.set([item({ id: "d", status: "done" }), item({ id: "q", status: "queued" })]));
    expect(finish()).toBeNull();
    act(() => queue.set([item({ id: "d", status: "done" }), item({ id: "u", status: "uploading" })]));
    expect(finish()).toBeNull();
    act(() => queue.set([item({ id: "d", status: "done" })]));
    await user.click(await screen.findByRole("button", { name: i18n.t("upload.finish") }));
    expect(router.state.location.pathname).toBe("/e/asha-wedding/thanks");
  });

  it("redirects to the landing page when there is no guest session (403)", async () => {
    setup({ noSession: true });
    expect(await screen.findByRole("button", { name: "Start" })).toBeTruthy();
  });

  it("takes the allowance from the queue when it has one, minus pending items", async () => {
    const queue = fakeQueue();
    queue.allowance = { photosLeft: 5, videosLeft: 5 };
    const { pick, i18n } = setup({ queue });
    await pick([jpeg("a.jpg")], 5);
    expect(await screen.findByText(i18n.t("upload.left", { count: 4 }))).toBeTruthy();
  });

  it("falls back to the session allowance minus pending items when the queue has none", async () => {
    const queue = fakeQueue();
    const { pick, i18n } = setup({ queue });
    await pick([jpeg("a.jpg")]);
    expect(await screen.findByText(i18n.t("upload.left", { count: 7 }))).toBeTruthy();
  });
});

describe("guest upload page failed row text (G4)", () => {
  const failed = (code: string, message: string) =>
    item({ id: "f", name: "f.jpg", status: "failed", error: { code, message } });

  it.each(["en", "ne"])("shows the %s text for file_missing by code, never the raw message", async (lng) => {
    const queue = fakeQueue();
    const { i18n } = setup({ queue });
    await screen.findByText(i18n.t("upload.left", { count: 8 }));
    try {
      await act(async () => void (await i18n.changeLanguage(lng)));
      act(() => queue.set([failed("file_missing", "File is no longer available")]));
      expect(await screen.findByText(i18n.t("upload.error.file_missing"))).toBeTruthy();
      expect(screen.queryByText("File is no longer available")).toBeNull();
    } finally {
      await act(async () => void (await i18n.changeLanguage("en")));
    }
  });

  it.each(["en", "ne"])("shows the %s upload.error.generic text for an unknown code, not the raw message", async (lng) => {
    const queue = fakeQueue();
    const { i18n } = setup({ queue });
    await screen.findByText(i18n.t("upload.left", { count: 8 }));
    try {
      await act(async () => void (await i18n.changeLanguage(lng)));
      act(() => queue.set([failed("something_new", "Raw server words")]));
      expect(await screen.findByText(i18n.t("upload.error.generic"))).toBeTruthy();
      expect(screen.queryByText("Raw server words")).toBeNull();
    } finally {
      await act(async () => void (await i18n.changeLanguage("en")));
    }
  });
});

// Real queue over a fake fetch, so a refused `begin` travels the whole path.
function setupRefused(beginRefusal: { status: number; code: string }) {
  let refused = false;
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path.endsWith("/session")) return json({ allowance: { photosLeft: 8, videosLeft: 5 } });
    if (path.endsWith("/uploads") && req.method === "POST") {
      refused = true;
      return json({ code: beginRefusal.code, message: "no" }, beginRefusal.status);
    }
    return json({ ...publicEvent, status: refused && beginRefusal.status === 410 ? "closed" : "open" });
  }) as typeof fetch;
  const apiClient = makeApiClient(() => getDeviceToken(fakeStorage()), fakeFetch);
  let saved: QueueItem[] = [];
  const queue = createUploadQueue({
    api: createQueueApi(apiClient, "asha-wedding"),
    storage: { post: async () => {} },
    persistence: {
      load: async () => saved,
      save: async (items) => void (saved = items),
      getFile: async () => undefined,
      putFile: async () => {},
      deleteFile: async () => {},
    },
    sleep: async () => {},
  });
  const i18n = createI18n("en");
  const router = createAppRouter({ initialEntries: ["/e/asha-wedding/upload"] });
  render(
    <AppProviders
      apiClient={apiClient}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <UploadQueueProvider queue={queue}>
        <RouterProvider router={router} />
      </UploadQueueProvider>
    </AppProviders>,
  );
  const user = userEvent.setup({ applyAccept: false });
  const pick = async () => {
    await screen.findAllByText(i18n.t("upload.left", { count: 8 }));
    await user.upload(document.querySelector('input[type="file"]') as HTMLInputElement, [jpeg("a.jpg")]);
  };
  return { i18n, router, pick };
}

describe("guest upload page refusals (G7)", () => {
  it("goes to the closed screen when begin is refused with window_closed", async () => {
    const { i18n, router, pick } = setupRefused({ status: 410, code: "window_closed" });
    await pick();
    expect(await screen.findByRole("heading", { name: i18n.t("status.closed.title") })).toBeTruthy();
    expect(router.state.location.pathname).toBe("/e/asha-wedding/closed");
  });

  it("shows the full screen when begin is refused with event_full", async () => {
    const { i18n, pick } = setupRefused({ status: 422, code: "event_full" });
    await pick();
    expect(await screen.findByRole("heading", { name: i18n.t("status.full.title") })).toBeTruthy();
  });
});

describe("guest upload page offline notice", () => {
  afterEach(() => {
    Reflect.deleteProperty(navigator, "onLine");
  });
  const setOnline = (value: boolean) =>
    Object.defineProperty(navigator, "onLine", { configurable: true, get: () => value });

  it("shows the offline notice on the offline event and hides it on online", async () => {
    const { i18n } = setup();
    await screen.findByText(i18n.t("upload.left", { count: 8 }));
    expect(screen.queryByText(i18n.t("status.offline.title"))).toBeNull();
    setOnline(false);
    act(() => void window.dispatchEvent(new Event("offline")));
    expect(await screen.findByText(i18n.t("status.offline.title"))).toBeTruthy();
    setOnline(true);
    act(() => void window.dispatchEvent(new Event("online")));
    expect(screen.queryByText(i18n.t("status.offline.title"))).toBeNull();
  });
});
