import { afterEach, describe, expect, it, vi } from "vitest";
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
const NAME = "Aarav and Mina's Wedding";
const OLD_URL = "http://localhost/g/k7m2q9xd";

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

const meBody = {
  user: { id: "u1", email: "client@eventsnap.local", displayName: "Client", role: "client" },
  tenant: { id: "t1", type: "personal", plan: "free" },
  entitlements: {
    maxEvents: 2,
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
  eventsUsed: 1,
};

function eventBody(over: Record<string, unknown> = {}) {
  return {
    id: "e1",
    slug: "k7m2q9xd",
    name: NAME,
    type: "wedding",
    eventDate: "2027-02-14",
    welcomeMessage: "",
    accentColor: "#0E6B5E",
    pinSet: false,
    windowStart: "2027-02-07T12:00:00Z",
    windowEnd: "2027-03-16T12:00:00Z",
    expiresAt: "2027-05-15T12:00:00Z",
    status: "open",
    guestGalleryVisible: false,
    uploadCount: 449,
    photoCount: 412,
    videoCount: 37,
    guestCount: 23,
    storageBytes: 2040109466, // 1.9 GB
    guestUrl: OLD_URL,
    ...over,
  };
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });


function setup() {
  const storage = fakeStorage({ [TOKEN_KEY]: "dev-client" });
  const fakeFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const req = new Request(input, init);
    const path = new URL(req.url, "http://localhost").pathname;
    if (path === "/api/me") return json(meBody);
    if (path === "/api/events/e1" && req.method === "GET") return json(eventBody());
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
      <RouterProvider router={createAppRouter({ devSignIn: true, initialEntries: ["/events/e1/print"] })} />
    </AppProviders>,
  );
}

const layout = (name: RegExp) => screen.findByRole("radio", { name });

const setLocale = (lang: string) => vi.spyOn(window.navigator, "language", "get").mockReturnValue(lang);
const paperOf = () => document.querySelector("[data-paper]")?.getAttribute("data-paper");

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("PrintQrPage (C5)", () => {
  it("shows the event name, the Layout picker with Table cards, 4 per sheet checked, and the four-card sheet preview", async () => {
    setup();
    await screen.findByText(NAME);
    const group = screen.getByRole("radiogroup", { name: "Layout" });
    expect(within(group).getAllByRole("radio")).toHaveLength(4);
    const text = group.textContent ?? "";
    const at = ["Table card", "Table cards, 4 per sheet", "Welcome sign", "Stickers"].map((n) => text.indexOf(n));
    expect(at.every((i) => i >= 0)).toBe(true);
    expect([...at].sort((a, b) => a - b)).toEqual(at);
    expect(await layout(/^Table cards, 4 per sheet/)).toHaveProperty("checked", true);
    expect(screen.getByRole("radio", { name: /^Table card(?!s)/ })).toHaveProperty("checked", false);
    expect(screen.getByRole("radio", { name: /^Welcome sign/ })).toHaveProperty("checked", false);
    expect(screen.getByRole("radio", { name: /^Stickers/ })).toHaveProperty("checked", false);
    expect(document.querySelectorAll("[data-print-sheet]")).toHaveLength(1);
    expect(screen.getAllByRole("img")).toHaveLength(4);
  });

  it("describes each layout with a hint that matches its paper choices", async () => {
    setup();
    await screen.findByText(NAME);
    const hints: [RegExp, string][] = [
      [/^Table cards, 4 per sheet/, "Cut into four cards"],
      [/^Table card(?!s)/, "One card, A6 to A5 or on office paper"],
      [/^Welcome sign/, "A4, Letter or poster size"],
      [/^Stickers/, "5 x 5 cm sheet"],
    ];
    for (const [name, hint] of hints) {
      expect(await layout(name)).toHaveAccessibleDescription(hint);
    }
  });

  it("shows the print sheet inside a region named Preview", async () => {
    vi.stubGlobal(
      "ResizeObserver",
      class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    );
    setup();
    await screen.findByText(NAME);
    const region = screen.getByRole("region", { name: "Preview" });
    expect(region.querySelector("[data-print-sheet]")).not.toBeNull();
  });

  it("switches the preview when another layout is chosen", async () => {
    setup();
    await userEvent.click(await layout(/^Stickers/));
    expect(screen.getByRole("radio", { name: /^Stickers/ })).toHaveProperty("checked", true);
    expect(screen.getAllByRole("img")).toHaveLength(20);
    await userEvent.click(screen.getByRole("radio", { name: /^Welcome sign/ }));
    expect(screen.getAllByRole("img")).toHaveLength(1);
  });

  it("shows a single card with one QR image when Table card is chosen", async () => {
    setup();
    await userEvent.click(await layout(/^Table card(?!s)/));
    expect(screen.getByRole("radio", { name: /^Table card(?!s)/ })).toHaveProperty("checked", true);
    expect(screen.getAllByRole("img")).toHaveLength(1);
    expect(screen.getByText("Scan to share your photos and videos")).toBeTruthy();
    expect(screen.getByText("localhost/g/k7m2q9xd")).toBeTruthy();
  });

  it("prints the page when Print is pressed", async () => {
    const print = vi.fn();
    vi.stubGlobal("print", print);
    setup();
    await screen.findByText(NAME);
    await userEvent.click(screen.getByRole("button", { name: "Print" }));
    expect(print).toHaveBeenCalledTimes(1);
  });

  it("offers a Test link to the guest page that opens in a new tab", async () => {
    setup();
    await screen.findByText(NAME);
    const link = screen.getByRole("link", { name: /Test link/ });
    expect(link.getAttribute("href")).toBe(OLD_URL);
    expect(link.getAttribute("target")).toBe("_blank");
  });

  it("shows the size tip (QR-5)", async () => {
    setup();
    await screen.findByText(NAME);
    expect(screen.getByText(/about 1 cm of code per 10 cm of scan distance/)).toBeTruthy();
  });

  describe("Paper size", () => {
    const paperGroup = () => screen.getByRole("radiogroup", { name: "Paper size" });

    it.each([
      [/^Table card(?!s)/, [/^A6/, /^4 × 6 in/, /^5 × 7 in/, /^A5/, /^A4/, /^Letter/]],
      [/^Table cards, 4 per sheet/, [/^A4/, /^Letter/]],
      [/^Welcome sign/, [/^A4/, /^Letter/, /^A3/, /^Tabloid/]],
      [/^Stickers/, [/^A4/, /^Letter/]],
    ])("offers that layout's papers in order for %s", async (name, papers) => {
      setLocale("en-GB");
      setup();
      await userEvent.click(await layout(name));
      const radios = within(paperGroup()).getAllByRole("radio");
      expect(radios).toHaveLength(papers.length);
      papers.forEach((re, i) => expect(radios[i].getAttribute("aria-label") ?? radios[i].closest("label")?.textContent ?? "").toMatch(re));
    });

    it.each([
      ["en-US", /^Table card(?!s)/, /^4 × 6 in/, "4x6"],
      ["en-US", /^Table cards, 4 per sheet/, /^Letter/, "letter"],
      ["en-US", /^Welcome sign/, /^Letter/, "letter"],
      ["en-US", /^Stickers/, /^Letter/, "letter"],
      ["en-GB", /^Table card(?!s)/, /^A6/, "a6"],
      ["en-GB", /^Table cards, 4 per sheet/, /^A4/, "a4"],
      ["en-GB", /^Welcome sign/, /^A4/, "a4"],
      ["en-GB", /^Stickers/, /^A4/, "a4"],
    ])("defaults by browser locale %s for %s", async (lang, name, checked, paper) => {
      setLocale(lang);
      setup();
      await userEvent.click(await layout(name));
      expect(within(paperGroup()).getByRole("radio", { name: checked })).toHaveProperty("checked", true);
      expect(paperOf()).toBe(paper);
    });

    it("defaults ne-NP to A4 on the sheet", async () => {
      setLocale("ne-NP");
      setup();
      await screen.findByText(NAME);
      expect(within(paperGroup()).getByRole("radio", { name: /^A4/ })).toHaveProperty("checked", true);
      expect(paperOf()).toBe("a4");
    });

    it("updates the sheet when the other paper is chosen", async () => {
      setLocale("en-US");
      setup();
      await screen.findByText(NAME);
      await userEvent.click(screen.getByRole("radio", { name: /^A4/ }));
      expect(screen.getByRole("radio", { name: /^A4/ })).toHaveProperty("checked", true);
      expect(paperOf()).toBe("a4");
      await userEvent.click(screen.getByRole("radio", { name: /^Letter/ }));
      expect(paperOf()).toBe("letter");
    });

    it("puts the single card on the chosen paper", async () => {
      setLocale("en-GB");
      setup();
      await userEvent.click(await layout(/^Table card(?!s)/));
      await userEvent.click(within(paperGroup()).getByRole("radio", { name: /^5 × 7 in/ }));
      expect(paperOf()).toBe("5x7");
    });

    it("resets to the new layout's default when it does not offer the chosen paper", async () => {
      setLocale("en-GB");
      setup();
      await userEvent.click(await layout(/^Welcome sign/));
      await userEvent.click(within(paperGroup()).getByRole("radio", { name: /^A3/ }));
      expect(paperOf()).toBe("a3");
      await userEvent.click(screen.getByRole("radio", { name: /^Stickers/ }));
      expect(within(paperGroup()).getByRole("radio", { name: /^A4/ })).toHaveProperty("checked", true);
      expect(paperOf()).toBe("a4");
    });

    it("keeps the paper when the new layout offers it", async () => {
      setLocale("en-US");
      setup();
      await screen.findByText(NAME);
      expect(paperOf()).toBe("letter");
      await userEvent.click(screen.getByRole("radio", { name: /^Welcome sign/ }));
      expect(within(paperGroup()).getByRole("radio", { name: /^Letter/ })).toHaveProperty("checked", true);
      expect(paperOf()).toBe("letter");
    });

    it("keeps A4 when switching from the single card to the sign", async () => {
      setLocale("en-GB");
      setup();
      await userEvent.click(await layout(/^Table card(?!s)/));
      await userEvent.click(within(paperGroup()).getByRole("radio", { name: /^A4/ }));
      expect(paperOf()).toBe("a4");
      await userEvent.click(screen.getByRole("radio", { name: /^Welcome sign/ }));
      expect(within(paperGroup()).getByRole("radio", { name: /^A4/ })).toHaveProperty("checked", true);
      expect(paperOf()).toBe("a4");
    });
  });
});
