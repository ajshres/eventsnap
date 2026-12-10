import { describe, expect, it } from "vitest";
import { createQueueApi, getUploadQueue } from "./queueAdapter";

function deps() {
  return {
    api: {
      async begin() {
        throw new Error("not used");
      },
      async complete() {
        return { allowance: { photosLeft: 0, videosLeft: 0 } };
      },
    },
    storage: { async post() {} },
    persistence: {
      async load() {
        return [];
      },
      async save() {},
      async getFile() {
        return undefined;
      },
      async putFile() {},
      async deleteFile() {},
    },
  };
}

describe("getUploadQueue", () => {
  it("returns the same queue for the same slug and different queues for different slugs", () => {
    const a1 = getUploadQueue("cache-slug-a", deps() as never);
    const a2 = getUploadQueue("cache-slug-a", deps() as never);
    const b = getUploadQueue("cache-slug-b", deps() as never);
    expect(a2).toBe(a1);
    expect(b).not.toBe(a1);
  });
});

describe("createQueueApi begin", () => {
  const ticket = { uploadId: "u1", url: "https://s3.test/o", fields: { key: "o" }, maxBytes: 10 };
  const fakeClient = (data: unknown) =>
    ({ POST: async () => ({ data, response: { ok: true, status: 200 } }) }) as never;
  const input = { kind: "photo" as const, contentType: "image/jpeg", sizeBytes: 1 };

  it("maps the thumb ticket of a photo", async () => {
    const thumb = { url: "https://s3.test/t", fields: { key: "t" }, maxBytes: 200_000 };
    const result = await createQueueApi(fakeClient({ ...ticket, thumb }), "slug").begin(input);
    expect(result.thumb).toEqual(thumb);
  });

  it("has no thumb when the response has none (video)", async () => {
    const result = await createQueueApi(fakeClient(ticket), "slug").begin({ ...input, kind: "video" });
    expect(result.thumb).toBeUndefined();
  });
});
