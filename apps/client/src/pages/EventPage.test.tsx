import { describe, expect, it } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { createSession } from "../auth/session";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";

const TOKEN_KEY = "es.client.token";
const NAME = "Aarav and Mina's Wedding";
const OLD_URL = "http://localhost/g/k7m2q9xd";
const NEW_URL = "http://localhost/g/newcode22";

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
    maxEvents: 2,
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
  eventsUsed: 1,
};

function eventBody(over: Record<string, unknown> = {}) {
  return {
    id: "e1",
    slug: "k7m2q9xd",
    name: NAME,
    type: "wedding",
    eventDate: "2027-02-14",
    welcomeMessage: "",
    accentColor: "#0E6B5E",
    pinSet: false,
    windowStart: "2027-02-07T12:00:00Z",
    windowEnd: "2027-03-16T12:00:00Z",
    expiresAt: "2027-05-15T12:00:00Z",
    status: "open",
    guestGalleryVisible: false,
    uploadCount: 449,
    photoCount: 412,
    videoCount: 37,
    guestCount: 23,
    storageBytes: 2040109466, // 1.9 GB
    guestUrl: OLD_URL,
    ...over,
  };
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

type Opts = { status?: string; getStatus?: number; failClose?: boolean };

function setup(opts: Opts = {}) {
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-client" });
  const calls: string[] = [];
  let status = opts.status ?? "open";
  let guestUrl = OLD_URL;
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path === "/api/me") return json(meBody);
    if (path === "/api/events" && req.method === "GET") return json([]);
    if (path === "/api/events/e1/uploads" && req.method === "GET") return json({ items: [] });
    if (path.startsWith("/api/events/e1")) {
      if (req.method !== "GET") calls.push(`${req.method} ${path}`);
      if (req.method === "GET") {
        if (opts.getStatus) return json({ code: "not_found", message: "no" }, opts.getStatus);
        return json(eventBody({ status, guestUrl }));
      }
      if (path.endsWith("/close")) {
        if (opts.failClose) return json({ code: "internal", message: "boom" }, 500);
        status = "closed";
        return json(eventBody({ status, guestUrl }));
      }
      if (path.endsWith("/reopen")) {
        status = "open";
        return json(eventBody({ status, guestUrl }));
      }
      if (path.endsWith("/regenerate-link")) {
        guestUrl = NEW_URL;
        return json(eventBody({ status, guestUrl }));
      }
      if (req.method === "DELETE") return new Response(null, { status: 204 });
    }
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
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/events/e1"] })} />
    </AppProviders>,
  );
  return { t: i18n.t.bind(i18n), calls };
}

type T = ReturnType<typeof setup>["t"];

const heading = () => screen.findByRole("heading", { level: 1, name: NAME });
const openSettings = async (t: T) => {
  await userEvent.click(screen.getByRole("button", { name: t("event.settings") }));
};
const fmt = (iso: string) => new Intl.DateTimeFormat("en", { dateStyle: "medium", timeZone: "UTC" }).format(new Date(iso));

describe("EventPage (C4)", () => {
  it("shows the name, meta line, QR, guest link and Print QR link", async () => {
    const { t } = setup();
    await heading();
    expect(
      screen.getByText(
        t("event.meta", {
          type: t("eventType.wedding"),
          date: fmt("2027-02-14"),
          until: fmt("2027-03-16T12:00:00Z"),
        }),
      ),
    ).toBeTruthy();
    expect(screen.getByRole("img", { name: t("event.qrAlt", { name: NAME }) })).toBeTruthy();
    expect(screen.getByDisplayValue(OLD_URL)).toBeTruthy();
    expect(screen.getByRole("button", { name: t("event.copyLink") })).toBeTruthy();
    expect(screen.getByRole("link", { name: t("event.print") }).getAttribute("href")).toBe("/events/e1/print");
    expect(screen.getByRole("link", { name: t("event.print") }).getAttribute("data-variant")).toBe("secondary");
    expect(screen.getByRole("link", { name: t("event.back") }).getAttribute("href")).toBe("/");
  });

  it("shows photo, video and guest counts and the storage used against the limit", async () => {
    const { t } = setup();
    await heading();
    expect(screen.getByText("412")).toBeTruthy();
    expect(screen.getByText("37")).toBeTruthy();
    expect(screen.getByText("23")).toBeTruthy();
    expect(screen.getByRole("progressbar", { name: t("event.storage", { used: "1.9 GB", limit: 5 }) })).toBeTruthy();
  });

  it("closes an open event and then offers Reopen uploads", async () => {
    const { t, calls } = setup({ status: "open" });
    await heading();
    await userEvent.click(screen.getByRole("button", { name: t("event.close") }));
    expect(await screen.findByRole("button", { name: t("event.reopen") })).toBeTruthy();
    expect(calls).toEqual(["POST /api/events/e1/close"]);
    expect(screen.queryByRole("button", { name: t("event.close") })).toBeNull();
  });

  it("reopens a closed event", async () => {
    const { t, calls } = setup({ status: "closed" });
    await heading();
    expect(screen.queryByRole("button", { name: t("event.close") })).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: t("event.reopen") }));
    expect(await screen.findByRole("button", { name: t("event.close") })).toBeTruthy();
    expect(calls).toEqual(["POST /api/events/e1/reopen"]);
  });

  it("toggles the settings section and reveals regenerate and delete", async () => {
    const { t } = setup();
    await heading();
    const toggle = screen.getByRole("button", { name: t("event.settings") });
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("button", { name: t("event.regenerate") })).toBeNull();
    await userEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("button", { name: t("event.regenerate") })).toBeTruthy();
    expect(screen.getByRole("button", { name: t("event.delete") })).toBeTruthy();
    await userEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("button", { name: t("event.delete") })).toBeNull();
  });

  it("regenerates the link after confirmation and shows the new URL", async () => {
    const { t, calls } = setup();
    await heading();
    await openSettings(t);
    await userEvent.click(screen.getByRole("button", { name: t("event.regenerate") }));
    const dialog = await screen.findByRole("dialog");
    await userEvent.click(within(dialog).getByRole("button", { name: t("event.regenerateConfirm") }));
    expect(await screen.findByDisplayValue(NEW_URL)).toBeTruthy();
    expect(calls).toEqual(["POST /api/events/e1/regenerate-link"]);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("posts nothing when regenerate is cancelled", async () => {
    const { t, calls } = setup();
    await heading();
    await openSettings(t);
    await userEvent.click(screen.getByRole("button", { name: t("event.regenerate") }));
    const dialog = await screen.findByRole("dialog");
    await userEvent.click(within(dialog).getByRole("button", { name: t("event.dialogCancel") }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(calls).toEqual([]);
    expect(screen.getByDisplayValue(OLD_URL)).toBeTruthy();
  });

  it("deletes only after the exact event name is typed, then goes to the dashboard", async () => {
    const { t, calls } = setup();
    await heading();
    await openSettings(t);
    await userEvent.click(screen.getByRole("button", { name: t("event.delete") }));
    const dialog = await screen.findByRole("alertdialog");
    const confirm = within(dialog).getByRole("button", { name: t("event.deleteConfirm") }) as HTMLButtonElement;
    expect(confirm.disabled).toBe(true);
    const input = within(dialog).getByLabelText(t("event.deleteTypeLabel", { name: NAME }));
    await userEvent.type(input, "Aarav and Mina");
    expect(confirm.disabled).toBe(true);
    await userEvent.clear(input);
    await userEvent.type(input, NAME);
    expect(confirm.disabled).toBe(false);
    await userEvent.click(confirm);
    expect(await screen.findByRole("heading", { level: 1, name: t("dashboard.title") })).toBeTruthy();
    expect(calls).toEqual(["DELETE /api/events/e1"]);
  });

  it("shows not found with a link back when the event does not exist", async () => {
    const { t } = setup({ getStatus: 404 });
    expect(await screen.findByText(t("event.notFound"))).toBeTruthy();
    expect(screen.getByRole("link", { name: t("event.back") }).getAttribute("href")).toBe("/");
  });

  it("shows the action failure message when closing fails", async () => {
    const { t } = setup({ failClose: true });
    await heading();
    await userEvent.click(screen.getByRole("button", { name: t("event.close") }));
    expect(await screen.findByText(t("event.actionFailed"))).toBeTruthy();
    expect(screen.getByRole("button", { name: t("event.close") })).toBeTruthy();
  });
});
