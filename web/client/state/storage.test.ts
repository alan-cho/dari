import { describe, expect, test } from "bun:test";
import { safeStorage, type KeyValueStore } from "./storage.ts";

function mapStore(): KeyValueStore {
  const values = new Map<string, string>();
  return { getItem: (key) => values.get(key) ?? null, setItem: (key, value) => void values.set(key, value) };
}

describe("safeStorage", () => {
  test("reads back what it wrote while storage works", () => {
    const backing = mapStore();
    const storage = safeStorage(() => backing);
    expect(storage.write("k", "v")).toBe(true);
    expect(safeStorage(() => backing).read("k")).toBe("v");
    expect(storage.persistent()).toBe(true);
  });

  test("keeps values in memory when storage access throws", () => {
    const storage = safeStorage(() => {
      throw new Error("SecurityError");
    });
    expect(storage.read("k")).toBeNull();
    expect(storage.write("k", "v")).toBe(false);
    expect(storage.read("k")).toBe("v");
    expect(storage.persistent()).toBe(false);
  });

  test("keeps values in memory when a write is over quota", () => {
    const full: KeyValueStore = {
      getItem: () => null,
      setItem: () => {
        throw new Error("QuotaExceededError");
      },
    };
    const storage = safeStorage(() => full);
    expect(storage.write("k", "v")).toBe(false);
    expect(storage.read("k")).toBe("v");
    expect(storage.persistent()).toBe(false);
  });
});
