import { describe, expect, test } from "bun:test";
import type { Clock } from "../../shared/api.ts";
import { clampWidth, defaultLayout, parseLayout } from "./layout.ts";
import { marketState } from "./market.ts";
import { tabFromHash } from "./tabs.ts";

describe("clampWidth", () => {
  test.each([
    ["keeps a width inside the bounds", 500, 1500, 500],
    ["raises a width below the minimum", 100, 1500, 280],
    ["caps a width at 60% of the viewport", 1200, 1500, 900],
    ["keeps the minimum on a narrow viewport", 400, 300, 280],
    ["replaces a non-number with the default", Number.NaN, 1500, 440],
  ])("%s", (_name, width, viewport, want) => {
    expect(clampWidth(width, viewport)).toBe(want);
  });
});

describe("parseLayout", () => {
  test.each([
    ["returns defaults without a saved layout", null, defaultLayout],
    ["returns defaults for malformed JSON", "{", defaultLayout],
    ["returns defaults for JSON null", "null", defaultLayout],
    ["keeps valid fields and defaults the rest", '{"chatWidth":600,"chatCollapsed":"yes"}', { chatWidth: 600, chatCollapsed: false }],
    ["reads a full layout", '{"chatWidth":320,"chatCollapsed":true}', { chatWidth: 320, chatCollapsed: true }],
  ])("%s", (_name, raw, want) => {
    expect(parseLayout(raw)).toEqual(want);
  });
});

describe("marketState", () => {
  const hour = 3600 * 1000;
  const openClock: Clock = { now: "2026-12-07T15:00:00Z", is_open: true, next_open: "2026-12-08T14:30:00Z", next_close: "2026-12-07T21:00:00Z" };
  const closedClock: Clock = { now: "2026-12-07T22:00:00Z", is_open: false, next_open: "2026-12-08T14:30:00Z", next_close: "2026-12-08T21:00:00Z" };
  test.each([
    ["stays open before the close", openClock, hour, { open: true, next: openClock.next_close }],
    ["turns closed after the close", openClock, 7 * hour, { open: false, next: undefined }],
    ["stays closed before the open", closedClock, hour, { open: false, next: closedClock.next_open }],
    ["turns open after the open", closedClock, 17 * hour, { open: true, next: closedClock.next_close }],
    ["turns closed again after the next close", closedClock, 24 * hour, { open: false, next: undefined }],
  ])("%s", (_name, clock, elapsed, want) => {
    expect(marketState(clock, elapsed)).toEqual(want);
  });
});

describe("tabFromHash", () => {
  test.each([
    ["opens trade without a hash", "", "trade"],
    ["opens the named tab", "#account", "account"],
    ["falls back to trade for an unknown tab", "#strategies", "trade"],
  ])("%s", (_name, hash, want) => {
    expect(tabFromHash(hash)).toBe(want as ReturnType<typeof tabFromHash>);
  });
});
