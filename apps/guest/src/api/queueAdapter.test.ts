import { describe, expect, it } from "vitest";
import { getUploadQueue } from "./queueAdapter";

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
