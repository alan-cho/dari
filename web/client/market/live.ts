import type { Account, Bar, Position, StreamBar, StreamState, StreamTrade, Timeframe } from "../../shared/api.ts";
import { bucketStart, iexVolume } from "./buckets.ts";
import { toSeconds, type Candle, type VolumeBar } from "./candles.ts";

export const maxStreamSymbols = 30;

export type LiveBar = Candle & { volume: number };

export type LiveTrade = { time: number; price: number; size: number };

export type LiveState = {
  timeframe: Timeframe;
  from: number;
  last: LiveBar | undefined;
  minutes: LiveBar[];
  trades: LiveTrade[];
};

export type LivePrices = ReadonlyMap<string, number>;

function minuteOf(seconds: number): number {
  return bucketStart(seconds, "1Min");
}

export function startLive(timeframe: Timeframe, bars: Bar[], end: string): LiveState {
  const last = bars.at(-1);
  return {
    timeframe,
    from: toSeconds(end),
    last: last === undefined ? undefined : { ...last, time: toSeconds(last.time) },
    minutes: [],
    trades: [],
  };
}

export function toLiveTrade(trade: StreamTrade): LiveTrade {
  return { time: Date.parse(trade.time) / 1000, price: trade.price, size: trade.size };
}

export function toLiveBar(bar: StreamBar): LiveBar {
  return { time: toSeconds(bar.time), open: bar.open, high: bar.high, low: bar.low, close: bar.close, volume: bar.volume };
}

export function applyTrade(state: LiveState, trade: LiveTrade): LiveState {
  const confirmed = state.minutes.some((minute) => minute.time === minuteOf(trade.time));
  if (trade.time < state.from || confirmed) {
    return state;
  }
  return { ...state, trades: [...state.trades, trade] };
}

export function applyMinuteBar(state: LiveState, bar: LiveBar): LiveState {
  if (bar.time < minuteOf(state.from)) {
    return state;
  }
  const minutes = [...state.minutes.filter((minute) => minute.time !== bar.time), bar].sort((left, right) => left.time - right.time);
  const trades = state.trades.filter((trade) => minuteOf(trade.time) !== bar.time);
  return { ...state, minutes, trades };
}

function fold(parts: LiveBar[]): LiveBar | undefined {
  const [first, ...rest] = parts;
  if (first === undefined) {
    return undefined;
  }
  return rest.reduce(
    (candle, part) => ({ ...candle, high: Math.max(candle.high, part.high), low: Math.min(candle.low, part.low), close: part.close, volume: candle.volume + part.volume }),
    first,
  );
}

export function liveCandle(state: LiveState, bucket: number): LiveBar | undefined {
  const inBucket = (time: number) => bucketStart(time, state.timeframe) === bucket;
  const minutes = state.minutes.filter((minute) => inBucket(minute.time));
  const trades = state.trades.filter((trade) => inBucket(trade.time)).map((trade) => ({ time: trade.time, open: trade.price, high: trade.price, low: trade.price, close: trade.price, volume: trade.size }));
  const replacesLast = state.timeframe === "1Min" && minutes.length > 0;
  const base = state.last?.time === bucket && !replacesLast ? [state.last] : [];
  const live = [...minutes, ...trades].sort((left, right) => left.time - right.time);
  const candle = fold([...base, ...live]);
  return candle === undefined ? undefined : { ...candle, time: bucket };
}

export function upsertCandle(candles: LiveBar[], candle: LiveBar): LiveBar[] {
  const index = candles.findIndex((existing) => existing.time === candle.time);
  if (index >= 0) {
    return candles.with(index, candle);
  }
  return [...candles, candle].sort((left, right) => left.time - right.time);
}

export function liveVolume(candle: LiveBar, timeframe: Timeframe, iexFrom: string | undefined): VolumeBar {
  return { time: candle.time, value: candle.volume, rising: candle.close >= candle.open, iex: iexVolume(candle.time, timeframe, iexFrom === undefined ? undefined : toSeconds(iexFrom)) };
}

export function streamSymbols(chartSymbol: string, account: Account | undefined): string[] {
  const held = account?.positions.filter((position) => position.qty !== 0).map((position) => position.symbol) ?? [];
  return [...new Set([chartSymbol, ...held].filter((symbol) => symbol !== ""))].slice(0, maxStreamSymbols);
}

export function positionValue(position: Position, prices: LivePrices): number {
  const price = prices.get(position.symbol);
  return price === undefined ? position.market_value : position.qty * price;
}

export function liveEquity(account: Account, prices: LivePrices): number {
  return account.positions.reduce((equity, position) => equity + positionValue(position, prices), account.cash);
}

export function positionPnl(position: Position, price: number): number {
  return (price - position.avg_entry_price) * position.qty;
}

export function reloadsAfter(previous: StreamState | undefined, next: StreamState, wasLive: boolean): boolean {
  return next === "live" && wasLive && previous !== "live";
}

const streamTexts: Record<StreamState, string> = {
  connecting: "live: connecting…",
  live: "live",
  reconnecting: "live: reconnecting…",
  limited: "live data in use by another dari server",
  symbol_limit: "live: too many symbols for the data plan",
  unsubscribed: "live feed is not in the data plan",
  slow: "live: fell behind, reconnecting…",
  no_broker: "no live data without a broker",
  bad_symbols: "live: invalid symbols",
  server_down: "live: dari server unreachable",
};

export function streamText(state: StreamState): string {
  return streamTexts[state];
}
