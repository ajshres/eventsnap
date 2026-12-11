import { describe, expect, it } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { createSession } from "../auth/session";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";

const TOKEN_KEY = "es.client.token";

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

function meBody(eventsUsed: number, maxEvents: number) {
  return {
    user: { id: "u1", email: "client@eventsnap.local", displayName: "Client", role: "client" },
    tenant: { id: "t1", type: "personal", plan: "free" },
    entitlements: {
      maxEvents,
      photosPerGuest: 10,
      videosPerGuest: 1,
      photoMaxMb: 10,
      videoMaxMb: 100,
      eventCapGb: 5,
      retentionDays: 30,
      windowDays: 7,
      liveWallMax: 50,
    },
    flags: { bypassCompression: false },
    eventsUsed,
  };
}

function eventBody(over: Record<string, unknown>) {
  return {
    id: "e1",
    slug: "e1-slug",
    name: "Event",
    type: "wedding",
    eventDate: "2026-12-01",
    welcomeMessage: "Hi",
    accentColor: "#c2410c",
    pinSet: false,
    windowStart: "2026-12-01T00:00:00Z",
    windowEnd: "2026-12-08T00:00:00Z",
    expiresAt: "2027-01-01T00:00:00Z",
    status: "open",
    guestGalleryVisible: false,
    uploadCount: 0,
    storageBytes: 0,
    guestUrl: "http://localhost/g/e1-slug",
    ...over,
  };
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(opts: { eventsUsed: number; maxEvents: number; events?: unknown[]; eventsStatus?: number }) {
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-client" });
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(new Request(input, init).url, "http://localhost").pathname;
    if (path === "/api/me") return json(meBody(opts.eventsUsed, opts.maxEvents));
    if (path === "/api/events") {
      if (opts.eventsStatus) return json({ code: "internal", message: "boom" }, opts.eventsStatus);
      return json(opts.events ?? []);
    }
    const m = path.match(/^\/api\/events\/([^/]+)$/);
    const found = m && (opts.events ?? []).find((e) => (e as { id: string }).id === m[1]);
    if (found) return json({ photoCount: 0, videoCount: 0, guestCount: 0, ...(found as object) });
    return json({ code: "not_found", message: "no" }, 404);
  }) as typeof fetch;
  const session = createSession(storage);
  const i18n = createI18n("en");
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/"] })} />
    </AppProviders>,
  );
  return { t: i18n.t.bind(i18n) };
}

const newEventLinks = () =>
  screen.queryAllByRole("link").filter((a) => a.getAttribute("href") === "/events/new");

describe("DashboardPage (C2)", () => {
  it("lists each event as a link to its page with status, upload count and storage", async () => {
    const { t } = setup({
      eventsUsed: 2,
      maxEvents: 5,
      events: [
        eventBody({ id: "e1", name: "Asha and Ram", status: "open", uploadCount: 42, storageBytes: 1572864 }),
        eventBody({ id: "e2", name: "Birthday Bash", status: "closed", uploadCount: 7, storageBytes: 2097152 }),
      ],
    });
    const first = await screen.findByRole("link", { name: /Asha and Ram/ });
    expect(first.getAttribute("href")).toBe("/events/e1");
    expect(within(first).getByText(t("event.status.open"))).toBeTruthy();
    expect(within(first).getByText("42")).toBeTruthy();
    expect(within(first).getByText("1.5 MB")).toBeTruthy();
    const second = screen.getByRole("link", { name: /Birthday Bash/ });
    expect(second.getAttribute("href")).toBe("/events/e2");
    expect(within(second).getByText(t("event.status.closed"))).toBeTruthy();
    expect(within(second).getByText("7")).toBeTruthy();
    expect(within(second).getByText("2.0 MB")).toBeTruthy();
  });

  it("shows 'N of M events used' and one empty slot linking to /events/new", async () => {
    const { t } = setup({ eventsUsed: 1, maxEvents: 2, events: [eventBody({ name: "Only One" })] });
    expect(await screen.findByText(t("dashboard.eventsUsed", { count: 1, limit: 2 }))).toBeTruthy();
    await screen.findByRole("link", { name: /Only One/ });
    expect(newEventLinks()).toHaveLength(1);
  });

  it("shows no empty slot when the event limit is reached", async () => {
    const { t } = setup({
      eventsUsed: 2,
      maxEvents: 2,
      events: [eventBody({ id: "e1", name: "One" }), eventBody({ id: "e2", name: "Two" })],
    });
    expect(await screen.findByText(t("dashboard.eventsUsed", { count: 2, limit: 2 }))).toBeTruthy();
    await screen.findByRole("link", { name: /Two/ });
    expect(newEventLinks()).toHaveLength(0);
  });

  it("shows no meter and exactly one create-event card when events are unlimited", async () => {
    const { t } = setup({ eventsUsed: 1, maxEvents: 0, events: [eventBody({ name: "Solo" })] });
    await screen.findByRole("link", { name: /Solo/ });
    expect(screen.queryByText(t("dashboard.eventsUsed", { count: 1, limit: 0 }))).toBeNull();
    expect(screen.queryByRole("progressbar")).toBeNull();
    expect(newEventLinks()).toHaveLength(1);
  });

  it("shows exactly one create-event card when events are unlimited and there are no events", async () => {
    setup({ eventsUsed: 0, maxEvents: 0, events: [] });
    await screen.findByRole("heading", { level: 1 });
    await expect.poll(() => newEventLinks().length).toBe(1);
    expect(screen.queryByRole("progressbar")).toBeNull();
  });

  it("shows two empty slots when there are no events and the limit is 2", async () => {
    setup({ eventsUsed: 0, maxEvents: 2, events: [] });
    await screen.findByRole("heading", { level: 1 });
    await screen.findAllByRole("link", { name: /./ }).catch(() => undefined);
    await expect.poll(() => newEventLinks().length).toBe(2);
  });

  it("navigates in-app to the event page when an event card is clicked", async () => {
    const { t } = setup({ eventsUsed: 1, maxEvents: 2, events: [eventBody({ id: "e1", name: "Asha and Ram" })] });
    await userEvent.click(await screen.findByRole("link", { name: /Asha and Ram/ }));
    expect(await screen.findByRole("heading", { level: 1, name: "Asha and Ram" })).toBeTruthy();
    expect(screen.queryByRole("heading", { level: 1, name: t("dashboard.title") })).toBeNull();
  });

  it("navigates in-app to the new-event page when an empty slot is clicked", async () => {
    const { t } = setup({ eventsUsed: 1, maxEvents: 2, events: [eventBody({ name: "Only One" })] });
    await screen.findByRole("link", { name: /Only One/ });
    await expect.poll(() => newEventLinks().length).toBe(1);
    await userEvent.click(newEventLinks()[0]);
    expect(await screen.findByRole("heading", { level: 1, name: t("newEvent.title") })).toBeTruthy();
    expect(screen.queryByRole("heading", { level: 1, name: t("dashboard.title") })).toBeNull();
  });

  it("shows the load error when the events request fails", async () => {
    const { t } = setup({ eventsUsed: 0, maxEvents: 2, eventsStatus: 500 });
    expect(await screen.findByText(t("dashboard.loadError"))).toBeTruthy();
  });
});
