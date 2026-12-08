import { describe, expect, test } from "bun:test";
import type { BarsResponse, OrderView } from "../../shared/api.ts";
import { chartStatus } from "./dashboard.ts";
import { idle, loaded, loadFailed } from "./loadable.ts";

const bars = (truncated: boolean): BarsResponse => ({ symbol: "ACME", timeframe: "1Day", start: "", end: "", bars: [], truncated });
const orders: OrderView = { orders: [], rejected: [], truncated: false, skipped: 0 };

describe("chartStatus", () => {
  test.each([
    ["asks for a symbol before any is chosen", chartStatus(idle, idle), { text: "enter a symbol to chart it", kind: "muted" }],
    ["shows a bars error as an error", chartStatus(loadFailed(new Error("BROKER_REQUEST: unknown symbol")), idle), { text: "BROKER_REQUEST: unknown symbol", kind: "error" }],
    ["summarizes loaded bars", chartStatus(loaded(bars(false)), loaded(orders)), { text: "ACME 1Day, 0 bars", kind: "muted" }],
    ["notes truncation and missing orders", chartStatus(loaded(bars(true)), loadFailed(new Error("x"))), { text: "ACME 1Day, 0 bars · truncated at the row limit · orders unavailable, no fills drawn", kind: "muted" }],
  ])("%s", (_name, got, want) => {
    expect(got).toEqual(want as typeof got);
  });
});
