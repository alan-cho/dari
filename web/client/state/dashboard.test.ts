import { describe, expect, test } from "bun:test";
import type { BarsResponse, OrderView } from "../../shared/api.ts";
import { chartStatus, emptyChartMessage } from "./dashboard.ts";
import { idle, loaded, loadFailed } from "./loadable.ts";

const bars = (truncated: boolean): BarsResponse => ({ symbol: "ACME", timeframe: "1Day", start: "", end: "", bars: [], truncated });
const orders: OrderView = { orders: [], rejected: [], truncated: false, skipped: 0 };

describe("chartStatus", () => {
  test.each([
    ["asks for a symbol before any is chosen", chartStatus(idle, idle), { text: "enter a symbol to chart it", kind: "muted" }],
    ["shows a bars error as an error", chartStatus(loadFailed(new Error("BROKER_REQUEST: unknown symbol")), idle), { text: "BROKER_REQUEST: unknown symbol", kind: "error" }],
    ["summarizes loaded bars", chartStatus(loaded(bars(false)), loaded(orders)), { text: "ACME 1Day, 0 bars", kind: "muted" }],
    ["names the IEX source of the tail", chartStatus(loaded({ ...bars(false), iex_from: "2026-12-08T15:44:00Z" }), loaded(orders)), { text: "ACME 1Day, 0 bars · last 15 min and live: IEX only", kind: "muted" }],
    ["notes truncation and missing orders", chartStatus(loaded(bars(true)), loadFailed(new Error("x"))), { text: "ACME 1Day, 0 bars · truncated at the row limit · orders unavailable, no fills drawn", kind: "muted" }],
  ])("%s", (_name, got, want) => {
    expect(got).toEqual(want as typeof got);
  });
});

describe("emptyChartMessage", () => {
  const withBars = (count: number): BarsResponse => ({ ...bars(false), bars: Array.from({ length: count }, () => ({ time: "", open: 1, high: 1, low: 1, close: 1, volume: 1 })) });
  test.each([
    ["asks for a symbol before any is chosen", idle, "pick a symbol to chart it"],
    ["explains a failed load", loadFailed<BarsResponse>(new Error("BROKER_REQUEST: unknown symbol")), "no chart: BROKER_REQUEST: unknown symbol"],
    ["explains a range with no bars", loaded(withBars(0)), "no 1Day bars for ACME in this range; try a longer range or another timeframe"],
    ["says nothing when bars are drawn", loaded(withBars(1)), undefined],
  ] as const)("%s", (_name, given, want) => {
    expect(emptyChartMessage(given)).toBe(want);
  });
});
