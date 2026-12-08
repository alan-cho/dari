import { describe, expect, test } from "bun:test";
import { chooseView, defaultChartView, needsReload, parseChartView, type ChartView } from "./chartView.ts";

const view: ChartView = { symbol: "ACME", range: "1M", timeframe: "15Min", kind: "candles", indicators: [] };

describe("chooseView", () => {
  test.each([
    ["a new range takes its default timeframe even when it allows the old one", { range: "1D" }, { range: "1D", timeframe: "5Min" }],
    ["a range with a timeframe it allows keeps it", { range: "1D", timeframe: "1Min" }, { range: "1D", timeframe: "1Min" }],
    ["a timeframe the range does not allow falls back to the default", { timeframe: "1Min" }, { range: "1M", timeframe: "1Hour" }],
    ["a symbol keeps the range and timeframe", { symbol: "BOLT" }, { range: "1M", timeframe: "15Min" }],
  ] as const)("%s", (_name, change, want) => {
    expect(chooseView(view, change)).toMatchObject(want);
  });
});

describe("needsReload", () => {
  test.each([
    ["reloads for a new symbol", { symbol: "BOLT" }, true],
    ["reloads for a new range", { range: "1Y" }, true],
    ["reloads for a new timeframe", { timeframe: "1Hour" }, true],
    ["does not reload for the line mode", { kind: "line" }, false],
    ["does not reload for an indicator", { indicators: [{ type: "sma", period: 20 }] }, false],
  ] as const)("%s", (_name, change, want) => {
    expect(needsReload(view, { ...view, ...change } as ChartView)).toBe(want);
  });
});

describe("parseChartView", () => {
  test("reads a saved view", () => {
    expect(parseChartView(JSON.stringify({ ...view, kind: "line", indicators: [{ type: "ema", period: 9 }] }))).toEqual({ ...view, kind: "line", indicators: [{ type: "ema", period: 9 }] });
  });

  test("drops each bad field on its own", () => {
    const raw = JSON.stringify({ symbol: "../x", range: "2W", timeframe: "1Min", kind: "bars", indicators: [{ type: "rsi", period: 14 }, { type: "sma", period: 20 }] });
    expect(parseChartView(raw)).toEqual({ ...defaultChartView, indicators: [{ type: "sma", period: 20 }] });
  });

  test("keeps the range but fixes a timeframe it does not allow", () => {
    expect(parseChartView(JSON.stringify({ range: "5Y", timeframe: "1Min" }))).toMatchObject({ range: "5Y", timeframe: "1Day" });
  });

  test.each([["malformed JSON", "{"], ["null", "null"], ["a string", '"x"'], ["nothing stored", null]])("returns the default for %s", (_name, raw) => {
    expect(parseChartView(raw)).toEqual(defaultChartView);
  });
});
