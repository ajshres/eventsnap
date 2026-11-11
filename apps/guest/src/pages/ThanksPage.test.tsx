import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { getDeviceToken } from "../device";
import { makeApiClient } from "../api/client";
import { AppProviders } from "../app/AppProviders";
import { createAppRouter } from "../app/routes";
import { UploadQueueProvider } from "../api/queueAdapter";
import type { QueueItem } from "../api/uploadQueue";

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

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

const publicEvent = {
  slug: "asha-wedding",
  name: "Asha and Ravi's Wedding",
  type: "wedding",
  eventDate: "2026-12-12",
  welcomeMessage: "Hi",
  accentColor: "#C2410C",
  status: "open",
  pinRequired: false,
  compression: "standard",
  limits: { photosPerGuest: 20, videosPerGuest: 5, photoMaxMb: 15, videoMaxMb: 50 },
};

const item = (id: string, status: QueueItem["status"]): QueueItem => ({
  id,
  name: `${id}.jpg`,
  kind: "photo",
  size: 10,
  contentType: "image/jpeg",
  status,
  progress: status === "done" ? 1 : 0,
  attempts: 0,
});

function setup(opts: { photosLeft?: number; videosLeft?: number; items?: QueueItem[] } = {}) {
  const items = opts.items ?? [];
  const queue = {
    allowance: null,
    add: async () => {},
    retry: () => {},
    remove: () => {},
    restore: async () => {},
    subscribe: () => () => {},
    items: () => items,
  };
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = new URL(new Request(input, init).url, "http://localhost").pathname;
    if (path.endsWith("/session"))
      return json({ allowance: { photosLeft: opts.photosLeft ?? 8, videosLeft: opts.videosLeft ?? 3 } });
    return json(publicEvent);
  }) as typeof fetch;
  const i18n = createI18n("en");
  const router = createAppRouter({ initialEntries: ["/e/asha-wedding/thanks"] });
  render(
    <AppProviders
      apiClient={makeApiClient(() => getDeviceToken(fakeStorage()), fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <UploadQueueProvider queue={queue as never}>
        <RouterProvider router={router} />
      </UploadQueueProvider>
    </AppProviders>,
  );
  return { i18n, router };
}

describe("guest thank-you page (G5, G6)", () => {
  it("shows the thank-you heading and how many files were sent (done items only)", async () => {
    const { i18n } = setup({ items: [item("a", "done"), item("b", "done"), item("c", "queued"), item("d", "failed")] });
    expect(await screen.findByRole("heading", { name: i18n.t("thanks.title") })).toBeTruthy();
    expect(await screen.findByText(i18n.t("thanks.sent", { count: 2 }))).toBeTruthy();
  });

  it("offers Upload more while photos are left and goes back to the upload page", async () => {
    const { i18n, router } = setup({ photosLeft: 8, videosLeft: 3, items: [item("a", "done")] });
    await userEvent.click(await screen.findByRole("button", { name: i18n.t("thanks.uploadMore") }));
    expect(router.state.location.pathname).toBe("/e/asha-wedding/upload");
  });

  it("shows the limit screen and no Upload more when nothing is left", async () => {
    const { i18n } = setup({ photosLeft: 0, videosLeft: 0, items: [item("a", "done")] });
    expect(await screen.findByRole("heading", { name: i18n.t("limit.title", { count: 20 }) })).toBeTruthy();
    expect(screen.queryByRole("button", { name: i18n.t("thanks.uploadMore") })).toBeNull();
  });
});
