import { describe, expect, test } from "bun:test";
import type { Account, Bar, Position } from "../../shared/api.ts";
import { bucketStart } from "./buckets.ts";
import { volumes } from "./candles.ts";
import { applyMinuteBar, applyTrade, liveCandle, liveEquity, positionPnl, reloadsAfter, startLive, streamSymbols, upsertCandle, type LiveBar } from "./live.ts";

const seconds = (iso: string) => Date.parse(iso) / 1000;

function bar(time: string, open: number, high: number, low: number, close: number, volume: number): Bar {
  return { time, open, high, low, close, volume };
}

function liveBar(time: string, open: number, high: number, low: number, close: number, volume: number): LiveBar {
  return { time: seconds(time), open, high, low, close, volume };
}

describe("bucketStart", () => {
  test.each([
    ["floors minutes", "2026-12-08T15:07:59Z", "1Min", "2026-12-08T15:07:00Z"],
    ["floors fifteen minutes", "2026-12-08T15:44:59Z", "15Min", "2026-12-08T15:30:00Z"],
    ["floors hours in UTC", "2026-12-08T15:59:00Z", "1Hour", "2026-12-08T15:00:00Z"],
    ["floors days to New York midnight in winter", "2026-01-15T04:30:00Z", "1Day", "2026-01-14T05:00:00Z"],
    ["floors days to New York midnight in summer", "2026-07-01T03:00:00Z", "1Day", "2026-06-30T04:00:00Z"],
    ["floors the day after a daylight saving change", "2026-03-08T12:00:00Z", "1Day", "2026-03-08T05:00:00Z"],
  ] as const)("%s", (_name, time, timeframe, want) => {
    expect(bucketStart(seconds(time), timeframe)).toBe(seconds(want));
  });
});

describe("live candles", () => {
  const history = [bar("2026-12-08T15:00:00Z", 10, 11, 9, 10.5, 100)];
  const hourly = startLive("1Hour", history, "2026-12-08T15:30:00Z");

  test("folds trades into the forming candle", () => {
    const state = [11.5, 8.5, 10].reduce((current, price, index) => applyTrade(current, { time: seconds("2026-12-08T15:31:00Z") + index, price, size: 2 }), hourly);
    expect(liveCandle(state, seconds("2026-12-08T15:00:00Z"))).toEqual(liveBar("2026-12-08T15:00:00Z", 10, 11.5, 8.5, 10, 106));
  });

  test("starts a new candle in the next bucket", () => {
    const state = applyTrade(hourly, { time: seconds("2026-12-08T16:00:01Z"), price: 12, size: 1 });
    expect(liveCandle(state, seconds("2026-12-08T16:00:00Z"))).toEqual(liveBar("2026-12-08T16:00:00Z", 12, 12, 12, 12, 1));
    expect(liveCandle(state, seconds("2026-12-08T15:00:00Z"))).toEqual(liveBar("2026-12-08T15:00:00Z", 10, 11, 9, 10.5, 100));
  });

  test("ignores a trade older than the loaded history", () => {
    expect(applyTrade(hourly, { time: seconds("2026-12-08T15:29:59Z"), price: 99, size: 1 })).toBe(hourly);
  });

  test("replaces a minute's trades with its confirmed bar", () => {
    let state = applyTrade(hourly, { time: seconds("2026-12-08T15:31:10Z"), price: 50, size: 1 });
    state = applyMinuteBar(state, liveBar("2026-12-08T15:31:00Z", 10.5, 10.8, 10.2, 10.6, 40));
    state = applyTrade(state, { time: seconds("2026-12-08T15:31:30Z"), price: 60, size: 1 });
    expect(liveCandle(state, seconds("2026-12-08T15:00:00Z"))).toEqual(liveBar("2026-12-08T15:00:00Z", 10, 11, 9, 10.6, 140));
  });

  test("closes at the latest data when an earlier minute has only trades", () => {
    let state = applyTrade(hourly, { time: seconds("2026-12-08T15:31:30Z"), price: 50, size: 1 });
    state = applyMinuteBar(state, liveBar("2026-12-08T15:32:00Z", 10.5, 10.8, 10.2, 10.6, 40));
    expect(liveCandle(state, seconds("2026-12-08T15:00:00Z"))?.close).toBe(10.6);
  });

  test("lets an updated bar replace the minute bar it corrects", () => {
    let state = applyMinuteBar(hourly, liveBar("2026-12-08T15:31:00Z", 10.5, 10.8, 10.2, 10.6, 40));
    state = applyMinuteBar(state, liveBar("2026-12-08T15:31:00Z", 10.5, 12, 10.2, 10.7, 45));
    expect(liveCandle(state, seconds("2026-12-08T15:00:00Z"))).toEqual(liveBar("2026-12-08T15:00:00Z", 10, 12, 9, 10.7, 145));
  });

  test("ignores a minute bar older than the loaded history", () => {
    expect(applyMinuteBar(hourly, liveBar("2026-12-08T15:29:00Z", 1, 1, 1, 1, 1))).toBe(hourly);
  });

  test("applies a minute bar that arrives after the next minute's trade", () => {
    const minutes = startLive("1Min", [bar("2026-12-08T15:30:00Z", 10, 10, 10, 10, 5)], "2026-12-08T15:30:20Z");
    let state = applyTrade(minutes, { time: seconds("2026-12-08T15:30:40Z"), price: 11, size: 1 });
    state = applyTrade(state, { time: seconds("2026-12-08T15:31:01Z"), price: 12, size: 1 });
    state = applyMinuteBar(state, liveBar("2026-12-08T15:30:00Z", 10, 11.2, 9.8, 11, 9));
    expect(liveCandle(state, seconds("2026-12-08T15:30:00Z"))).toEqual(liveBar("2026-12-08T15:30:00Z", 10, 11.2, 9.8, 11, 9));
    expect(liveCandle(state, seconds("2026-12-08T15:31:00Z"))).toEqual(liveBar("2026-12-08T15:31:00Z", 12, 12, 12, 12, 1));
  });

  test("starts from live data alone without history", () => {
    const state = applyTrade(startLive("1Min", [], "2026-12-08T15:30:00Z"), { time: seconds("2026-12-08T15:30:05Z"), price: 7, size: 3 });
    expect(liveCandle(state, seconds("2026-12-08T15:30:00Z"))).toEqual(liveBar("2026-12-08T15:30:00Z", 7, 7, 7, 7, 3));
  });

  test("upsertCandle replaces a candle at the same time and appends a later one", () => {
    const first = liveBar("2026-12-08T15:00:00Z", 1, 1, 1, 1, 1);
    const changed = { ...first, close: 2 };
    const later = liveBar("2026-12-08T16:00:00Z", 3, 3, 3, 3, 3);
    expect(upsertCandle(upsertCandle([first], changed), later)).toEqual([changed, later]);
  });
});

test("marks volume at or after the IEX seam", () => {
  const bars = [bar("2026-12-08T14:00:00Z", 1, 1, 1, 1, 1), bar("2026-12-08T15:00:00Z", 1, 1, 1, 1, 1), bar("2026-12-08T16:00:00Z", 1, 1, 1, 1, 1)];
  expect(volumes(bars, "1Hour", "2026-12-08T15:44:00Z").map((volume) => volume.iex)).toEqual([false, true, true]);
  expect(volumes(bars, "1Hour", undefined).some((volume) => volume.iex)).toBe(false);
});

describe("account", () => {
  const long: Position = { symbol: "AAPL", qty: 4, avg_entry_price: 231.5, market_value: 930 };
  const short: Position = { symbol: "TSLA", qty: -2, avg_entry_price: 300, market_value: -610 };
  const account = { cash: 1000, positions: [long, short] } as Account;

  test("values positions at live prices and keeps market value without one", () => {
    expect(liveEquity(account, new Map([["AAPL", 234.6]]))).toBeCloseTo(1000 + 4 * 234.6 - 610);
    expect(liveEquity(account, new Map())).toBe(1000 + 930 - 610);
  });

  test.each([
    ["a long gains when the price rises", long, 234.6, 12.4],
    ["a short gains when the price falls", short, 290, 20],
  ] as const)("%s", (_name, position, price, want) => {
    expect(positionPnl(position, price)).toBeCloseTo(want);
  });

  test("streams the charted symbol first, then held positions, capped", () => {
    const held = { positions: [{ ...long }, { ...short, qty: 0 }, ...Array.from({ length: 40 }, (_, index) => ({ ...long, symbol: `S${index}` }))] } as Account;
    const symbols = streamSymbols("MSFT", held);
    expect(symbols.slice(0, 3)).toEqual(["MSFT", "AAPL", "S0"]);
    expect(symbols).toHaveLength(30);
    expect(streamSymbols("AAPL", { positions: [long] } as Account)).toEqual(["AAPL"]);
    expect(streamSymbols("", undefined)).toEqual([]);
  });
});

test.each([
  ["does not reload on the first live", "connecting", false, false],
  ["reloads when a dropped stream is live again", "reconnecting", true, true],
  ["reloads when a stream reopened after a hidden page is live", "connecting", true, true],
  ["does not reload while staying live", "live", true, false],
] as const)("reloadsAfter %s", (_name, previous, wasLive, want) => {
  expect(reloadsAfter(previous, "live", wasLive)).toBe(want);
});
