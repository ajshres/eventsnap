import { describe, expect, expectTypeOf, it } from "vitest";
import { ApiError, createApiClient, unwrap } from "./index";
import type { paths, Schemas } from "./index";

const baseUrl = "https://api.example.test";

function fakeFetch(status = 200, body: unknown = {}) {
  const calls: Request[] = [];
  const fetch = async (input: Request | string | URL, init?: RequestInit) => {
    calls.push(input instanceof Request ? input : new Request(input, init));
    return new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json" },
    });
  };
  return { fetch: fetch as typeof globalThis.fetch, calls };
}

describe("createApiClient", () => {
  it("sends the bearer token from getToken on /api/me", async () => {
    const { fetch, calls } = fakeFetch();
    const client = createApiClient({ baseUrl, getToken: () => "dev-client", fetch });
    await client.GET("/api/me");
    expect(calls[0].headers.get("Authorization")).toBe("Bearer dev-client");
  });

  it("sends no Authorization header without getToken", async () => {
    const { fetch, calls } = fakeFetch();
    const client = createApiClient({ baseUrl, fetch });
    await client.GET("/api/me");
    expect(calls[0].headers.has("Authorization")).toBe(false);
  });

  it("sends the device token from getDeviceToken on the guest session call", async () => {
    const { fetch, calls } = fakeFetch();
    const client = createApiClient({ baseUrl, getDeviceToken: () => "dev-device-1", fetch });
    await client.POST("/api/public/events/{slug}/session", {
      params: { path: { slug: "abcdefgh" } },
      body: {},
    });
    expect(calls[0].headers.get("X-Device-Token")).toBe("dev-device-1");
  });

  it("builds the URL from baseUrl and path params", async () => {
    const { fetch, calls } = fakeFetch();
    const client = createApiClient({ baseUrl, fetch });
    await client.GET("/api/public/events/{slug}", { params: { path: { slug: "abcdefgh" } } });
    expect(calls[0].url).toBe(`${baseUrl}/api/public/events/abcdefgh`);
  });
});

describe("unwrap", () => {
  it("throws ApiError with status, code and message on an error response", async () => {
    const error = { code: "event_limit_reached", message: "You have used 2 of 2 events" };
    const { fetch } = fakeFetch(409, error);
    const client = createApiClient({ baseUrl, fetch });
    const result = await client.GET("/api/me");
    let thrown: unknown;
    try {
      unwrap(result);
    } catch (e) {
      thrown = e;
    }
    expect(thrown).toBeInstanceOf(ApiError);
    expect(thrown).toMatchObject({ status: 409, ...error });
  });

  it("carries attemptsLeft from the error body onto the ApiError", async () => {
    const error = { code: "pin_invalid", message: "wrong PIN", attemptsLeft: 3 };
    const { fetch } = fakeFetch(422, error);
    const client = createApiClient({ baseUrl, fetch });
    const result = await client.GET("/api/me");
    let thrown: unknown;
    try {
      unwrap(result);
    } catch (e) {
      thrown = e;
    }
    expect(thrown).toBeInstanceOf(ApiError);
    expect((thrown as ApiError).attemptsLeft).toBe(3);
  });

  it("leaves attemptsLeft undefined when the error body has none", async () => {
    const { fetch } = fakeFetch(422, { code: "pin_invalid", message: "wrong PIN" });
    const client = createApiClient({ baseUrl, fetch });
    const result = await client.GET("/api/me");
    let thrown: unknown;
    try {
      unwrap(result);
    } catch (e) {
      thrown = e;
    }
    expect(thrown).toBeInstanceOf(ApiError);
    expect((thrown as ApiError).attemptsLeft).toBeUndefined();
  });

  it("returns the parsed data on success", async () => {
    const data = { id: "u1" };
    const { fetch } = fakeFetch(200, data);
    const client = createApiClient({ baseUrl, fetch });
    expect(unwrap(await client.GET("/api/me"))).toEqual(data);
  });
});

describe("gallery uploads (T-125 spec)", () => {
  it("GalleryUpload carries hidden and thumbUrl", () => {
    const upload: Schemas["GalleryUpload"] = {
      id: "u1",
      kind: "photo",
      contentType: "image/jpeg",
      sizeBytes: 10,
      createdAt: "2026-01-01T00:00:00Z",
      hidden: false,
      thumbUrl: "https://s.test/t",
      url: "https://s.test/u",
    };
    expectTypeOf(upload.hidden).toEqualTypeOf<boolean>();
    expectTypeOf(upload.thumbUrl).toEqualTypeOf<string>();
    expect(upload.hidden).toBe(false);
  });

  it("listUploads query accepts kind photo or video and a numeric limit", () => {
    type Query = NonNullable<paths["/api/events/{eventId}/uploads"]["get"]["parameters"]["query"]>;
    expectTypeOf<Query["kind"]>().toEqualTypeOf<"photo" | "video" | undefined>();
    expectTypeOf<Query["limit"]>().toEqualTypeOf<number | undefined>();
  });

  it("GET /api/events/{eventId}/uploads builds the URL with the query", async () => {
    const { fetch, calls } = fakeFetch(200, { items: [] });
    const client = createApiClient({ baseUrl, fetch });
    await client.GET("/api/events/{eventId}/uploads", {
      params: { path: { eventId: "e1" }, query: { kind: "video", limit: 12 } },
    });
    expect(calls[0].url).toBe(`${baseUrl}/api/events/e1/uploads?kind=video&limit=12`);
  });
});
