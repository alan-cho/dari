import { describe, expect, test } from "bun:test";
import type { Message, OrderView, PlacedOrder } from "../../shared/api.ts";
import { candles, toSeconds, volumes } from "./candles.ts";
import { barContaining, fillMarkers } from "./markers.ts";
import { orderRows, outsideAgent } from "./orders.ts";
import { latestChartSymbol } from "./symbol.ts";

const bar = (time: string, open: number, close: number) => ({ time, open, high: Math.max(open, close), low: Math.min(open, close), close, volume: 10 });

function placed(overrides: Partial<PlacedOrder>): PlacedOrder {
  return {
    id: "o", client_order_id: "c", symbol: "ACME", side: "buy", qty: 2, type: "market", time_in_force: "day",
    status: "filled", filled_qty: 2, filled_avg_price: 101.5, submitted_at: "2026-06-01T14:00:00Z", filled_at: "2026-06-01T14:00:01Z",
    ...overrides,
  };
}

describe("candles", () => {
  test("converts times to unix seconds and marks only falling bars as falling", () => {
    const bars = [bar("2026-06-01T04:00:00Z", 1, 2), bar("2026-06-02T04:00:00Z", 2, 1), bar("2026-06-03T04:00:00Z", 2, 2)];
    expect(candles(bars)[0]!.time).toBe(Date.UTC(2026, 5, 1, 4) / 1000);
    expect(volumes(bars, "1Day", undefined).map((volume) => volume.rising)).toEqual([true, false, true]);
  });
});

describe("barContaining", () => {
  const times = [100, 200, 300];
  test.each([
    ["returns the bar that started at the moment", 200, 200],
    ["returns the last bar started before the moment", 299, 200],
    ["returns the last bar for a later moment", 999, 300],
    ["returns nothing before the first bar", 99, undefined],
  ])("%s", (_name, moment, want) => {
    expect(barContaining(times, moment)).toBe(want);
  });
  test("returns nothing without bars", () => {
    expect(barContaining([], 5)).toBeUndefined();
  });
});

describe("fillMarkers", () => {
  const day1 = toSeconds("2026-06-01T04:00:00Z");
  const day2 = toSeconds("2026-06-02T04:00:00Z");
  const end = toSeconds("2026-06-02T23:59:59Z");
  test("puts each fill on the bar that contains its fill time, sorted by time", () => {
    const orders = [
      placed({ side: "sell", filled_at: "2026-06-02T15:00:00Z", filled_qty: 1, filled_avg_price: 110 }),
      placed({}),
    ];
    expect(fillMarkers(orders, [day1, day2], end)).toEqual([
      { time: day1, side: "buy", text: "B 2 @ 101.50" },
      { time: day2, side: "sell", text: "S 1 @ 110.00" },
    ]);
  });
  test("skips orders that did not fill, fills before the chart, and fills after its end", () => {
    const orders = [
      placed({ status: "canceled", filled_qty: 0, filled_at: undefined }),
      placed({ status: "accepted", filled_qty: 0, filled_at: undefined }),
      placed({ filled_at: "2026-05-01T15:00:00Z" }),
      placed({ filled_at: "2026-06-03T15:00:00Z" }),
    ];
    expect(fillMarkers(orders, [day1, day2], end)).toEqual([]);
  });
});

describe("latestChartSymbol", () => {
  const call = (name: string, input: unknown): Message => ({ role: "assistant", blocks: [{ type: "tool_use", id: name, name, input }] });
  test("follows the last bars or place_order call", () => {
    const messages = [call("bars", { symbol: "acme" }), call("quote", { symbol: "BOLT" }), call("place_order", { symbol: " bolt " })];
    expect(latestChartSymbol(messages)).toBe("BOLT");
  });
  test("ignores other tools and missing symbols", () => {
    expect(latestChartSymbol([call("quote", { symbol: "ACME" }), call("bars", {}), call("bars", null)])).toBeUndefined();
  });
});

describe("orderRows", () => {
  test("lists fills, outside orders, and rejections newest first", () => {
    const view: OrderView = {
      orders: [
        placed({ placed_by: { model: "trader", strategy: "single", harness: { commit: "abc", dirty: false } } }),
        placed({ status: "accepted", filled_qty: 0, filled_at: undefined, filled_avg_price: undefined, limit_price: 90, submitted_at: "2026-06-03T14:00:00Z" }),
      ],
      rejected: [
        { model: "trader", strategy: "single", harness: { commit: "abc", dirty: false }, time: "2026-06-02T14:00:00Z", tool_use_id: "t", tool: "place_order", input: { symbol: "acme", side: "buy", qty: "3" }, outcome: "rejected_by_harness", error: "too big" },
      ],
      truncated: false,
      skipped: 0,
    };
    expect(orderRows(view).map((row) => [row.status, row.placedBy, row.qty, row.price, row.symbol])).toEqual([
      ["accepted", outsideAgent, 2, 90, "ACME"],
      ["rejected_by_harness", "trader", 3, undefined, "ACME"],
      ["filled", "trader", 2, 101.5, "ACME"],
    ]);
  });
});
