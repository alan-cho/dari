import { describe, expect, test } from "bun:test";
import { noticeOnce, safeStorage, type KeyValueStore } from "./storage.ts";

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

describe("noticeOnce", () => {
  test("tells once, however many writes fail and for whichever key", () => {
    const failing = safeStorage(() => {
      throw new Error("disabled");
    });
    let notices = 0;
    const save = noticeOnce(failing, () => notices++);
    save("dari.layout", "{}");
    save("dari.chart", "{}");
    save("dari.favorites", "[]");
    expect(notices).toBe(1);
  });

  test("says nothing while writes work", () => {
    const values = new Map<string, string>();
    const working = safeStorage(() => ({ getItem: (key) => values.get(key) ?? null, setItem: (key, value) => void values.set(key, value) }));
    let notices = 0;
    noticeOnce(working, () => notices++)("dari.chart", "{}");
    expect(notices).toBe(0);
    expect(values.get("dari.chart")).toBe("{}");
  });
});
