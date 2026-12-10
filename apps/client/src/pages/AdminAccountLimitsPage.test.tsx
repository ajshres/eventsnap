import { describe, expect, it, vi } from "vitest";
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

type Ent = {
  maxEvents: number;
  photosPerGuest: number;
  videosPerGuest: number;
  photoMaxMb: number;
  videoMaxMb: number;
  eventCapGb: number;
  retentionDays: number;
  windowDays: number;
  liveWallMax: number;
};

const FREE: Ent = {
  maxEvents: 2,
  photosPerGuest: 20,
  videosPerGuest: 5,
  photoMaxMb: 15,
  videoMaxMb: 50,
  eventCapGb: 5,
  retentionDays: 90,
  windowDays: 7,
  liveWallMax: 50,
};
const PRO: Ent = {
  maxEvents: 10,
  photosPerGuest: 40,
  videosPerGuest: 10,
  photoMaxMb: 25,
  videoMaxMb: 200,
  eventCapGb: 50,
  retentionDays: 180,
  windowDays: 14,
  liveWallMax: 200,
};
const PREMIUM: Ent = {
  maxEvents: 0,
  photosPerGuest: 100,
  videosPerGuest: 30,
  photoMaxMb: 50,
  videoMaxMb: 1000,
  eventCapGb: 200,
  retentionDays: 365,
  windowDays: 30,
  liveWallMax: 0,
};
const CUSTOM: Ent = {
  maxEvents: 3,
  photosPerGuest: 77,
  videosPerGuest: 8,
  photoMaxMb: 33,
  videoMaxMb: 88,
  eventCapGb: 12,
  retentionDays: 120,
  windowDays: 9,
  liveWallMax: 60,
};

// The nine fields, in the labels pinned for this page.
const FIELDS: [keyof Ent, string][] = [
  ["maxEvents", "Events per account"],
  ["photosPerGuest", "Photos per guest per event"],
  ["videosPerGuest", "Videos per guest per event"],
  ["photoMaxMb", "Photo size (MB)"],
  ["videoMaxMb", "Video size (MB)"],
  ["eventCapGb", "Storage per event (GB)"],
  ["retentionDays", "Retention (days)"],
  ["windowDays", "Upload window (days)"],
  ["liveWallMax", "Live wall photos"],
];

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(opts: { patchStatus?: number; initialPath?: string } = {}) {
  const tenants = [
    { id: "t-a", ownerEmail: "a@b.c", plan: "free", entitlements: FREE, eventsUsed: 1 },
    { id: "t-z", ownerEmail: "z@y.x", plan: "custom", entitlements: CUSTOM, eventsUsed: 4 },
  ];
  // An account that the list's first page does not contain (it would be on page 3).
  const farTenant = { id: "t-far", ownerEmail: "far@away.io", plan: "free", entitlements: FREE, eventsUsed: 0 };
  const patches: { path: string; body: unknown }[] = [];
  const requested: string[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const url = new URL(req.url, "http://localhost");
    const path = url.pathname;
    requested.push(path + url.search);
    if (path === "/api/me")
      return json({
        user: { id: "u1", email: "me@eventsnap.local", displayName: "Me", role: "admin" },
        tenant: { id: "t1", type: "personal", plan: "free" },
        entitlements: FREE,
        flags: { bypassCompression: false },
        eventsUsed: 0,
      });
    if (path === "/api/events") return json([]);
    if (path === "/api/admin/plans")
      return json([
        { id: "free", entitlements: FREE },
        { id: "pro", entitlements: PRO },
        { id: "premium", entitlements: PREMIUM },
      ]);
    if (path === "/api/admin/tenants")
      return json({ items: tenants, total: tenants.length, page: 1, pageSize: 25 });
    const one = path.match(/^\/api\/admin\/tenants\/([^/]+)$/);
    if (one && req.method === "GET") {
      const found = [...tenants, farTenant].find((x) => x.id === one[1]);
      return found ? json(found) : json({ code: "not_found", message: "no" }, 404);
    }
    const m = path.match(/^\/api\/admin\/tenants\/([^/]+)\/entitlements$/);
    if (m && req.method === "PATCH") {
      const body = (await req.json()) as { plan: string; entitlements?: Ent };
      patches.push({ path, body });
      if (opts.patchStatus === 400)
        return json({ code: "invalid_request", message: "events must be between 0 and 1000" }, 400);
      const tenant = tenants.find((x) => x.id === m[1])!;
      tenant.plan = body.plan;
      tenant.entitlements = body.entitlements ?? { pro: PRO, premium: PREMIUM, free: FREE }[body.plan]!;
      return json(tenant);
    }
    return json({ code: "not_found", message: "no" }, 404);
  }) as typeof fetch;
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-admin" });
  const session = createSession(storage);
  const i18n = createI18n("en");
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider
        router={createAppRouter({ devSignIn: true, initialEntries: [opts.initialPath ?? "/admin/accounts"] })}
      />
    </AppProviders>,
  );
  return { patches, requested };
}

async function openAccount(email: string) {
  await userEvent.click(await screen.findByRole("link", { name: email }));
  await screen.findByRole("heading", { level: 1, name: email });
}

const field = (label: string) => screen.getByRole("spinbutton", { name: label }) as HTMLInputElement;

async function setField(label: string, value: string) {
  const input = field(label);
  await userEvent.clear(input);
  await userEvent.type(input, value);
}

function expectValues(values: Ent) {
  for (const [key, label] of FIELDS) expect(field(label).value).toBe(String(values[key]));
}

describe("AdminAccountLimitsPage (FR-C11, ADR 0018)", () => {
  it("shows the account's email, a Plan radio group with its current plan checked, and its nine values", async () => {
    setup();
    await openAccount("z@y.x");
    const group = screen.getByRole("radiogroup", { name: "Plan" });
    for (const name of ["Free", "Pro", "Premium", "Custom"]) {
      expect(within(group).getByRole("radio", { name })).toBeTruthy();
    }
    expect((within(group).getByRole("radio", { name: "Custom" }) as HTMLInputElement).checked).toBe(true);
    expect((within(group).getByRole("radio", { name: "Free" }) as HTMLInputElement).checked).toBe(false);
    expectValues(CUSTOM);
  });

  it("fills the nine fields with the Pro preset from /api/admin/plans when Pro is chosen", async () => {
    setup();
    await openAccount("a@b.c");
    await userEvent.click(screen.getByRole("radio", { name: "Pro" }));
    expectValues(PRO);
    expect((screen.getByRole("radio", { name: "Pro" }) as HTMLInputElement).checked).toBe(true);
  });

  it("switches the plan to Custom when any field is edited after choosing a preset", async () => {
    setup();
    await openAccount("a@b.c");
    await userEvent.click(screen.getByRole("radio", { name: "Pro" }));
    await setField("Photos per guest per event", "45");
    expect((screen.getByRole("radio", { name: "Custom" }) as HTMLInputElement).checked).toBe(true);
    expect((screen.getByRole("radio", { name: "Pro" }) as HTMLInputElement).checked).toBe(false);
  });

  it("saves a preset as exactly {plan: 'pro'} and returns to the list", async () => {
    const { patches } = setup();
    await openAccount("a@b.c");
    await userEvent.click(screen.getByRole("radio", { name: "Pro" }));
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await screen.findByRole("table", { name: "Accounts" });
    expect(patches).toEqual([{ path: "/api/admin/tenants/t-a/entitlements", body: { plan: "pro" } }]);
    const row = within((await screen.findByRole("link", { name: "a@b.c" })).closest("tr") as HTMLElement);
    expect(row.getByText("Pro")).toBeTruthy();
  });

  it("saves Custom with all nine values and the list shows the new value", async () => {
    const { patches } = setup();
    await openAccount("z@y.x");
    await setField("Photos per guest per event", "99");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await screen.findByRole("table", { name: "Accounts" });
    expect(patches).toEqual([
      {
        path: "/api/admin/tenants/t-z/entitlements",
        body: { plan: "custom", entitlements: { ...CUSTOM, photosPerGuest: 99 } },
      },
    ]);
    const row = within((await screen.findByRole("link", { name: "z@y.x" })).closest("tr") as HTMLElement);
    expect(row.getByText("99")).toBeTruthy();
  });

  it("shows a range error on an out-of-range field and sends nothing", async () => {
    const { patches } = setup();
    await openAccount("z@y.x");
    await setField("Photos per guest per event", "0");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByText("Enter a number from 1 to 1000")).toBeTruthy();
    expect(field("Photos per guest per event").getAttribute("aria-invalid")).toBe("true");
    expect(patches).toEqual([]);
    expect(screen.queryByRole("table", { name: "Accounts" })).toBeNull();
  });

  it("shows the server's 400 message in an alert and stays on the page", async () => {
    setup({ patchStatus: 400 });
    await openAccount("z@y.x");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("events must be between 0 and 1000");
    expect(screen.getByRole("heading", { level: 1, name: "z@y.x" })).toBeTruthy();
    expect(screen.queryByRole("table", { name: "Accounts" })).toBeNull();
  });

  it("opens an account that is not on the list's first page, loading it by its own id and never requesting the list", async () => {
    const { requested } = setup({ initialPath: "/admin/accounts/t-far" });
    expect(await screen.findByRole("heading", { level: 1, name: "far@away.io" })).toBeTruthy();
    expect((screen.getByRole("radio", { name: "Free" }) as HTMLInputElement).checked).toBe(true);
    expectValues(FREE);
    expect(requested).toContain("/api/admin/tenants/t-far");
    expect(requested.filter((r) => r.startsWith("/api/admin/tenants?"))).toEqual([]);
  });

  it("renders nothing for an unknown account (404)", async () => {
    const { requested } = setup({ initialPath: "/admin/accounts/t-nope" });
    await vi.waitFor(() => expect(requested).toContain("/api/admin/tenants/t-nope"));
    await vi.waitFor(() => expect(requested).toContain("/api/admin/plans"));
    expect(screen.queryByRole("heading", { level: 1 })).toBeNull();
    expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
  });
});
