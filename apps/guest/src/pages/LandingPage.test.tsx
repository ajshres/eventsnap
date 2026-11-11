import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { getDeviceToken } from "../device";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";

function fakeStorage(): Storage {
  const data = new Map<string, string>();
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

const publicEvent = (over: Record<string, unknown> = {}) => ({
  slug: "asha-wedding",
  name: "Asha and Ravi's Wedding",
  type: "wedding",
  eventDate: "2026-12-12",
  welcomeMessage: "Share your favourite moments with us!",
  accentColor: "#C2410C",
  status: "open",
  pinRequired: false,
  compression: "standard",
  limits: { photosPerGuest: 10, videosPerGuest: 1, photoMaxMb: 10, videoMaxMb: 100 },
  ...over,
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(event: Record<string, unknown>) {
  const fakeFetch = (async () => json(publicEvent(event))) as typeof fetch;
  const i18n = createI18n("en");
  render(
    <AppProviders
      apiClient={makeApiClient(() => getDeviceToken(fakeStorage()), fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={createAppRouter({ initialEntries: ["/e/asha-wedding"] })} />
    </AppProviders>,
  );
  return { i18n };
}

describe("guest landing page status screens (G7)", () => {
  it.each(["closed", "expired", "disabled", "replaced"] as const)(
    "shows the %s screen title and no join button",
    async (status) => {
      const { i18n } = setup({ status });
      expect(await screen.findByRole("heading", { name: i18n.t(`status.${status}.title`) })).toBeTruthy();
      expect(screen.queryByRole("button", { name: i18n.t("landing.start") })).toBeNull();
    },
  );

  it("shows the formatted opening date when the event is not open yet", async () => {
    const { i18n } = setup({ status: "not_open" });
    expect(await screen.findByRole("heading", { name: i18n.t("status.not_open.title") })).toBeTruthy();
    expect(screen.getByText(i18n.t("status.not_open.body", { date: "December 12, 2026" }))).toBeTruthy();
    expect(screen.queryByRole("button", { name: i18n.t("landing.start") })).toBeNull();
  });
});
