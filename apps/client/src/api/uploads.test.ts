import { createElement, type ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ApiProvider, makeApiClient } from "./client";
import { useEventUploads, useSetUploadHidden, useDeleteUpload, useUploadDownload } from "./uploads";

type Handler = (req: Request) => Response | Promise<Response>;

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json" } });

function upload(id: string, over: Record<string, unknown> = {}) {
  return {
    id,
    kind: "photo",
    contentType: "image/jpeg",
    sizeBytes: 1000,
    createdAt: "2027-02-14T12:00:00Z",
    hidden: false,
    thumbUrl: `https://files.test/${id}-t`,
    url: `https://files.test/${id}`,
    ...over,
  };
}

function setup(handler: Handler) {
  const requests: { method: string; path: string; search: URLSearchParams; body: unknown }[] = [];
  const fetchImpl = (async (input: Request) => {
    const url = new URL(input.url);
    const text = await input.clone().text();
    requests.push({
      method: input.method,
      path: url.pathname,
      search: url.searchParams,
      body: text ? JSON.parse(text) : undefined,
    });
    return handler(input);
  }) as unknown as typeof fetch;
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(
      QueryClientProvider,
      { client: queryClient },
      createElement(ApiProvider, { client: makeApiClient(() => "tok", fetchImpl), children }),
    );
  const count = (method: string, path: string) => requests.filter((r) => r.method === method && r.path === path).length;
  return { requests, wrapper, count, queryClient };
}

const LIST = "/api/events/e1/uploads";

afterEach(() => vi.unstubAllGlobals());

describe("useEventUploads", () => {
  it("loads the first page with no cursor and no kind for 'all'", async () => {
    const { requests, wrapper } = setup(() => json({ items: [upload("u1")] }));
    const { result } = renderHook(() => useEventUploads("e1", "all"), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(requests[0]).toMatchObject({ method: "GET", path: LIST });
    expect(requests[0]!.search.has("cursor")).toBe(false);
    expect(requests[0]!.search.has("kind")).toBe(false);
  });

  it("sends kind when it is photo or video", async () => {
    const { requests, wrapper } = setup(() => json({ items: [] }));
    const { result } = renderHook(() => useEventUploads("e1", "video"), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(requests[0]!.search.get("kind")).toBe("video");
  });

  it("fetchNextPage sends the nextCursor and exposes every page in data.pages", async () => {
    const { requests, wrapper } = setup((req) =>
      new URL(req.url).searchParams.get("cursor") === "c1"
        ? json({ items: [upload("u2")] })
        : json({ items: [upload("u1")], nextCursor: "c1" }),
    );
    const { result } = renderHook(() => useEventUploads("e1", "all"), { wrapper });
    await waitFor(() => expect(result.current.hasNextPage).toBe(true));
    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(2));
    expect(requests[1]!.search.get("cursor")).toBe("c1");
    expect(result.current.data?.pages.map((p) => p.items.map((i) => i.id))).toEqual([["u1"], ["u2"]]);
    expect(result.current.hasNextPage).toBe(false);
  });
});

describe("useSetUploadHidden", () => {
  it("sends PATCH {hidden} and refetches the uploads list", async () => {
    const { requests, wrapper, count } = setup((req) =>
      req.method === "PATCH" ? json(upload("u1", { hidden: true })) : json({ items: [upload("u1")] }),
    );
    const list = renderHook(() => useEventUploads("e1", "all"), { wrapper });
    await waitFor(() => expect(list.result.current.isSuccess).toBe(true));
    const { result } = renderHook(() => useSetUploadHidden("e1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync({ uploadId: "u1", hidden: true });
    });
    const patch = requests.find((r) => r.method === "PATCH")!;
    expect(patch.path).toBe(`${LIST}/u1`);
    expect(patch.body).toEqual({ hidden: true });
    await waitFor(() => expect(count("GET", LIST)).toBe(2));
  });

  it("rejects with the API error code", async () => {
    const { wrapper } = setup(() => json({ code: "not_found", message: "no" }, 404));
    const { result } = renderHook(() => useSetUploadHidden("e1"), { wrapper });
    await expect(result.current.mutateAsync({ uploadId: "u1", hidden: true })).rejects.toMatchObject({
      code: "not_found",
    });
  });
});

describe("useDeleteUpload", () => {
  it("sends DELETE, then refetches the uploads list and the event", async () => {
    const { requests, wrapper, count } = setup((req) => {
      if (req.method === "DELETE") return new Response(null, { status: 204 });
      if (new URL(req.url).pathname === LIST) return json({ items: [upload("u1")] });
      return json({ id: "e1" });
    });
    const list = renderHook(() => useEventUploads("e1", "all"), { wrapper });
    const event = renderHook(
      () => {
        // event query key is shared with useEvent
        return null;
      },
      { wrapper },
    );
    void event;
    await waitFor(() => expect(list.result.current.isSuccess).toBe(true));
    const { useEvent } = await import("./events");
    const ev = renderHook(() => useEvent("e1"), { wrapper });
    await waitFor(() => expect(ev.result.current.isSuccess).toBe(true));

    const { result } = renderHook(() => useDeleteUpload("e1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync("u1");
    });
    expect(requests.find((r) => r.method === "DELETE")!.path).toBe(`${LIST}/u1`);
    await waitFor(() => expect(count("GET", LIST)).toBe(2));
    await waitFor(() => expect(count("GET", "/api/events/e1")).toBe(2));
  });

  it("rejects with the API error code", async () => {
    const { wrapper } = setup(() => json({ code: "not_found", message: "no" }, 404));
    const { result } = renderHook(() => useDeleteUpload("e1"), { wrapper });
    await expect(result.current.mutateAsync("u1")).rejects.toMatchObject({ code: "not_found" });
  });
});

describe("useUploadDownload", () => {
  const SIGNED = "https://files.test/u1?sig=SECRET";

  function stubLocation() {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...globalThis.location, origin: globalThis.location.origin, assign });
    return assign;
  }

  it("calls the download endpoint, then navigates the browser to the returned url", async () => {
    const assign = stubLocation();
    const { requests, wrapper } = setup(() => json({ url: SIGNED }));
    const { result } = renderHook(() => useUploadDownload("e1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync("u1");
    });
    expect(requests[0]).toMatchObject({ method: "GET", path: `${LIST}/u1/download` });
    expect(assign).toHaveBeenCalledExactlyOnceWith(SIGNED);
  });

  it("never logs the signed url", async () => {
    stubLocation();
    const spies = (["log", "info", "warn", "error", "debug"] as const).map((m) =>
      vi.spyOn(console, m).mockImplementation(() => {}),
    );
    const { wrapper } = setup(() => json({ url: SIGNED }));
    const { result } = renderHook(() => useUploadDownload("e1"), { wrapper });
    await act(async () => {
      await result.current.mutateAsync("u1");
    });
    for (const s of spies) expect(JSON.stringify(s.mock.calls)).not.toContain("SECRET");
    vi.restoreAllMocks();
  });

  it("rejects with the API error code and does not navigate", async () => {
    const assign = stubLocation();
    const { wrapper } = setup(() => json({ code: "not_found", message: "no" }, 404));
    const { result } = renderHook(() => useUploadDownload("e1"), { wrapper });
    await expect(result.current.mutateAsync("u1")).rejects.toMatchObject({ code: "not_found" });
    expect(assign).not.toHaveBeenCalled();
  });
});
