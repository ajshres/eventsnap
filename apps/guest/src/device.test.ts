import { describe, expect, it } from "vitest";
import { getDeviceToken } from "./device";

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

function throwingStorage(): Storage {
  const boom = () => {
    throw new Error("storage blocked");
  };
  return { length: 0, clear: boom, getItem: boom, key: boom, removeItem: boom, setItem: boom };
}

describe("device token", () => {
  it("is 32 lowercase hex characters", () => {
    expect(getDeviceToken(fakeStorage())).toMatch(/^[0-9a-f]{32}$/);
  });

  it("is stable across calls and stored under es.guest.device", () => {
    const storage = fakeStorage();
    const first = getDeviceToken(storage);
    expect(getDeviceToken(storage)).toBe(first);
    expect(storage.getItem("es.guest.device")).toBe(first);
  });

  it("falls back to an in-memory token when storage throws", () => {
    const storage = throwingStorage();
    const first = getDeviceToken(storage);
    expect(first).toMatch(/^[0-9a-f]{32}$/);
    expect(getDeviceToken(storage)).toBe(first);
  });
});
