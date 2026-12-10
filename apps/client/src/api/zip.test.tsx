import { createElement, type ReactNode } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ApiProvider, makeApiClient } from "./client";
import { useStartZip, useZipDownload, useZipJob } from "./zip";

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json" } });

function job(status: string, pollAfterMs: number, over: Record<string, unknown> = {}) {
  return { id: "j1", status, fileCount: 12, totalBytes: 34000, pollAfterMs, ...over };
}

function setup(responses: Response[]) {
  const requests: { method: string; path: string }[] = [];
  const bodies: string[] = [];
  const queue = [...responses];
  const fetchImpl = (async (input: Request) => {
    const url = new URL(input.url);
    requests.push({ method: input.method, path: url.pathname });
    if (input.method === "POST") bodies.push(await input.clone().text());
    return queue.length > 1 ? queue.shift()! : queue[0]!.clone();
  }) as unknown as typeof fetch;
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(
      QueryClientProvider,
      { client: queryClient },
      createElement(ApiProvider, { client: makeApiClient(() => "tok", fetchImpl), children }),
    );
  const gets = () => requests.filter((r) => r.method === "GET" && r.path === "/api/events/e1/zip/j1").length;
  return { requests, bodies, wrapper, gets };
}

beforeEach(() => vi.useFakeTimers({ shouldAdvanceTime: true }));
afterEach(() => vi.useRealTimers());

describe("useStartZip", () => {
  it("POSTs to the event's zip endpoint and resolves to the job", async () => {
    const started = job("pending", 1000);
    const { requests, wrapper } = setup([json(started, 202)]);
    const { result } = renderHook(() => useStartZip("e1"), { wrapper });
    let resolved: unknown;
    await act(async () => {
      resolved = await result.current.mutateAsync();
    });
    expect(requests).toEqual([{ method: "POST", path: "/api/events/e1/zip" }]);
    expect(resolved).toEqual(started);
  });
});

describe("useZipJob", () => {
  it("does not fetch while the job id is undefined", async () => {
    const { requests, wrapper } = setup([json(job("running", 1000))]);
    renderHook(() => useZipJob("e1", undefined), { wrapper });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5000);
    });
    expect(requests).toHaveLength(0);
  });

  it("polls at each job's pollAfterMs and stops once ready", async () => {
    const ready = job("ready", 1000, { url: "https://files.test/all.zip" });
    const { wrapper, gets } = setup([json(job("running", 1000)), json(job("running", 3000)), json(ready)]);
    const { result } = renderHook(() => useZipJob("e1", "j1"), { wrapper });
    await waitFor(() => expect(result.current.data?.status).toBe("running"));
    expect(gets()).toBe(1);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(800);
    });
    expect(gets()).toBe(1);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(400);
    });
    expect(gets()).toBe(2);

    // The second job asked for 3000 ms.
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2500);
    });
    expect(gets()).toBe(2);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(1000);
    });
    expect(gets()).toBe(3);
    expect(result.current.data).toEqual(ready);

    await act(async () => {
      await vi.advanceTimersByTimeAsync(10_000);
    });
    expect(gets()).toBe(3);
  });

  it("stops polling when the job failed", async () => {
    const { wrapper, gets } = setup([json(job("failed", 1000))]);
    const { result } = renderHook(() => useZipJob("e1", "j1"), { wrapper });
    await waitFor(() => expect(result.current.data?.status).toBe("failed"));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(10_000);
    });
    expect(gets()).toBe(1);
  });
});

describe("useZipDownload", () => {
  const assign = vi.fn();
  beforeEach(() => {
    assign.mockReset();
    vi.stubGlobal("location", { ...window.location, assign });
  });
  afterEach(() => vi.unstubAllGlobals());
  const err = () => json({ code: "internal", message: "boom" }, 500);
  const startIt = async (result: { current: { start: () => void } }) => {
    await act(async () => {
      result.current.start();
    });
  };

  it("starts idle, and start() moves to preparing with the job's file count", async () => {
    const { wrapper } = setup([json(job("pending", 1000), 202), json(job("running", 1000))]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    expect(result.current.state).toEqual({ kind: "idle" });
    await startIt(result);
    await waitFor(() => expect(result.current.state).toEqual({ kind: "preparing", fileCount: 12 }));
  });

  it("downloads the link once when ready, then goes back to idle", async () => {
    const ready = job("ready", 1000, { url: "https://files.test/all.zip" });
    const { wrapper } = setup([json(job("pending", 10), 202), json(job("running", 10)), json(ready)]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    await startIt(result);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2000);
    });
    expect(assign).toHaveBeenCalledTimes(1);
    expect(assign).toHaveBeenCalledWith("https://files.test/all.zip");
    expect(result.current.state).toEqual({ kind: "idle" });
  });

  it("is failed when the job failed", async () => {
    const { wrapper } = setup([json(job("pending", 10), 202), json(job("failed", 10))]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    await startIt(result);
    await waitFor(() => expect(result.current.state).toEqual({ kind: "failed" }));
    expect(assign).not.toHaveBeenCalled();
  });

  it("is failed when the POST fails", async () => {
    const { wrapper } = setup([err()]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    await startIt(result);
    await waitFor(() => expect(result.current.state).toEqual({ kind: "failed" }));
  });

  it("is failed when a ready job has no url", async () => {
    const { wrapper } = setup([json(job("pending", 10), 202), json(job("ready", 10))]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    await startIt(result);
    await waitFor(() => expect(result.current.state).toEqual({ kind: "failed" }));
    expect(assign).not.toHaveBeenCalled();
  });

  it("keeps polling after a single failed poll and ends ready", async () => {
    const ready = job("ready", 10, { url: "https://files.test/all.zip" });
    const { wrapper } = setup([json(job("pending", 10), 202), err(), json(job("running", 10)), json(ready)]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    await startIt(result);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5000);
    });
    expect(assign).toHaveBeenCalledTimes(1);
    expect(assign).toHaveBeenCalledWith("https://files.test/all.zip");
    expect(result.current.state).toEqual({ kind: "idle" });
  });

  it("start(uploadIds) POSTs the selection as JSON, then downloads as before", async () => {
    const ready = job("ready", 10, { url: "https://files.test/some.zip" });
    const { wrapper, bodies } = setup([json(job("pending", 10, { fileCount: 2 }), 202), json(ready)]);
    const { result } = renderHook(() => useZipDownload("e1"), { wrapper });
    await act(async () => {
      result.current.start(["a", "c"]);
    });
    expect(JSON.parse(bodies[0]!)).toEqual({ uploadIds: ["a", "c"] });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2000);
    });
    expect(assign).toHaveBeenCalledTimes(1);
    expect(assign).toHaveBeenCalledWith("https://files.test/some.zip");
  });
});
