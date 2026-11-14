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
const EMAIL = "client@eventsnap.local";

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

const FREE_ENTITLEMENTS = {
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

function meBody(entitlements: Record<string, number>, plan = "free") {
  return {
    user: { id: "u1", email: EMAIL, displayName: "Client", role: "client" },
    tenant: { id: "t1", type: "personal", plan },
    entitlements,
    flags: { bypassCompression: false },
    eventsUsed: 0,
  };
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(opts: { entitlements?: Record<string, number>; initialPath?: string; plan?: string } = {}) {
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-client" });
  const entitlements = { ...FREE_ENTITLEMENTS, ...opts.entitlements };
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(new Request(input, init).url, "http://localhost").pathname;
    if (path === "/api/me") return json(meBody(entitlements, opts.plan));
    if (path === "/api/events") return json([]);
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
      <RouterProvider
        router={createAppRouter({ devSignIn: true, initialEntries: [opts.initialPath ?? "/"] })}
      />
    </AppProviders>,
  );
  return { t: i18n.t.bind(i18n) };
}

describe("AccountPage (C8)", () => {
  it("opens from the dashboard header link and shows the title and signed-in email", async () => {
    const { t } = setup();
    const link = await screen.findByRole("link", { name: t("nav.account") });
    expect(link.getAttribute("data-variant")).toBe("nav");
    await userEvent.click(link);
    expect(await screen.findByRole("heading", { level: 1, name: t("account.title") })).toBeTruthy();
    // The header already shows the email, so expect at least one more copy on the account page.
    expect(screen.getAllByText(EMAIL).length).toBeGreaterThanOrEqual(2);
  });

  it("shows each free-plan limit next to its label", async () => {
    const { t } = setup({ initialPath: "/account" });
    const eventsLabel = await screen.findByText(t("account.limit.events"));
    expect(within(eventsLabel.parentElement as HTMLElement).getByText("2")).toBeTruthy();
    expect(screen.getByText("20")).toBeTruthy();
    expect(screen.getByText("5")).toBeTruthy();
  });

  it("shows 'Unlimited' for events when the event limit is 0", async () => {
    const { t } = setup({ entitlements: { maxEvents: 0 }, initialPath: "/account" });
    expect(await screen.findByText(t("account.unlimited"))).toBeTruthy();
  });

  it.each([
    ["pro", "Pro"],
    ["premium", "Premium"],
    ["custom", "Custom"],
  ])("names the %s plan '%s'", async (plan, name) => {
    const { t } = setup({ plan, initialPath: "/account" });
    expect(await screen.findByText(`${t("account.plan.label")}: ${name}`)).toBeTruthy();
  });

  it("signs out and shows the sign-in page", async () => {
    const { t } = setup({ initialPath: "/account" });
    expect(await screen.findByRole("heading", { level: 1, name: t("account.title") })).toBeTruthy();
    // The header and the account page both carry a Sign out button; either one signs out.
    const [signOut] = await screen.findAllByRole("button", { name: t("auth.signOut") });
    await userEvent.click(signOut);
    expect(await screen.findByRole("heading", { level: 1, name: t("signIn.title") })).toBeTruthy();
  });
});
