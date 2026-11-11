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
  pinRequired: true,
  compression: "standard",
  limits: { photosPerGuest: 10, videosPerGuest: 1, photoMaxMb: 10, videoMaxMb: 100 },
  ...over,
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function setup(opts: { start?: string; event?: Record<string, unknown>; sessionError?: { status: number; code: string; attemptsLeft?: number } } = {}) {
  const storage = fakeStorage();
  const requests: Request[] = [];
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    requests.push(req);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path.endsWith("/session")) {
      if (opts.sessionError) return json({ code: opts.sessionError.code, message: "no", ...(opts.sessionError.attemptsLeft === undefined ? {} : { attemptsLeft: opts.sessionError.attemptsLeft }) }, opts.sessionError.status);
      return json({ allowance: { photosLeft: 10, videosLeft: 1 } });
    }
    return json(publicEvent(opts.event));
  }) as typeof fetch;
  const i18n = createI18n("en");
  render(
    <AppProviders
      apiClient={makeApiClient(() => getDeviceToken(storage), fakeFetch)}
      queryClient={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      i18n={i18n}
    >
      <RouterProvider router={createAppRouter({ initialEntries: [opts.start ?? "/e/asha-wedding/pin"] })} />
    </AppProviders>,
  );
  return { requests, i18n };
}

const pathOf = (r: Request) => new URL(r.url, "http://localhost").pathname;
const sessionPost = (requests: Request[]) =>
  requests.find((r) => r.method === "POST" && pathOf(r) === "/api/public/events/asha-wedding/session");

describe("guest PIN page (G2)", () => {
  it("shows the title, a password PIN field and a Continue button disabled while empty", async () => {
    const { i18n } = setup();
    expect(await screen.findByRole("heading", { name: i18n.t("pin.title") })).toBeTruthy();
    const field = screen.getByLabelText(i18n.t("pin.label")) as HTMLInputElement;
    expect(field.type).toBe("password");
    const button = screen.getByRole("button", { name: i18n.t("pin.continue") }) as HTMLButtonElement;
    expect(button.disabled).toBe(true);
  });

  it("strips non-digits as typed and enables Continue at four digits", async () => {
    const { i18n } = setup();
    const field = (await screen.findByLabelText(i18n.t("pin.label"))) as HTMLInputElement;
    const button = screen.getByRole("button", { name: i18n.t("pin.continue") }) as HTMLButtonElement;
    await userEvent.type(field, "12a3");
    expect(field.value).toBe("123");
    expect(button.disabled).toBe(true);
    await userEvent.type(field, "4");
    expect(field.value).toBe("1234");
    expect(button.disabled).toBe(false);
  });

  it("posts the PIN to the session endpoint and shows the upload page", async () => {
    const { requests, i18n } = setup();
    await userEvent.type(await screen.findByLabelText(i18n.t("pin.label")), "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    expect(await screen.findByRole("heading", { name: i18n.t("upload.title") })).toBeTruthy();
    expect(await sessionPost(requests)!.clone().json()).toEqual({ pin: "1234" });
  });

  it("carries the name typed on the landing page into the session request", async () => {
    const { requests, i18n } = setup({ start: "/e/asha-wedding" });
    await userEvent.type(await screen.findByLabelText("Your name (optional)"), "Asha");
    await userEvent.click(screen.getByRole("button", { name: "Start" }));
    await userEvent.type(await screen.findByLabelText(i18n.t("pin.label")), "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    expect(await screen.findByRole("heading", { name: i18n.t("upload.title") })).toBeTruthy();
    expect(await sessionPost(requests)!.clone().json()).toEqual({ pin: "1234", displayName: "Asha" });
  });

  it("shows the wrong-PIN message and clears the field on pin_invalid", async () => {
    const { i18n } = setup({ sessionError: { status: 422, code: "pin_invalid" } });
    const field = (await screen.findByLabelText(i18n.t("pin.label"))) as HTMLInputElement;
    await userEvent.type(field, "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    expect(await screen.findByText(i18n.t("pin.wrong"))).toBeTruthy();
    expect(field.value).toBe("");
  });

  it("shows how many tries are left when pin_invalid carries attemptsLeft", async () => {
    const { i18n } = setup({ sessionError: { status: 422, code: "pin_invalid", attemptsLeft: 3 } });
    await userEvent.type(await screen.findByLabelText(i18n.t("pin.label")), "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    expect(await screen.findByText(i18n.t("pin.triesLeft", { count: 3 }))).toBeTruthy();
  });

  it("shows only the wrong-PIN message when pin_invalid has no attemptsLeft", async () => {
    const { i18n } = setup({ sessionError: { status: 422, code: "pin_invalid" } });
    await userEvent.type(await screen.findByLabelText(i18n.t("pin.label")), "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    expect(await screen.findByText(i18n.t("pin.wrong"))).toBeTruthy();
    expect(screen.queryByText(i18n.t("pin.triesLeft", { count: 3 }))).toBeNull();
    expect(screen.queryByText(/tries? left/i)).toBeNull();
  });

  it("shows the locked message and disables the field and Continue on pin_locked", async () => {
    const { i18n } = setup({ sessionError: { status: 423, code: "pin_locked" } });
    const field = (await screen.findByLabelText(i18n.t("pin.label"))) as HTMLInputElement;
    await userEvent.type(field, "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    expect(await screen.findByText(i18n.t("pin.locked"))).toBeTruthy();
    expect(field.disabled).toBe(true);
    expect((screen.getByRole("button", { name: i18n.t("pin.continue") }) as HTMLButtonElement).disabled).toBe(true);
  });

  it("shows the landing page instead when the event needs no PIN", async () => {
    setup({ event: { pinRequired: false } });
    expect(await screen.findByRole("button", { name: "Start" })).toBeTruthy();
  });

  it("never puts the PIN in a request URL", async () => {
    const { requests, i18n } = setup();
    await userEvent.type(await screen.findByLabelText(i18n.t("pin.label")), "1234");
    await userEvent.click(screen.getByRole("button", { name: i18n.t("pin.continue") }));
    await screen.findByRole("heading", { name: i18n.t("upload.title") });
    expect(requests.length).toBeGreaterThan(0);
    for (const r of requests) expect(r.url).not.toContain("1234");
  });
});
