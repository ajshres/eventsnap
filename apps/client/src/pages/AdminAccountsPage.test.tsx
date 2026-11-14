import { describe, expect, it } from "vitest";
import { render, screen, within } from "@testing-library/react";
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

const ent = {
  maxEvents: 2,
  photosPerGuest: 21,
  videosPerGuest: 6,
  photoMaxMb: 15,
  videoMaxMb: 55,
  eventCapGb: 5,
  retentionDays: 90,
  windowDays: 7,
  liveWallMax: 50,
};

const tenants = [
  { id: "t-a", ownerEmail: "a@b.c", plan: "free", entitlements: ent, eventsUsed: 1 },
  {
    id: "t-z",
    ownerEmail: "z@y.x",
    plan: "custom",
    entitlements: { ...ent, maxEvents: 0, photosPerGuest: 77, videosPerGuest: 8, photoMaxMb: 33, videoMaxMb: 88 },
    eventsUsed: 4,
  },
];

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(opts: { role: "admin" | "client"; path?: string }) {
  const storage = fakeStorage({ [TOKEN_KEY]: opts.role === "admin" ? "dev-admin" : "dev-client" });
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(new Request(input, init).url, "http://localhost").pathname;
    if (path === "/api/me")
      return json({
        user: { id: "u1", email: "me@eventsnap.local", displayName: "Me", role: opts.role },
        tenant: { id: "t1", type: "personal", plan: "free" },
        entitlements: ent,
        flags: { bypassCompression: false },
        eventsUsed: 0,
      });
    if (path === "/api/events") return json([]);
    if (path === "/api/admin/tenants")
      return opts.role === "admin" ? json(tenants) : json({ code: "forbidden", message: "no" }, 403);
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
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: [opts.path ?? "/"] })} />
    </AppProviders>,
  );
  return { t: i18n.t.bind(i18n) };
}

describe("AdminAccountsPage (FR-C11)", () => {
  it("shows an admin one row per account with email, plan, events used / allowed, per-guest counts and sizes", async () => {
    setup({ role: "admin", path: "/admin/accounts" });
    const table = await screen.findByRole("table", { name: "Accounts" });
    const rowA = within(within(table).getByRole("link", { name: "a@b.c" }).closest("tr") as HTMLElement);
    for (const text of ["Free", "1 / 2", "21", "6", "15 MB", "55 MB"]) {
      expect(rowA.getByText(text)).toBeTruthy();
    }
    const rowZ = within(within(table).getByRole("link", { name: "z@y.x" }).closest("tr") as HTMLElement);
    for (const text of ["Custom", "4 / Unlimited", "77", "8", "33 MB", "88 MB"]) {
      expect(rowZ.getByText(text)).toBeTruthy();
    }
  });

  it("links each row's email to its edit page /admin/accounts/{id}", async () => {
    setup({ role: "admin", path: "/admin/accounts" });
    const a = await screen.findByRole("link", { name: "a@b.c" });
    expect(a.getAttribute("href")).toBe("/admin/accounts/t-a");
    expect(screen.getByRole("link", { name: "z@y.x" }).getAttribute("href")).toBe("/admin/accounts/t-z");
  });

  it("sends a client who opens /admin/accounts to the dashboard", async () => {
    const { t } = setup({ role: "client", path: "/admin/accounts" });
    expect(await screen.findByRole("heading", { level: 1, name: t("dashboard.title") })).toBeTruthy();
    expect(screen.queryByRole("table", { name: "Accounts" })).toBeNull();
  });
});

describe("Admin nav link", () => {
  it("shows an 'Admin' header link to /admin/accounts for an admin", async () => {
    setup({ role: "admin" });
    const link = await screen.findByRole("link", { name: "Admin" });
    expect(link.getAttribute("href")).toBe("/admin/accounts");
    expect(link.getAttribute("data-variant")).toBe("nav");
  });

  it("shows no 'Admin' link to a client", async () => {
    const { t } = setup({ role: "client" });
    await screen.findByRole("link", { name: t("nav.account") });
    expect(screen.queryByRole("link", { name: "Admin" })).toBeNull();
  });
});
