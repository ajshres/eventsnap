import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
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
type Opts = { pages?: Record<string, Page> };

const DEFAULT_PAGES: Record<string, Page> = {
  "": { items: [up("u1"), up("u2", { hidden: true }), up("u3"), up("u4", { kind: "video" })] },
};

function setup(opts: Opts = {}) {
  const pages = opts.pages ?? DEFAULT_PAGES;
  const calls: string[] = [];
  const listQueries: URLSearchParams[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const url = new URL(req.url, "http://localhost");
    const path = url.pathname;
    if (path === "/api/me") return json(meBody);
    if (path === "/api/events" && req.method === "GET") return json([]);
    if (path === "/api/events/e1" && req.method === "GET") return json(eventBody);
    if (path === "/api/events/e1/uploads" && req.method === "GET") {
      listQueries.push(url.searchParams);
      const kind = url.searchParams.get("kind");
      const page = pages[url.searchParams.get("cursor") ?? ""] ?? { items: [] };
      const items = kind ? (page.items as { kind: string }[]).filter((i) => i.kind === kind) : page.items;
      return json({ items, ...(page.nextCursor ? { nextCursor: page.nextCursor } : {}) });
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
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/events/e1"] })} />
    </AppProviders>,
  );
  return { calls, listQueries };
}

const checkboxes = () => screen.findAllByRole("checkbox");
const selectFirst = async (n: number) => {
  const boxes = await checkboxes();
  for (let i = 0; i < n; i++) await userEvent.click(boxes[i]!);
};
const btn = (name: string | RegExp) => screen.queryByRole("button", { name });

afterEach(() => vi.unstubAllGlobals());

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

  it("selecting one upload shows the bar with Hide, Download and Delete", async () => {
    setup();
    await selectFirst(1);
    expect(btn("Hide")).toBeInTheDocument();
    expect(btn("Download")).toBeInTheDocument();
    expect(btn("Delete")).toBeInTheDocument();
    expect(btn("Unhide")).not.toBeInTheDocument();
  });

  it("offers Unhide when every selected upload is hidden", async () => {
    setup();
    const boxes = await checkboxes();
    await userEvent.click(boxes[1]!);
    expect(btn("Unhide")).toBeInTheDocument();
    expect(btn("Hide")).not.toBeInTheDocument();
  });

  it("hides Download when two uploads are selected", async () => {
    setup();
    await selectFirst(2);
    expect(btn("Hide")).toBeInTheDocument();
    expect(btn("Delete")).toBeInTheDocument();
    expect(btn("Download")).not.toBeInTheDocument();
  });

  it("Hide sends hidden:true for each selected upload and clears the selection", async () => {
    const { calls } = setup();
    await selectFirst(2).then(() => undefined);
    // u1 and u2 selected; u2 is already hidden but the mixed selection offers Hide
    await userEvent.click(screen.getByRole("button", { name: "Hide" }));
    await waitFor(() =>
      expect(calls.filter((c) => c.startsWith("PATCH")).sort()).toEqual([
        'PATCH /api/events/e1/uploads/u1 {"hidden":true}',
        'PATCH /api/events/e1/uploads/u2 {"hidden":true}',
      ]),
    );
    await waitFor(() => expect(btn("Delete")).not.toBeInTheDocument());
    for (const box of screen.getAllByRole("checkbox")) expect(box).not.toBeChecked();
  });

  it("Delete asks to confirm, naming the count, then deletes each upload", async () => {
    const { calls } = setup();
    await selectFirst(2);
    await userEvent.click(screen.getByRole("button", { name: "Delete" }));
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
    await userEvent.click(screen.getByRole("button", { name: "Delete" }));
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
    await userEvent.click(screen.getByRole("button", { name: "Download" }));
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

  it("has no Load more without a next cursor", async () => {
    setup();
    await checkboxes();
    expect(btn("Load more")).not.toBeInTheDocument();
  });

  it("keeps Download all (ZIP) visible but disabled when the gallery is empty", async () => {
    const { calls } = setup({ pages: { "": { items: [] } } });
    await screen.findByRole("button", { name: "Download all (ZIP)" });
    const zip = screen.getByRole("button", { name: "Download all (ZIP)" });
    expect(zip).toBeDisabled();
    await userEvent.click(zip);
    expect(calls).toEqual([]);
  });
});
