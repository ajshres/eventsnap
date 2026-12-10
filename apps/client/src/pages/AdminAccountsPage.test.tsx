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

const PAGE_SIZE = 25;
const numbered = (n: number) =>
  Array.from({ length: n }, (_, i) => ({
    id: `t-${i + 1}`,
    ownerEmail: `user${String(i + 1).padStart(2, "0")}@x.io`,
    plan: "free",
    entitlements: ent,
    eventsUsed: 0,
  }));

function setup(opts: { role: "admin" | "client"; path?: string; accounts?: typeof tenants }) {
  const accounts = opts.accounts ?? tenants;
  const tenantRequests: URLSearchParams[] = [];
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
    if (path === "/api/admin/tenants") {
      if (opts.role !== "admin") return json({ code: "forbidden", message: "no" }, 403);
      const params = new URL(new Request(input, init).url, "http://localhost").searchParams;
      tenantRequests.push(params);
      const q = (params.get("q") ?? "").toLowerCase();
      const page = Number(params.get("page") ?? "1");
      const pageSize = Number(params.get("pageSize") ?? String(PAGE_SIZE));
      const matching = accounts.filter((a) => a.ownerEmail.toLowerCase().includes(q));
      return json({
        items: matching.slice((page - 1) * pageSize, page * pageSize),
        total: matching.length,
        page,
        pageSize,
      });
    }
    return json({ code: "not_found", message: "no" }, 404);
  }) as typeof fetch;
  const session = createSession(storage);
  const i18n = createI18n("en");
  const router = createAppRouter({ devSignIn: true, initialEntries: [opts.path ?? "/"] });
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={router} />
    </AppProviders>,
  );
  return { t: i18n.t.bind(i18n), tenantRequests, router };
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

describe("AdminAccountsPage search and pages (FR-C11)", () => {
  const sixty = numbered(60);
  const lastRequest = (reqs: URLSearchParams[]) => reqs[reqs.length - 1];

  it("shows the first page's rows and no pagination when there are 25 accounts or fewer", async () => {
    const { tenantRequests } = setup({ role: "admin", path: "/admin/accounts", accounts: numbered(25) });
    expect(await screen.findByRole("link", { name: "user25@x.io" })).toBeTruthy();
    expect(screen.queryByRole("navigation", { name: "Accounts pages" })).toBeNull();
    expect(tenantRequests[0].get("page")).toBe("1");
    expect(tenantRequests[0].get("pageSize")).toBe("25");
    expect(tenantRequests[0].has("q")).toBe(false);
  });

  it("shows 'Page 1 of 3' for 60 accounts and Next loads page 2's rows and puts page=2 in the URL", async () => {
    const { tenantRequests, router } = setup({ role: "admin", path: "/admin/accounts", accounts: sixty });
    expect(await screen.findByRole("link", { name: "user01@x.io" })).toBeTruthy();
    const nav = screen.getByRole("navigation", { name: "Accounts pages" });
    expect(within(nav).getByText("Page 1 of 3")).toBeTruthy();
    await userEvent.click(within(nav).getByRole("button", { name: "Next" }));
    expect(await screen.findByRole("link", { name: "user26@x.io" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "user01@x.io" })).toBeNull();
    expect(lastRequest(tenantRequests).get("page")).toBe("2");
    expect(new URLSearchParams(router.state.location.search).get("page")).toBe("2");
    expect(screen.getByText("Page 2 of 3")).toBeTruthy();
  });

  it("sends the typed search after a pause, goes back to page 1 and shows the matching rows", async () => {
    const { tenantRequests, router } = setup({
      role: "admin",
      path: "/admin/accounts?page=2",
      accounts: sixty,
    });
    expect(await screen.findByRole("link", { name: "user26@x.io" })).toBeTruthy();
    await userEvent.type(screen.getByRole("searchbox", { name: "Search by email or name" }), "user07");
    await waitFor(() => expect(lastRequest(tenantRequests).get("q")).toBe("user07"), { timeout: 3000 });
    expect(lastRequest(tenantRequests).get("page")).toBe("1");
    expect(await screen.findByRole("link", { name: "user07@x.io" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "user26@x.io" })).toBeNull();
    const params = new URLSearchParams(router.state.location.search);
    expect(params.get("q")).toBe("user07");
    expect(params.get("page") ?? "1").toBe("1");
    // debounced: no request carried a half-typed search
    for (const r of tenantRequests) expect(["user07", null]).toContain(r.get("q"));
  });

  it("reads the search and page from the URL on first load", async () => {
    const { tenantRequests } = setup({
      role: "admin",
      path: "/admin/accounts?q=user&page=3",
      accounts: sixty,
    });
    expect(await screen.findByRole("link", { name: "user51@x.io" })).toBeTruthy();
    expect(tenantRequests[0].get("q")).toBe("user");
    expect(tenantRequests[0].get("page")).toBe("3");
    expect(
      (screen.getByRole("searchbox", { name: "Search by email or name" }) as HTMLInputElement).value,
    ).toBe("user");
    expect(screen.getByText("Page 3 of 3")).toBeTruthy();
  });

  it("falls back to the last page when the requested page is past the end", async () => {
    const { router } = setup({ role: "admin", path: "/admin/accounts?page=9", accounts: sixty });
    expect(await screen.findByRole("link", { name: "user51@x.io" })).toBeTruthy();
    expect(screen.getByText("Page 3 of 3")).toBeTruthy();
    await waitFor(() => expect(new URLSearchParams(router.state.location.search).get("page")).toBe("3"));
  });

  it("says no accounts match when a search finds nothing", async () => {
    setup({ role: "admin", path: "/admin/accounts?q=nobody", accounts: sixty });
    expect(await screen.findByText("No accounts match your search.")).toBeTruthy();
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
