import { describe, expect, it } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { createI18n } from "../i18n";
import { getDeviceToken } from "../device";
import { makeApiClient } from "../api/client";
import { AppProviders } from "./AppProviders";
import { createAppRouter } from "./routes";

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

type Status = "not_open" | "open" | "closed" | "expired" | "replaced" | "disabled";

const publicEvent = (over: Record<string, unknown> = {}) => ({
  slug: "asha-wedding",
  name: "Asha and Ravi's Wedding",
  type: "wedding",
  eventDate: "2026-12-12",
  welcomeMessage: "Share your favourite moments with us!",
  accentColor: "#C2410C",
  status: "open" as Status,
  pinRequired: false,
  compression: "standard",
  limits: { photosPerGuest: 10, videosPerGuest: 1, photoMaxMb: 10, videoMaxMb: 100 },
  ...over,
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(opts: { event?: Record<string, unknown>; notFound?: boolean; lng?: string } = {}) {
  const storage = fakeStorage();
  const requests: Request[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    requests.push(req);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path.endsWith("/session")) return json({ allowance: { photosLeft: 10, videosLeft: 1 } });
    if (opts.notFound) return json({ code: "not_found", message: "no" }, 404);
    return json(publicEvent(opts.event));
  }) as typeof fetch;
  const i18n = createI18n(opts.lng ?? "en");
  render(
    <AppProviders
      apiClient={makeApiClient(() => getDeviceToken(storage), fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={createAppRouter({ initialEntries: ["/e/asha-wedding"] })} />
    </AppProviders>,
  );
  return { storage, requests, i18n };
}

const pathOf = (r: Request) => new URL(r.url, "http://localhost").pathname;

describe("guest landing page (G1)", () => {
  it("shows the event name, welcome message, name field and Start button for an open event", async () => {
    setup();
    expect(await screen.findByRole("heading", { name: "Asha and Ravi's Wedding" })).toBeTruthy();
    expect(screen.getByText("Share your favourite moments with us!")).toBeTruthy();
    expect(screen.getByLabelText("Your name (optional)")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Start" })).toBeTruthy();
  });

  it("sends the stored device token as X-Device-Token on every request", async () => {
    const { storage, requests } = setup();
    await screen.findByRole("heading", { name: "Asha and Ravi's Wedding" });
    const token = storage.getItem("es.guest.device");
    expect(token).toMatch(/^[0-9a-f]{32}$/);
    expect(requests.length).toBeGreaterThan(0);
    for (const r of requests) expect(r.headers.get("X-Device-Token")).toBe(token);
  });

  it("starts a session with the typed name and shows the upload page when no PIN is needed", async () => {
    const { requests, i18n } = setup();
    await userEvent.type(await screen.findByLabelText("Your name (optional)"), "Asha");
    await userEvent.click(screen.getByRole("button", { name: "Start" }));
    expect(await screen.findByRole("heading", { name: i18n.t("upload.title") })).toBeTruthy();
    const post = requests.find((r) => r.method === "POST" && pathOf(r) === "/api/public/events/asha-wedding/session");
    expect(post).toBeTruthy();
    expect(await post!.clone().json()).toEqual({ displayName: "Asha" });
  });

  it("goes to the PIN page without starting a session when a PIN is required", async () => {
    const { requests, i18n } = setup({ event: { pinRequired: true } });
    await userEvent.click(await screen.findByRole("button", { name: "Start" }));
    expect(await screen.findByRole("heading", { name: i18n.t("pin.title") })).toBeTruthy();
    expect(requests.some((r) => pathOf(r).endsWith("/session"))).toBe(false);
  });

  it.each(["not_open", "closed", "expired", "disabled"] as const)(
    "shows the %s notice and no Start button",
    async (status) => {
      const { i18n } = setup({ event: { status } });
      expect(await screen.findByRole("heading", { name: i18n.t(`landing.notice.${status}.title`) })).toBeTruthy();
      expect(screen.queryByRole("button", { name: "Start" })).toBeNull();
    },
  );

  it("shows the not-found message when the event does not exist", async () => {
    const { i18n } = setup({ notFound: true });
    expect(await screen.findByText(i18n.t("landing.notFound"))).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Start" })).toBeNull();
  });

  it("labels the Start button in Nepali when the language is ne", async () => {
    const { i18n } = setup({ lng: "ne" });
    const en = createI18n("en");
    const label = i18n.t("landing.start");
    expect(label).not.toBe(en.t("landing.start"));
    await waitFor(() => expect(screen.getByRole("button", { name: label })).toBeTruthy());
  });

  it("shows the cover photo with the event name in its alt text, and the name stays a level-1 heading", async () => {
    const name = "Asha and Ravi's Wedding";
    const { i18n } = setup({ event: { coverUrl: "https://cdn.example/cover.jpg" } });
    const cover = await screen.findByRole("img", { name: i18n.t("landing.coverAlt", { name }) });
    expect(cover.getAttribute("src")).toBe("https://cdn.example/cover.jpg");
    expect(screen.getByRole("heading", { level: 1, name })).toBeTruthy();
  });

  it("shows no image and the event name as a level-1 heading when the event has no cover", async () => {
    const name = "Asha and Ravi's Wedding";
    setup();
    expect(await screen.findByRole("heading", { level: 1, name })).toBeTruthy();
    expect(screen.queryByRole("img")).toBeNull();
  });
});
