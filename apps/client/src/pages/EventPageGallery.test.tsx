import { afterEach, describe, expect, it, vi } from "vitest";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { createSession } from "../auth/session";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";

const NAME = "Aarav and Mina's Wedding";

function fakeStorage(initial: Record<string, string> = {}): Storage {
  const data = new Map(Object.entries(initial));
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

const meBody = {
  user: { id: "u1", email: "client@eventsnap.local", displayName: "Client", role: "client" },
  tenant: { id: "t1", type: "personal", plan: "free" },
  entitlements: {
    maxEvents: 2, photosPerGuest: 10, videosPerGuest: 1, photoMaxMb: 10, videoMaxMb: 100,
    eventCapGb: 5, retentionDays: 30, windowDays: 7, liveWallMax: 50,
  },
  flags: { bypassCompression: false },
  eventsUsed: 1,
};

const eventBody = {
  id: "e1", slug: "k7m2q9xd", name: NAME, type: "wedding", eventDate: "2027-02-14", welcomeMessage: "",
  accentColor: "#0E6B5E", pinSet: false, windowStart: "2027-02-07T12:00:00Z", windowEnd: "2027-03-16T12:00:00Z",
  expiresAt: "2027-05-15T12:00:00Z", status: "open", guestGalleryVisible: false, uploadCount: 4,
  photoCount: 3, videoCount: 1, guestCount: 2, storageBytes: 1000, guestUrl: "http://localhost/g/k7m2q9xd",
};

const up = (id: string, over: Record<string, unknown> = {}) => ({
  id, kind: "photo", contentType: "image/jpeg", sizeBytes: 100, createdAt: "2027-02-14T10:00:00Z",
  hidden: false, thumbUrl: `http://cdn/${id}-t.jpg`, url: `http://cdn/${id}.jpg`, ...over,
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

type Page = { items: unknown[]; nextCursor?: string };
type ZipJob = { id: string; status: string; fileCount: number; totalBytes: number; pollAfterMs: number; url?: string };
type Opts = { pages?: Record<string, Page>; gate?: { cursor: string; promise: Promise<void> };
  failing?: { cursor: string; on: boolean }; zip?: { start: ZipJob; polls: ZipJob[]; failStarts?: number } };

const DEFAULT_PAGES: Record<string, Page> = {
  "": { items: [up("u1"), up("u2", { hidden: true }), up("u3"), up("u4", { kind: "video" })] },
};

function setup(opts: Opts = {}) {
  const pages = opts.pages ?? DEFAULT_PAGES;
  const calls: string[] = [];
  const listQueries: URLSearchParams[] = [];
  const zipBodies: string[] = [];
  let pollIndex = 0;
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const url = new URL(req.url, "http://localhost");
    const path = url.pathname;
    if (path === "/api/me") return json(meBody);
    if (path === "/api/events" && req.method === "GET") return json([]);
    if (path === "/api/events/e1" && req.method === "GET") return json(eventBody);
    if (path === "/api/events/e1/uploads" && req.method === "GET") {
      listQueries.push(url.searchParams);
      if (opts.gate && url.searchParams.get("cursor") === opts.gate.cursor) await opts.gate.promise;
      if (opts.failing?.on && url.searchParams.get("cursor") === opts.failing.cursor)
        return json({ code: "internal", message: "boom" }, 500);
      const kind = url.searchParams.get("kind");
      const page = pages[url.searchParams.get("cursor") ?? ""] ?? { items: [] };
      const items = kind ? (page.items as { kind: string }[]).filter((i) => i.kind === kind) : page.items;
      return json({ items, ...(page.nextCursor ? { nextCursor: page.nextCursor } : {}) });
    }
    if (opts.zip && path === "/api/events/e1/zip" && req.method === "POST") {
      zipBodies.push(await req.text());
      pollIndex = 0;
      if (zipBodies.length <= (opts.zip.failStarts ?? 0)) return json({ code: "internal", message: "boom" }, 500);
      return json(opts.zip.start, 202);
    }
    if (opts.zip && path === "/api/events/e1/zip/j1" && req.method === "GET") {
      const polls = opts.zip.polls;
      return json(polls[Math.min(pollIndex++, polls.length - 1)]);
    }
    if (path.startsWith("/api/events/e1/uploads/")) {
      if (req.method === "GET" && path.endsWith("/download")) {
        calls.push(`GET ${path}`);
        return json({ url: "http://cdn/download-signed" });
      }
      const body = req.method === "PATCH" ? await req.text() : "";
      calls.push(`${req.method} ${path}${body ? ` ${body}` : ""}`);
      if (req.method === "DELETE") return new Response(null, { status: 204 });
      if (req.method === "PATCH") return json(up(path.split("/").pop() as string, JSON.parse(body)));
    }
    return json({ code: "not_found", message: "no" }, 404);
  }) as typeof fetch;
  const session = createSession(fakeStorage({ "es.client.token": "dev-client" }));
  const i18n = createI18n("en");
  const view = render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/events/e1"] })} />
    </AppProviders>,
  );
  return { calls, listQueries, zipBodies, unmount: view.unmount };
}

const checkboxes = () => screen.findAllByRole("checkbox");
const selectFirst = async (n: number) => {
  const boxes = await checkboxes();
  for (let i = 0; i < n; i++) await userEvent.click(boxes[i]!);
};
const btn = (name: string | RegExp) => screen.queryByRole("button", { name });

const t = createI18n("en").t.bind(createI18n("en"));
const ACTIONS = t("gallery.actions");
const DOWNLOAD_ALL = t("gallery.downloadAll");
const openMenu = async () => {
  if (!screen.queryByRole("menu")) await userEvent.click(await screen.findByRole("button", { name: ACTIONS }));
  return screen.findByRole("menu");
};
const item = async (name: string | RegExp) => {
  const menu = await openMenu();
  return within(menu).findByRole("menuitem", { name });
};
const noItem = async (name: string | RegExp) => {
  const menu = await openMenu();
  expect(within(menu).queryByRole("menuitem", { name })).not.toBeInTheDocument();
};
const clickItem = async (name: string | RegExp) => userEvent.click(await item(name));
const isDisabled = (el: HTMLElement) => el.hasAttribute("disabled") || el.getAttribute("aria-disabled") === "true";

afterEach(() => vi.unstubAllGlobals());

// jsdom has no IntersectionObserver: a fake that records what is observed and lets a test fire entries.
type FakeObserver = {
  callback: IntersectionObserverCallback;
  options?: IntersectionObserverInit;
  targets: Set<Element>;
  disconnected: boolean;
};
let observers: FakeObserver[] = [];
const entry = (target: Element): IntersectionObserverEntry =>
  ({ isIntersecting: true, target, intersectionRatio: 1 }) as unknown as IntersectionObserverEntry;

function installIntersectionObserver({ autoIntersect = false } = {}) {
  observers = [];
  class Fake {
    private rec: FakeObserver;
    constructor(callback: IntersectionObserverCallback, options?: IntersectionObserverInit) {
      this.rec = { callback, options, targets: new Set(), disconnected: false };
      observers.push(this.rec);
    }
    observe = (el: Element) => {
      this.rec.targets.add(el);
      if (autoIntersect) {
        queueMicrotask(() => {
          if (this.rec.disconnected || !this.rec.targets.has(el)) return;
          act(() => this.rec.callback([entry(el)], this as unknown as IntersectionObserver));
        });
      }
    };
    unobserve = (el: Element) => void this.rec.targets.delete(el);
    disconnect = () => {
      this.rec.disconnected = true;
      this.rec.targets.clear();
    };
    takeRecords = () => [];
  }
  vi.stubGlobal("IntersectionObserver", Fake);
}
// Elements currently watched by a live observer and still in the document: the sentinel.
const liveTargets = () =>
  observers.filter((o) => !o.disconnected).flatMap((o) => [...o.targets]).filter((el) => el.isConnected);
const fireIntersect = () =>
  act(() => {
    for (const o of observers.filter((x) => !x.disconnected))
      for (const el of o.targets) o.callback([entry(el)], {} as IntersectionObserver);
  });

describe("EventPage gallery (C4)", () => {
  it("shows the uploads under a Gallery heading, marking the hidden one", async () => {
    setup();
    expect(await screen.findByText("Gallery")).toBeInTheDocument();
    expect(await checkboxes()).toHaveLength(4);
    expect(screen.getAllByText("Hidden")).toHaveLength(1);
  });

  it("shows the empty state when there are no uploads", async () => {
    setup({ pages: { "": { items: [] } } });
    expect(await screen.findByText("No uploads yet.")).toBeInTheDocument();
  });

  it("refetches with kind=photo when the host chooses Photos", async () => {
    const { listQueries } = setup();
    await checkboxes();
    await userEvent.selectOptions(screen.getByRole("combobox"), "Photos");
    await waitFor(() => expect(listQueries.at(-1)?.get("kind")).toBe("photo"));
    await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(3));
  });

  it("selecting one upload shows the count and offers Hide, Download and Delete in the Actions menu, not as buttons", async () => {
    setup();
    await selectFirst(1);
    expect(screen.getByText("1 selected")).toBeInTheDocument();
    for (const name of ["Hide", "Download", "Delete"]) expect(btn(name)).not.toBeInTheDocument();
    expect(await item("Hide")).toBeInTheDocument();
    expect(await item("Download")).toBeInTheDocument();
    expect(await item("Delete")).toBeInTheDocument();
    await noItem("Unhide");
  });

  it("offers Unhide when every selected upload is hidden", async () => {
    setup();
    const boxes = await checkboxes();
    await userEvent.click(boxes[1]!);
    expect(await item("Unhide")).toBeInTheDocument();
    await noItem("Hide");
  });

  it("with two uploads selected the menu has Download selected (2) instead of Download", async () => {
    setup();
    await selectFirst(2);
    expect(await item("Hide")).toBeInTheDocument();
    expect(await item("Delete")).toBeInTheDocument();
    expect(await item("Download selected (2)")).toBeInTheDocument();
    await noItem("Download");
  });

  it("with nothing selected the Actions menu holds only Download all, and the header has no Download all button", async () => {
    setup();
    await checkboxes();
    expect(btn(DOWNLOAD_ALL)).not.toBeInTheDocument();
    const menu = await openMenu();
    const items = within(menu).getAllByRole("menuitem");
    expect(items).toHaveLength(1);
    expect(items[0]).toHaveAccessibleName(DOWNLOAD_ALL);
    expect(screen.queryByText(/\d+ selected/)).not.toBeInTheDocument();
  });

  it("Select all / Select none stays a plain button outside the Actions menu", async () => {
    setup();
    await checkboxes();
    expect(screen.getByRole("button", { name: "Select all" })).toBeInTheDocument();
    const menu = await openMenu();
    expect(within(menu).queryByRole("menuitem", { name: /^Select/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Select all" }));
    expect(screen.getByRole("button", { name: "Select none" })).toBeInTheDocument();
  });

  it("with a selection the header reads: N selected, then Select all / Select none, then Actions", async () => {
    setup();
    await selectFirst(1);
    const count = screen.getByText(t("gallery.selected", { count: 1 }));
    const selectBtn = screen.getByRole("button", { name: /^Select (all|none)$/ });
    const actions = screen.getByRole("button", { name: ACTIONS });
    expect(count.compareDocumentPosition(selectBtn) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(selectBtn.compareDocumentPosition(actions) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("Hide sends hidden:true for each selected upload and clears the selection", async () => {
    const { calls } = setup();
    await selectFirst(2).then(() => undefined);
    // u1 and u2 selected; u2 is already hidden but the mixed selection offers Hide
    await clickItem("Hide");
    await waitFor(() =>
      expect(calls.filter((c) => c.startsWith("PATCH")).sort()).toEqual([
        'PATCH /api/events/e1/uploads/u1 {"hidden":true}',
        'PATCH /api/events/e1/uploads/u2 {"hidden":true}',
      ]),
    );
    await waitFor(() => expect(screen.queryByText(/\d+ selected/)).not.toBeInTheDocument());
    for (const box of screen.getAllByRole("checkbox")) expect(box).not.toBeChecked();
  });

  it("Delete asks to confirm, naming the count, then deletes each upload", async () => {
    const { calls } = setup();
    await selectFirst(2);
    await clickItem("Delete");
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByText(/2/)).toBeInTheDocument();
    expect(calls.filter((c) => c.startsWith("DELETE"))).toEqual([]);
    await userEvent.click(within(dialog).getByRole("button", { name: /^delete/i }));
    await waitFor(() =>
      expect(calls.filter((c) => c.startsWith("DELETE")).sort()).toEqual([
        "DELETE /api/events/e1/uploads/u1",
        "DELETE /api/events/e1/uploads/u2",
      ]),
    );
  });

  it("cancelling the delete dialog sends nothing", async () => {
    const { calls } = setup();
    await selectFirst(1);
    await clickItem("Delete");
    const dialog = await screen.findByRole("alertdialog");
    await userEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();
    expect(calls).toEqual([]);
  });

  it("Download fetches the signed url for the one selected upload and navigates to it", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...globalThis.location, origin: globalThis.location.origin, assign });
    const { calls } = setup();
    await selectFirst(1);
    await clickItem("Download");
    await waitFor(() => expect(assign).toHaveBeenCalledWith("http://cdn/download-signed"));
    expect(calls).toContain("GET /api/events/e1/uploads/u1/download");
  });

  it("Load more appears with a next cursor and fetches the next page", async () => {
    const { listQueries } = setup({
      pages: {
        "": { items: [up("u1")], nextCursor: "c2" },
        c2: { items: [up("u5")] },
      },
    });
    expect(await checkboxes()).toHaveLength(1);
    await userEvent.click(screen.getByRole("button", { name: "Load more" }));
    await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(2));
    expect(listQueries.at(-1)?.get("cursor")).toBe("c2");
    await waitFor(() => expect(btn("Load more")).not.toBeInTheDocument());
  });

  describe("infinite scroll", () => {
    const TWO = {
      "": { items: [up("u1")], nextCursor: "c2" },
      c2: { items: [up("u5")] },
    };
    const cursors = (q: URLSearchParams[]) => q.map((x) => x.get("cursor") ?? "");

    it("requests the next page, once, when the sentinel below the grid comes into view, without clicking Load more", async () => {
      installIntersectionObserver();
      const { listQueries } = setup({ pages: TWO });
      expect(await checkboxes()).toHaveLength(1);
      await waitFor(() => expect(liveTargets()).toHaveLength(1));
      expect(observers.find((o) => o.targets.size)?.options?.rootMargin).toMatch(/\d+px/);
      fireIntersect();
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(2));
      expect(cursors(listQueries)).toEqual(["", "c2"]);
    });

    it("does not request again while a page is loading, even if the observer fires again", async () => {
      installIntersectionObserver();
      let release!: () => void;
      const promise = new Promise<void>((r) => (release = r));
      const { listQueries } = setup({ pages: TWO, gate: { cursor: "c2", promise } });
      await checkboxes();
      await waitFor(() => expect(liveTargets()).toHaveLength(1));
      fireIntersect();
      await waitFor(() => expect(cursors(listQueries)).toEqual(["", "c2"]));
      fireIntersect();
      fireIntersect();
      await new Promise((r) => setTimeout(r, 30));
      expect(cursors(listQueries)).toEqual(["", "c2"]);
      release();
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(2));
      expect(cursors(listQueries)).toEqual(["", "c2"]);
    });

    it("keeps requesting while the sentinel stays in view, then drops the sentinel and stops after the last page", async () => {
      installIntersectionObserver({ autoIntersect: true });
      const { listQueries } = setup({
        pages: {
          "": { items: [up("u1")], nextCursor: "c2" },
          c2: { items: [up("u2")], nextCursor: "c3" },
          c3: { items: [up("u3")] },
        },
      });
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(3));
      expect(cursors(listQueries)).toEqual(["", "c2", "c3"]);
      await waitFor(() => expect(liveTargets()).toHaveLength(0));
      fireIntersect();
      await new Promise((r) => setTimeout(r, 30));
      expect(cursors(listQueries)).toEqual(["", "c2", "c3"]);
    });

    it("after a failed next-page request does not retry automatically while the sentinel stays in view; Load more retries it", async () => {
      installIntersectionObserver({ autoIntersect: true });
      const failing = { cursor: "c2", on: true };
      let release!: () => void;
      const promise = new Promise<void>((r) => (release = r));
      const { listQueries } = setup({ pages: TWO, failing, gate: { cursor: "c2", promise } });
      await waitFor(() => expect(cursors(listQueries)).toContain("c2"));
      // let the loading state render before the request fails, as a slow network would
      await new Promise((r) => setTimeout(r, 50));
      release();
      await new Promise((r) => setTimeout(r, 150));
      expect(cursors(listQueries)).toEqual(["", "c2"]);
      expect(screen.getAllByRole("checkbox")).toHaveLength(1);

      failing.on = false;
      await userEvent.click(await screen.findByRole("button", { name: "Load more" }));
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(2));
      expect(cursors(listQueries)).toEqual(["", "c2", "c2"]);
    });

    it("still shows Load more with a next page, and clicking it fetches the next page", async () => {
      installIntersectionObserver();
      const { listQueries } = setup({ pages: TWO });
      await checkboxes();
      await userEvent.click(await screen.findByRole("button", { name: "Load more" }));
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(2));
      expect(cursors(listQueries)).toEqual(["", "c2"]);
      await waitFor(() => expect(btn("Load more")).not.toBeInTheDocument());
    });

    it("disconnects the observer when the gallery unmounts", async () => {
      installIntersectionObserver();
      const { unmount } = setup({ pages: TWO });
      await checkboxes();
      await waitFor(() => expect(liveTargets()).toHaveLength(1));
      unmount();
      expect(observers.length).toBeGreaterThan(0);
      expect(observers.every((o) => o.disconnected)).toBe(true);
    });
  });

  it("has no Load more without a next cursor", async () => {
    setup();
    await checkboxes();
    expect(btn("Load more")).not.toBeInTheDocument();
  });

  it("toggles between Select all and Select none, selecting and clearing every shown upload", async () => {
    setup({ pages: { "": { items: [up("u1"), up("u2"), up("u3")] } } });
    const selectAll = await screen.findByRole("button", { name: "Select all" });
    expect(screen.queryByText("3 selected")).not.toBeInTheDocument();

    await userEvent.click(selectAll);
    for (const box of await checkboxes()) expect(box).toBeChecked();
    expect(screen.getByText("3 selected")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Select none" }));
    for (const box of screen.getAllByRole("checkbox")) expect(box).not.toBeChecked();
    expect(screen.queryByText("3 selected")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: /^Select all$/ })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Select all \(/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Select (all|none).*\d/ })).not.toBeInTheDocument();
  });

  describe("select all with filters and Load more", () => {
    const MIXED = { "": { items: [up("u1"), up("u2"), up("u3", { kind: "video" })] } };
    const filterTo = async (name: string, count: number) => {
      await userEvent.selectOptions(screen.getByRole("combobox"), name);
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(count));
    };

    it("under the Photos filter Select all selects only the shown photos; the selection survives going back to All", async () => {
      setup({ pages: MIXED });
      await checkboxes();
      await filterTo("Photos", 2);
      await userEvent.click(screen.getByRole("button", { name: "Select all" }));
      expect(screen.getByText("2 selected")).toBeInTheDocument();

      await filterTo("All", 3);
      const boxes = screen.getAllByRole("checkbox");
      expect(boxes[0]).toBeChecked();
      expect(boxes[1]).toBeChecked();
      expect(boxes[2]).not.toBeChecked();
      expect(screen.getByText("2 selected")).toBeInTheDocument();
      await userEvent.click(screen.getByRole("button", { name: "Select all" }));
      expect(screen.getByText("3 selected")).toBeInTheDocument();
      expect(screen.getByRole("button", { name: "Select none" })).toBeInTheDocument();
    });

    it("Select none under the Photos filter clears only the shown selection and keeps the hidden-from-view video selected", async () => {
      setup({ pages: MIXED });
      await checkboxes();
      await userEvent.click(screen.getByRole("button", { name: "Select all" }));
      expect(screen.getByText("3 selected")).toBeInTheDocument();

      await filterTo("Photos", 2);
      expect(screen.getByText("2 selected")).toBeInTheDocument();
      await userEvent.click(screen.getByRole("button", { name: "Select none" }));
      expect(screen.queryByText(/\d+ selected/)).not.toBeInTheDocument();
      await noItem("Delete");

      await filterTo("All", 3);
      const boxes = screen.getAllByRole("checkbox");
      expect(boxes[0]).not.toBeChecked();
      expect(boxes[1]).not.toBeChecked();
      expect(boxes[2]).toBeChecked();
      expect(screen.getByText("1 selected")).toBeInTheDocument();
      expect(screen.getByRole("button", { name: "Select all" })).toBeInTheDocument();
    });

    it("Load more does not select the newly loaded uploads and Select all then selects every loaded upload", async () => {
      setup({
        pages: {
          "": { items: [up("u1"), up("u2")], nextCursor: "c2" },
          c2: { items: [up("u3"), up("u4"), up("u5")] },
        },
      });
      await userEvent.click(await screen.findByRole("button", { name: "Select all" }));
      expect(screen.getByText("2 selected")).toBeInTheDocument();

      await userEvent.click(screen.getByRole("button", { name: "Load more" }));
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(5));
      const boxes = screen.getAllByRole("checkbox");
      expect(boxes[0]).toBeChecked();
      expect(boxes[1]).toBeChecked();
      for (const box of boxes.slice(2)) expect(box).not.toBeChecked();
      expect(screen.getByText("2 selected")).toBeInTheDocument();
      await userEvent.click(screen.getByRole("button", { name: "Select all" }));
      for (const box of screen.getAllByRole("checkbox")) expect(box).toBeChecked();
      expect(screen.getByText("5 selected")).toBeInTheDocument();
    });
  });

  it("disables the select toggle when the gallery is empty", async () => {
    setup({ pages: { "": { items: [] } } });
    await screen.findByText("No uploads yet.");
    expect(screen.getByRole("button", { name: "Select all" })).toBeDisabled();
  });

  it("keeps Download all in the Actions menu but disabled when the gallery is empty", async () => {
    const { calls } = setup({ pages: { "": { items: [] } } });
    await screen.findByText("No uploads yet.");
    const zip = await item(DOWNLOAD_ALL);
    expect(isDisabled(zip)).toBe(true);
    await userEvent.click(zip);
    expect(calls).toEqual([]);
  });

  describe("Download selected (ZIP of the selection)", () => {
    const job = (over: Partial<ZipJob>): ZipJob => ({
      id: "j1", status: "pending", fileCount: 2, totalBytes: 200, pollAfterMs: 10, ...over,
    });
    const THREE = { "": { items: [up("u1"), up("u2"), up("u3", { kind: "video" })] } };

    it("with two of three selected, Download selected (2) sends exactly those ids, shows the preparing notice, then navigates once", async () => {
      const assign = vi.fn();
      vi.stubGlobal("location", { ...globalThis.location, origin: globalThis.location.origin, assign });
      const { zipBodies } = setup({
        pages: THREE,
        zip: {
          start: job({}),
          polls: [job({ status: "running" }), job({ status: "running" }), job({ status: "ready", url: "http://cdn/sel.zip" })],
        },
      });
      await selectFirst(2);
      await clickItem("Download selected (2)");
      expect(await screen.findByText("Preparing your ZIP · 2 files")).toBeInTheDocument();
      await waitFor(() => expect(assign).toHaveBeenCalledTimes(1));
      expect(assign).toHaveBeenCalledWith("http://cdn/sel.zip");
      expect(zipBodies).toHaveLength(1);
      expect(JSON.parse(zipBodies[0]!)).toEqual({ uploadIds: ["u1", "u2"] });
    });

    it("with exactly one selected, the menu has Download and no Download selected item", async () => {
      setup({ pages: THREE });
      await selectFirst(1);
      expect(await item("Download")).toBeInTheDocument();
      await noItem(/Download selected/);
    });

    it("with nothing selected, the menu has no Download selected item", async () => {
      setup({ pages: THREE });
      await checkboxes();
      await noItem(/Download selected/);
    });

    it("never sends selected ids that the current filter hides", async () => {
      const { zipBodies } = setup({
        pages: THREE,
        zip: { start: job({}), polls: [job({ status: "running" })] },
      });
      await checkboxes();
      await userEvent.click(screen.getByRole("button", { name: "Select all" }));
      await userEvent.selectOptions(screen.getByRole("combobox"), "Photos");
      await waitFor(() => expect(screen.getAllByRole("checkbox")).toHaveLength(2));
      await clickItem("Download selected (2)");
      await waitFor(() => expect(zipBodies).toHaveLength(1));
      expect(JSON.parse(zipBodies[0]!)).toEqual({ uploadIds: ["u1", "u2"] });
    });

    it("Download all still sends no body after a selection was downloaded", async () => {
      const { zipBodies } = setup({
        pages: THREE,
        zip: { start: job({}), polls: [job({ status: "ready", url: "http://cdn/sel.zip" })] },
      });
      vi.stubGlobal("location", { ...globalThis.location, origin: globalThis.location.origin, assign: vi.fn() });
      await selectFirst(2);
      await clickItem("Download selected (2)");
      await waitFor(() => expect(zipBodies).toHaveLength(1));
      await clickItem(DOWNLOAD_ALL);
      await waitFor(() => expect(zipBodies).toHaveLength(2));
      expect(zipBodies[1]).toBe("");
    });

    describe("Try again after a failed ZIP", () => {
      const failed = job({ status: "failed" });
      const retry = () => screen.findByRole("button", { name: "Try again" });

      it("after a failed selected download, Try again re-sends the same ids", async () => {
        const { zipBodies } = setup({ pages: THREE, zip: { start: job({}), polls: [failed] } });
        await selectFirst(2);
        await clickItem("Download selected (2)");
        await userEvent.click(await retry());
        await waitFor(() => expect(zipBodies).toHaveLength(2));
        expect(JSON.parse(zipBodies[0]!)).toEqual({ uploadIds: ["u1", "u2"] });
        expect(zipBodies[1]).toBe(zipBodies[0]);
      });

      it("after a failed Download all, Try again still sends no body", async () => {
        const { zipBodies } = setup({ pages: THREE, zip: { start: job({}), polls: [failed] } });
        await checkboxes();
        await clickItem(DOWNLOAD_ALL);
        await userEvent.click(await retry());
        await waitFor(() => expect(zipBodies).toHaveLength(2));
        expect(zipBodies).toEqual(["", ""]);
      });

      it("Download all after a failed selection forgets the selection, so its Try again sends no body", async () => {
        const { zipBodies } = setup({ pages: THREE, zip: { start: job({}), polls: [failed] } });
        await selectFirst(2);
        await clickItem("Download selected (2)");
        await retry();
        await clickItem(DOWNLOAD_ALL);
        await waitFor(() => expect(zipBodies).toHaveLength(2));
        expect(zipBodies[1]).toBe("");
        await userEvent.click(await retry());
        await waitFor(() => expect(zipBodies).toHaveLength(3));
        expect(zipBodies[2]).toBe("");
      });

      it("when the start request itself fails for a selection, Try again re-sends the same ids", async () => {
        const { zipBodies } = setup({
          pages: THREE,
          zip: { start: job({}), polls: [job({ status: "running" })], failStarts: 1 },
        });
        await selectFirst(2);
        await clickItem("Download selected (2)");
        await userEvent.click(await retry());
        await waitFor(() => expect(zipBodies).toHaveLength(2));
        expect(zipBodies[1]).toBe(JSON.stringify({ uploadIds: ["u1", "u2"] }));
      });
    });
  });
});
