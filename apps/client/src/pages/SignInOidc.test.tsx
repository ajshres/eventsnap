import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { createOidcSession } from "../auth/session";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";

type FakeUser = { id_token: string; expired: boolean };

const me = {
  user: { id: "u1", email: "client@eventsnap.local", displayName: "Client", role: "client" },
  tenant: { id: "t1", type: "personal", plan: "free" },
  entitlements: {
    maxEvents: 1, photosPerGuest: 10, videosPerGuest: 1, photoMaxMb: 10,
    videoMaxMb: 100, eventCapGb: 5, retentionDays: 30, windowDays: 7, liveWallMax: 50,
  },
  flags: { bypassCompression: false },
  eventsUsed: 0,
};

function setup(opts: { path: string; callbackFails?: boolean; meStatus?: number; signedIn?: boolean }) {
  let user: FakeUser | null = opts.signedIn ? { id_token: "idt-1", expired: false } : null;
  const loaded = new Set<(u: FakeUser) => void>();
  const unloaded = new Set<() => void>();
  const um = {
    signinRedirect: vi.fn(async () => {}),
    signinRedirectCallback: vi.fn(async () => {
      if (opts.callbackFails) throw new Error("bad state");
      user = { id_token: "idt-1", expired: false };
      loaded.forEach((fn) => fn(user!));
      return user;
    }),
    getUser: vi.fn(async () => user),
    removeUser: vi.fn(async () => {
      user = null;
      unloaded.forEach((fn) => fn());
    }),
    signoutRedirect: vi.fn(async () => {}),
    events: {
      addUserLoaded: (fn: (u: FakeUser) => void) => void loaded.add(fn),
      addUserUnloaded: (fn: () => void) => void unloaded.add(fn),
    },
  };
  const requests: Request[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    requests.push(req);
    const path = new URL(req.url, "http://localhost").pathname;
    const json = (body: unknown, status = 200) =>
      new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
    if (path === "/api/me") {
      return opts.meStatus === 403
        ? json({ code: "email_required", message: "no email" }, 403)
        : json(me);
    }
    return json([]);
  }) as typeof fetch;
  const session = createOidcSession(um as never);
  render(
    <AppProviders
      session={session}
      apiClient={makeApiClient(session.getToken, fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={createI18n("en")}
    >
      <RouterProvider router={createAppRouter({ devSignIn: false, initialEntries: [opts.path] })} />
    </AppProviders>,
  );
  return { um, requests };
}

describe("sign-in page with providers", () => {
  it("shows enabled Continue with Google, Facebook and Outlook buttons", async () => {
    setup({ path: "/sign-in" });
    for (const name of ["Continue with Google", "Continue with Facebook", "Continue with Outlook"]) {
      expect(await screen.findByRole("button", { name })).toBeEnabled();
    }
  });

  it("Continue with Outlook starts the redirect with identity_provider Outlook", async () => {
    const { um } = setup({ path: "/sign-in" });
    await userEvent.click(await screen.findByRole("button", { name: "Continue with Outlook" }));
    expect(um.signinRedirect).toHaveBeenCalledWith(
      expect.objectContaining({ extraQueryParams: { identity_provider: "Outlook" } }),
    );
  });
});

describe("/auth/callback", () => {
  it("finishes the sign-in and lands on the dashboard", async () => {
    const { um } = setup({ path: "/auth/callback?code=abc&state=xyz" });
    expect((await screen.findAllByText("client@eventsnap.local")).length).toBeGreaterThan(0);
    expect(um.signinRedirectCallback).toHaveBeenCalled();
  });

  it("shows an error with a link back to sign in when the callback fails", async () => {
    setup({ path: "/auth/callback?code=abc&state=bad", callbackFails: true });
    const link = await screen.findByRole("link", { name: "Back to sign in" });
    await userEvent.click(link);
    expect(await screen.findByRole("button", { name: "Continue with Google" })).toBeTruthy();
  });
});

describe("signed-in API calls", () => {
  it("send the ID token as the bearer", async () => {
    const { requests } = setup({ path: "/", signedIn: true });
    await screen.findAllByText("client@eventsnap.local");
    const req = requests.find((r) => new URL(r.url, "http://localhost").pathname === "/api/me");
    expect(req?.headers.get("Authorization")).toBe("Bearer idt-1");
  });

  it("signs out and explains when /api/me answers email_required", async () => {
    const { um } = setup({ path: "/", signedIn: true, meStatus: 403 });
    expect(
      await screen.findByText("Your Facebook account has no email. Continue with Google or Outlook instead."),
    ).toBeTruthy();
    expect(um.removeUser).toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Continue with Google" })).toBeTruthy();
  });
});
