import { describe, expect, test } from "bun:test";
import type { Account, Asset, AssetsResponse } from "../../shared/api.ts";
import { idle, loaded, loadFailed } from "../state/loadable.ts";
import { initialSymbol, pickedSymbol, searchAssets } from "./assets.ts";
import { parseFavorites, toggleFavorite } from "./favorites.ts";
import { addIndicator, ema, indicatorPoints, removeIndicator, sma } from "./indicators.ts";
import { positionLine } from "./position.ts";
import { rangeRequest, ranges, rangeSpecs, rangeTimeframe, visibleWindow } from "./ranges.ts";

const maxBarsPerDay = { "1Min": 960, "5Min": 192, "15Min": 64, "1Hour": 16, "1Day": 1 } as const;
const maxChartRows = 10000;

describe("ranges", () => {
  test("every allowed range and timeframe stays under the row limit", () => {
    for (const range of ranges) {
      for (const timeframe of rangeSpecs[range].allowed) {
        const request = rangeRequest(range, timeframe);
        expect(request.days * maxBarsPerDay[request.timeframe]).toBeLessThan(maxChartRows);
      }
    }
  });

  test.each([
    ["keeps an allowed timeframe", "1D", "1Min", "1Min"],
    ["falls back to the default for a timeframe the range does not allow", "5Y", "1Min", "1Day"],
    ["uses the default with no timeframe", "5D", undefined, "15Min"],
  ] as const)("%s", (_name, range, timeframe, want) => {
    expect(rangeTimeframe(range, timeframe)).toBe(want);
  });

  test("fetches the window, the warm-up, and a long weekend", () => {
    expect(rangeRequest("1M", "1Day")).toEqual({ timeframe: "1Day", days: 31 + 450 + 4 });
  });

  test("the window ends at the last bar", () => {
    expect(visibleWindow("5D", 1_000_000)).toEqual({ from: 1_000_000 - 7 * 86400, to: 1_000_000 });
  });
});

describe("indicators", () => {
  test("sma has no value until its period is filled", () => {
    expect(sma([1, 2, 3, 4], 3)).toEqual([undefined, undefined, 2, 3]);
  });

  test("ema starts at the sma and then weights recent values", () => {
    expect(ema([1, 2, 3, 6], 3)).toEqual([undefined, undefined, 2, 4]);
  });

  test.each([
    ["adds a new indicator", [], { type: "sma", period: 20 }, 1],
    ["ignores a duplicate", [{ type: "sma", period: 20 }], { type: "sma", period: 20 }, 1],
    ["ignores a fifth indicator", [2, 3, 4, 5].map((period) => ({ type: "sma" as const, period })), { type: "ema", period: 9 }, 4],
    ["ignores a period below 2", [], { type: "ema", period: 1 }, 0],
    ["ignores a period above 200", [], { type: "ema", period: 201 }, 0],
    ["accepts a period of 200", [], { type: "ema", period: 200 }, 1],
  ] as const)("%s", (_name, existing, added, length) => {
    expect(addIndicator([...existing], added)).toHaveLength(length);
  });

  test("points start at the bar where the period is filled", () => {
    const closes = [1, 2, 3, 4].map((close, index) => ({ time: 100 + index, close }));
    expect(indicatorPoints({ type: "sma", period: 3 }, closes)).toEqual([{ time: 102, value: 2 }, { time: 103, value: 3 }]);
  });

  test("removes only the matching indicator", () => {
    expect(removeIndicator([{ type: "sma", period: 20 }, { type: "ema", period: 20 }], { type: "sma", period: 20 })).toEqual([{ type: "ema", period: 20 }]);
  });
});

describe("positionLine", () => {
  const account = (qty: number): Account => ({
    cash: 0, equity: 0, buying_power: 0, open_orders: [],
    clock: { now: "", is_open: false, next_open: "", next_close: "" },
    positions: [{ symbol: "ACME", qty, avg_entry_price: 12.5, market_value: 0 }],
  });

  test.each([
    ["labels a long position", account(10), "ACME", { price: 12.5, title: "long 10 @ 12.50" }],
    ["labels a short position with its size", account(-10), "ACME", { price: 12.5, title: "short 10 @ 12.50" }],
    ["draws nothing for another symbol", account(10), "BOLT", undefined],
    ["draws nothing without an account", undefined, "ACME", undefined],
  ] as const)("%s", (_name, given, symbol, want) => {
    expect(positionLine(given, symbol)).toEqual(want);
  });
});

const asset = (symbol: string, name: string): Asset => ({ symbol, name, exchange: "NYSE" });
const listing = [asset("AAPL", "Apple Inc."), asset("SPXL", "Direxion S&P 500 Bull"), asset("SP", "SP Plus Corp"), asset("SPY", "SPDR S&P 500 ETF"), asset("PSPY", "Pinnacle Spyglass")];

describe("searchAssets", () => {
  test("ranks an exact symbol, then symbol prefixes, then name words, then names", () => {
    expect(searchAssets(listing, " sp ").map((found) => found.symbol)).toEqual(["SP", "SPXL", "SPY", "PSPY"]);
  });

  test("ranks a word starting with the query above a name containing it", () => {
    const names = [asset("CSPY", "Cospy Holdings"), asset("PSPY", "Pinnacle Spyglass")];
    expect(searchAssets(names, "spy").map((found) => found.symbol)).toEqual(["PSPY", "CSPY"]);
  });

  test("finds a company by a word in its name", () => {
    expect(searchAssets(listing, "apple").map((found) => found.symbol)).toEqual(["AAPL"]);
  });

  test("returns nothing for an empty query", () => {
    expect(searchAssets(listing, "  ")).toEqual([]);
  });

  test("stops at the limit", () => {
    expect(searchAssets(listing, "s", 2)).toHaveLength(2);
  });
});

describe("pickedSymbol", () => {
  test.each([
    ["takes the highlighted row", "sp", 1, "SPXL"],
    ["takes an exact symbol over the first row", "spy", undefined, "SPY"],
    ["keeps a typed symbol prefix as typed", "spx", undefined, "SPX"],
    ["takes the first name match for a company name", "apple", undefined, "AAPL"],
    ["keeps an unlisted valid symbol", "zzzz", undefined, "ZZZZ"],
    ["refuses text that is not a symbol", "brk b", undefined, undefined],
    ["refuses an empty field", " ", undefined, undefined],
  ] as const)("%s", (_name, typed, highlighted, want) => {
    expect(pickedSymbol(typed, searchAssets(listing, typed), highlighted)).toBe(want);
  });
});

describe("initialSymbol", () => {
  const list = (symbols: string[]) => loaded<AssetsResponse>({ assets: symbols.map((symbol) => asset(symbol, symbol)), fetched_at: "", stale: false });

  test.each([
    ["takes the saved symbol first", "AAPL", ["MSFT"], idle, "AAPL"],
    ["takes the first favorite next", "", ["MSFT", "AAPL"], idle, "MSFT"],
    ["waits for the list with nothing saved", "", [], idle, undefined],
    ["takes SPY when it is listed", "", [], list(["AAPL", "SPY"]), "SPY"],
    ["takes the first listed symbol without SPY", "", [], list(["ACME", "BOLT"]), "ACME"],
    ["falls back to SPY when the list failed", "", [], loadFailed<AssetsResponse>(new Error("down")), "SPY"],
  ] as const)("%s", (_name, saved, favorites, assets, want) => {
    expect(initialSymbol(saved, [...favorites], assets)).toBe(want);
  });
});

describe("favorites", () => {
  test.each([
    ["reads, uppercases, and dedupes symbols", '["aapl"," AAPL ","msft"]', ["AAPL", "MSFT"]],
    ["drops entries that are not symbols", '["AAPL","../x",3]', ["AAPL"]],
    ["ignores JSON that is not a list", '{"AAPL":true}', []],
    ["ignores malformed JSON", "[", []],
    ["starts empty with nothing stored", null, []],
  ] as const)("%s", (_name, raw, want) => {
    expect(parseFavorites(raw)).toEqual([...want]);
  });

  test("toggles a symbol on at the end and off again", () => {
    expect(toggleFavorite(["AAPL"], "MSFT")).toEqual(["AAPL", "MSFT"]);
    expect(toggleFavorite(["AAPL", "MSFT"], "AAPL")).toEqual(["MSFT"]);
  });
});
