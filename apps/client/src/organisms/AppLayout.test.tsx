import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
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

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

const meBody = {
  user: { id: "u1", email: "client@eventsnap.local", displayName: "Client", role: "client" },
  tenant: { id: "t1", type: "personal", plan: "free" },
  entitlements: {
    maxEvents: 5,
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

function setup() {
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-client" });
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(new Request(input, init).url, "http://localhost").pathname;
    if (path === "/api/me") return json(meBody);
    if (path === "/api/events") return json([]);
    return json({ code: "not_found", message: "no" }, 404);
  }) as typeof fetch;
  const session = createSession(storage);
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={createI18n("en")}
    >
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/"] })} />
    </AppProviders>,
  );
}

describe("AppLayout", () => {
  it("shows the EventSnap wordmark in the header as a link to the root page", async () => {
    setup();
    const brand = await screen.findByRole("link", { name: "EventSnap" });
    expect(brand.getAttribute("href")).toBe("/");
  });
});
