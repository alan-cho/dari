import { useEffect, useState } from "preact/hooks";
import type { StreamBar, StreamState, StreamStatus, StreamTrade } from "../../shared/api.ts";
import type { StreamHandlers } from "../api/stream.ts";
import type { LivePrices } from "../market/live.ts";

const pricePublishMs = 1000;

export type Store<T> = {
  get: () => T;
  subscribe: (listener: (value: T) => void) => () => void;
};

type WritableStore<T> = Store<T> & { set: (value: T) => void };

function createStore<T>(initial: T): WritableStore<T> {
  let value = initial;
  const listeners = new Set<(value: T) => void>();
  return {
    get: () => value,
    set: (next) => {
      value = next;
      listeners.forEach((listener) => listener(next));
    },
    subscribe: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
}

export function useStore<T>(store: Store<T>): T {
  const [value, setValue] = useState(store.get);
  useEffect(() => {
    setValue(store.get());
    return store.subscribe(setValue);
  }, [store]);
  return value;
}

export type ChartEvent = { kind: "trade"; trade: StreamTrade } | { kind: "bar"; bar: StreamBar };

export type LiveFeed = {
  handlers: StreamHandlers;
  prices: Store<LivePrices>;
  status: Store<StreamState | undefined>;
  onChart: (listener: (event: ChartEvent) => void) => () => void;
  onStatus: (listener: (status: StreamStatus) => void) => () => void;
  closed: () => void;
};

export function createLiveFeed(): LiveFeed {
  const prices = createStore<LivePrices>(new Map());
  const status = createStore<StreamState | undefined>(undefined);
  const chartListeners = new Set<(event: ChartEvent) => void>();
  const statusListeners = new Set<(status: StreamStatus) => void>();
  const latest = new Map<string, { time: number; price: number }>();
  let publishTimer: ReturnType<typeof setTimeout> | undefined;
  const schedulePublish = () => {
    publishTimer ??= setTimeout(() => {
      publishTimer = undefined;
      prices.set(new Map([...latest].map(([symbol, quote]) => [symbol, quote.price])));
    }, pricePublishMs);
  };
  const observe = (symbol: string, time: number, price: number) => {
    if ((latest.get(symbol)?.time ?? -Infinity) <= time) {
      latest.set(symbol, { time, price });
      schedulePublish();
    }
  };
  const listen = <T>(listeners: Set<T>, listener: T) => {
    listeners.add(listener);
    return () => listeners.delete(listener);
  };
  return {
    handlers: {
      trade: (trade) => {
        observe(trade.symbol, Date.parse(trade.time), trade.price);
        chartListeners.forEach((listener) => listener({ kind: "trade", trade }));
      },
      bar: (bar) => {
        observe(bar.symbol, Date.parse(bar.time) + 60_000, bar.close);
        chartListeners.forEach((listener) => listener({ kind: "bar", bar }));
      },
      status: (next) => {
        status.set(next.state);
        statusListeners.forEach((listener) => listener(next));
      },
    },
    prices,
    status,
    onChart: (listener) => listen(chartListeners, listener),
    onStatus: (listener) => listen(statusListeners, listener),
    closed: () => status.set(undefined),
  };
}
