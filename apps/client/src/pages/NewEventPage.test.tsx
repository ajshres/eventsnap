import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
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
    id: "e9",
    slug: "e9-slug",
    name: "Event",
    type: "wedding",
    eventDate: "2026-12-12",
    welcomeMessage: "",
    accentColor: "#0E6B5E",
    pinSet: false,
    windowStart: "2026-12-05T00:00:00Z",
    windowEnd: "2026-12-19T00:00:00Z",
    expiresAt: "2027-01-01T00:00:00Z",
    status: "draft",
    guestGalleryVisible: false,
    uploadCount: 0,
    storageBytes: 0,
    guestUrl: "http://localhost/g/e9-slug",
    ...over,
  };
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

type PostResult = { status: number; body: unknown };

function setup(post: PostResult = { status: 201, body: eventBody({}) }) {
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-client" });
  const posts: unknown[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path === "/api/me") return json(meBody(2, 2));
    if (path === "/api/events" && req.method === "POST") {
      posts.push(await req.json());
      return json(post.body, post.status);
    }
    if (path === "/api/events") return json([]);
    if (path === "/api/events/e9") return json({ photoCount: 0, videoCount: 0, guestCount: 0, ...(post.body as object) });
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
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/events/new"] })} />
    </AppProviders>,
  );
  return { t: i18n.t.bind(i18n), posts };
}

type T = ReturnType<typeof setup>["t"];

const submit = (t: T) => userEvent.click(screen.getByRole("button", { name: t("newEvent.submit") }));

async function fillValid(t: T) {
  await userEvent.type(screen.getByLabelText(t("newEvent.name")), "Asha's wedding");
  await userEvent.selectOptions(screen.getByLabelText(t("newEvent.type")), "wedding");
  fireEvent.change(screen.getByLabelText(t("newEvent.date")), { target: { value: "2026-12-12" } });
  await userEvent.click(screen.getByRole("radio", { name: t("newEvent.accentRust") }));
  await userEvent.type(screen.getByLabelText(t("newEvent.pin")), "1234");
  await userEvent.click(screen.getByRole("switch", { name: t("newEvent.gallery") }));
}

describe("NewEventPage (C3)", () => {
  it("shows the fields and an accent radiogroup with Teal checked", async () => {
    const { t } = setup();
    expect(await screen.findByRole("heading", { level: 1, name: t("newEvent.title") })).toBeTruthy();
    const ordered = [
      screen.getByLabelText(t("newEvent.name")),
      screen.getByLabelText(t("newEvent.type")),
      screen.getByLabelText(t("newEvent.date")),
      screen.getByLabelText(t("newEvent.pin")),
      screen.getByLabelText(t("newEvent.welcome")),
      screen.getByRole("radiogroup", { name: t("newEvent.accent") }),
      screen.getByRole("switch", { name: t("newEvent.gallery") }),
    ];
    for (let i = 1; i < ordered.length; i++) {
      expect(ordered[i - 1].compareDocumentPosition(ordered[i]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
    const group = screen.getByRole("radiogroup", { name: t("newEvent.accent") });
    expect(group).toBeTruthy();
    expect(screen.getByRole("radio", { name: t("newEvent.accentTeal") }).getAttribute("aria-checked")).toBe("true");
  });

  it("shows name and date errors on an empty submit and posts nothing", async () => {
    const { t, posts } = setup();
    await screen.findByRole("heading", { level: 1, name: t("newEvent.title") });
    await submit(t);
    expect(await screen.findByText(t("newEvent.error.nameRequired"))).toBeTruthy();
    expect(screen.getByText(t("newEvent.error.dateRequired"))).toBeTruthy();
    expect(posts).toHaveLength(0);
    expect(document.activeElement).toBe(screen.getByLabelText(t("newEvent.name")));
  });

  it("returns to the dashboard when Cancel is clicked", async () => {
    const { t } = setup();
    await screen.findByRole("heading", { level: 1, name: t("newEvent.title") });
    expect(screen.getByRole("link", { name: t("newEvent.cancel") }).getAttribute("data-variant")).toBe("secondary");
    await userEvent.click(screen.getByRole("link", { name: t("newEvent.cancel") }));
    expect(await screen.findByRole("heading", { level: 1, name: t("dashboard.title") })).toBeTruthy();
  });

  it("shows the PIN error for a PIN shorter than 4 digits and posts nothing", async () => {
    const { t, posts } = setup();
    await screen.findByRole("heading", { level: 1, name: t("newEvent.title") });
    await userEvent.type(screen.getByLabelText(t("newEvent.name")), "Party");
    fireEvent.change(screen.getByLabelText(t("newEvent.date")), { target: { value: "2026-12-12" } });
    await userEvent.type(screen.getByLabelText(t("newEvent.pin")), "12");
    await submit(t);
    expect(await screen.findByText(t("newEvent.error.pinInvalid"))).toBeTruthy();
    expect(posts).toHaveLength(0);
  });

  it("posts the valid form without an empty welcomeMessage and opens the event page", async () => {
    const { t, posts } = setup();
    await screen.findByRole("heading", { level: 1, name: t("newEvent.title") });
    await fillValid(t);
    await submit(t);
    expect(await screen.findByRole("heading", { level: 1, name: "Event" })).toBeTruthy();
    expect(posts).toEqual([
      {
        name: "Asha's wedding",
        type: "wedding",
        eventDate: "2026-12-12",
        accentColor: "#9A3412",
        pin: "1234",
        guestGalleryVisible: true,
      },
    ]);
  });

  it("goes to the limit page when the server answers event_limit_reached", async () => {
    const { t } = setup({ status: 409, body: { code: "event_limit_reached", message: "limit" } });
    await screen.findByRole("heading", { level: 1, name: t("newEvent.title") });
    await fillValid(t);
    await submit(t);
    expect(await screen.findByRole("heading", { level: 1, name: t("limit.title") })).toBeTruthy();
    expect(await screen.findByText(t("limit.body", { count: 2, limit: 2 }))).toBeTruthy();
    expect(screen.getByText(t("limit.adminNote"))).toBeTruthy();
    const contact = screen.getByRole("link", { name: t("limit.contact") });
    expect(import.meta.env.VITE_CONTACT_URL).toBeTruthy();
    expect(contact.getAttribute("href")).toBe(import.meta.env.VITE_CONTACT_URL);
    expect(contact.getAttribute("data-variant")).toBe("primary");
    expect(screen.getByRole("link", { name: t("limit.manage") }).getAttribute("data-variant")).toBe("secondary");
    await userEvent.click(screen.getByRole("link", { name: t("limit.manage") }));
    expect(await screen.findByRole("heading", { level: 1, name: t("dashboard.title") })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: t("limit.title") })).toBeNull();
  });

  it("shows the failure message and stays on the form after a server error", async () => {
    const { t } = setup({ status: 500, body: { code: "internal", message: "boom" } });
    await screen.findByRole("heading", { level: 1, name: t("newEvent.title") });
    await fillValid(t);
    await submit(t);
    expect(await screen.findByText(t("newEvent.failed"))).toBeTruthy();
    expect(screen.getByRole("heading", { level: 1, name: t("newEvent.title") })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole("heading", { name: t("limit.title") })).toBeNull());
  });
});
