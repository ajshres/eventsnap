import { describe, expect, it } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { createSession } from "../auth/session";
import { makeApiClient } from "../api/client";
import { AppProviders } from "./AppProviders";
import { createAppRouter } from "./routes";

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

const me = {
  user: { id: "u1", email: "client@eventsnap.local", displayName: "Client", role: "client" },
  tenant: { id: "t1", type: "personal", plan: "free" },
  entitlements: {
    maxEvents: 1,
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
  eventsUsed: 0,
};

function setup(opts: { devSignIn?: boolean; stored?: string; unauthenticated?: boolean; path?: string }) {
  const storage = fakeStorage(opts.stored ? { [TOKEN_KEY]: opts.stored } : {});
  const requests: Request[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    requests.push(req);
    if (opts.unauthenticated) {
      return new Response(JSON.stringify({ code: "unauthenticated", message: "no" }), {
        status: 401,
        headers: { "Content-Type": "application/json" },
      });
    }
    if (new URL(req.url, "http://localhost").pathname === "/api/events") {
      return new Response(JSON.stringify([]), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }
    return new Response(JSON.stringify(me), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    });
  }) as typeof fetch;
  const session = createSession(storage);
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={createI18n("en")}
    >
      <RouterProvider
        router={createAppRouter({
          devSignIn: opts.devSignIn ?? true,
          initialEntries: [opts.path ?? "/"],
        })}
      />
    </AppProviders>,
  );
  return { storage, requests };
}

describe("client app sign-in", () => {
  it("sends a signed-out visitor at / to the sign-in page with dev buttons", async () => {
    setup({});
    expect(await screen.findByRole("button", { name: "Sign in as admin" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Sign in as client" })).toBeTruthy();
  });

  it("signs in as client, shows the dashboard with the email, and sends the bearer token", async () => {
    const { storage, requests } = setup({});
    await userEvent.click(await screen.findByRole("button", { name: "Sign in as client" }));
    expect((await screen.findAllByText("client@eventsnap.local")).length).toBeGreaterThan(0);
    expect(storage.getItem(TOKEN_KEY)).toBe("dev-client");
    const meRequest = requests.find((r) => new URL(r.url, "http://localhost").pathname === "/api/me");
    expect(meRequest?.headers.get("Authorization")).toBe("Bearer dev-client");
  });

  it("stores dev-admin when signing in as admin", async () => {
    const { storage } = setup({});
    await userEvent.click(await screen.findByRole("button", { name: "Sign in as admin" }));
    await waitFor(() => expect(storage.getItem(TOKEN_KEY)).toBe("dev-admin"));
  });

  it("clears the token and shows the sign-in page on Sign out", async () => {
    const { storage } = setup({ stored: "dev-client" });
    await userEvent.click(await screen.findByRole("button", { name: "Sign out" }));
    expect(await screen.findByRole("button", { name: "Sign in as client" })).toBeTruthy();
    expect(storage.getItem(TOKEN_KEY)).toBeNull();
  });

  it("shows the three provider buttons and no dev buttons when devSignIn is false", async () => {
    setup({ devSignIn: false });
    expect(await screen.findByRole("button", { name: /Google/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Facebook/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Continue with Outlook" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Sign in as admin" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Sign in as client" })).toBeNull();
  });

  it("signs out and shows the sign-in page when /api/me answers 401", async () => {
    const { storage } = setup({ stored: "dev-client", unauthenticated: true });
    expect(await screen.findByRole("button", { name: "Sign in as client" })).toBeTruthy();
    expect(storage.getItem(TOKEN_KEY)).toBeNull();
  });
});

describe("client sign-in page landmarks", () => {
  const i18n = createI18n("en");

  it("shows the wordmark, tagline, subline and footnote in the complementary landmark", async () => {
    setup({});
    const brand = within(await screen.findByRole("complementary"));
    for (const key of ["brand.wordmark", "signIn.tagline", "signIn.subline", "signIn.footnote"]) {
      expect(brand.getByText(i18n.t(key))).toBeTruthy();
    }
  });

  it("puts the sign-in heading in the main landmark", async () => {
    setup({});
    const main = within(await screen.findByRole("main"));
    expect(main.getByRole("heading", { level: 1, name: i18n.t("signIn.title") })).toBeTruthy();
  });

  it("has exactly one h1", async () => {
    setup({});
    await screen.findByRole("main");
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
  });
});
