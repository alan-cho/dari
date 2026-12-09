import { useEffect, useRef, useState } from "preact/hooks";
import type { Account, AssetsResponse, BarsResponse, OrderView, Timeframe } from "../../shared/api.ts";
import { bucketStart } from "../market/buckets.ts";
import { candles, toSeconds, volumes, type Candle } from "../market/candles.ts";
import {
  addIndicator,
  indicatorLabel,
  indicatorPoints,
  indicatorTypes,
  indicatorValues,
  maxIndicators,
  maxPeriod,
  minPeriod,
  removeIndicator,
  type Indicator,
  type IndicatorType,
} from "../market/indicators.ts";
import { applyMinuteBar, applyTrade, liveCandle, liveVolume, startLive, streamText, toLiveBar, toLiveTrade, upsertCandle, type LiveBar, type LiveState } from "../market/live.ts";
import { fillMarkers } from "../market/markers.ts";
import { positionLine } from "../market/position.ts";
import { ranges, rangeSpecs, visibleWindow } from "../market/ranges.ts";
import { createPriceChart, type Overlay, type PriceChart } from "../panels/chart.ts";
import { palette } from "../panels/palette.ts";
import { chartKinds, type ChartView } from "../state/chartView.ts";
import { chartStatus, emptyChartMessage } from "../state/dashboard.ts";
import { useStore, type ChartEvent, type LiveFeed } from "../state/liveFeed.ts";
import type { Loadable } from "../state/loadable.ts";
import { FavoritesRow, SymbolPicker } from "./SymbolPicker.tsx";

type Props = {
  chart: ChartView;
  bars: Loadable<BarsResponse>;
  orders: Loadable<OrderView>;
  account: Loadable<Account>;
  assets: Loadable<AssetsResponse>;
  favorites: string[];
  visible: boolean;
  feed: LiveFeed;
  onChoose: (change: Partial<ChartView>) => void;
  onToggleFavorite: (symbol: string) => void;
  onRefresh: () => void;
};

type LiveChart = {
  symbol: string;
  iexFrom: string | undefined;
  state: LiveState;
  candles: LiveBar[];
  dirty: Set<number>;
  frame: number | undefined;
};

export function ChartPanel({ chart, bars, orders, account, assets, favorites, visible, feed, onChoose, onToggleFavorite, onRefresh }: Props) {
  const container = useRef<HTMLDivElement>(null);
  const readout = useRef<HTMLPreElement>(null);
  const priceChart = useRef<PriceChart | undefined>(undefined);
  const live = useRef<LiveChart | undefined>(undefined);
  const indicators = useRef(chart.indicators);
  indicators.current = chart.indicators;
  const prices = useStore(feed.prices);
  const streamState = useStore(feed.status);
  const series = bars.status === "ok" ? candles(bars.value.bars) : [];
  const window = series.length === 0 ? undefined : visibleWindow(chart.range, series.at(-1)!.time);
  useEffect(() => {
    priceChart.current = createPriceChart(container.current!, readout.current!);
  }, []);
  useEffect(() => {
    if (bars.status !== "ok") {
      live.current = undefined;
      priceChart.current?.clear();
      return;
    }
    const { timeframe, iex_from: iexFrom } = bars.value;
    priceChart.current?.setBars(series, volumes(bars.value.bars, timeframe, iexFrom));
    priceChart.current?.showWindow(window);
    const state = startLive(timeframe, bars.value.bars, bars.value.end);
    live.current = { symbol: bars.value.symbol, iexFrom, state, candles: series.map((candle, index) => ({ ...candle, volume: bars.value.bars[index]!.volume })), dirty: new Set(), frame: undefined };
  }, [bars]);
  useEffect(
    () =>
      feed.onChart((event) => {
        const current = live.current;
        const chartApi = priceChart.current;
        if (current === undefined || chartApi === undefined || !receive(current, event)) {
          return;
        }
        current.frame ??= requestAnimationFrame(() => {
          if (live.current === current) {
            drawLive(current, chartApi, indicators.current);
          }
        });
      }),
    [feed],
  );
  useEffect(() => {
    const markers = bars.status === "ok" && orders.status === "ok" ? fillMarkers(orders.value.orders, series.map((candle) => candle.time), toSeconds(bars.value.end)) : [];
    priceChart.current?.setMarkers(markers);
  }, [bars, orders]);
  useEffect(() => priceChart.current?.setKind(chart.kind), [chart.kind]);
  useEffect(() => {
    priceChart.current?.setOverlays(overlaysFor(chart.indicators, live.current?.candles ?? series));
  }, [bars, chart.indicators]);
  const livePrice = prices.get(chart.symbol);
  useEffect(() => {
    priceChart.current?.setPosition(positionLine(account.status === "ok" ? account.value : undefined, chart.symbol, livePrice));
  }, [account, chart.symbol, livePrice]);
  useEffect(() => {
    if (visible) {
      priceChart.current?.showWindow(window);
    }
  }, [visible]);
  const status = chartStatus(bars, orders);
  const empty = emptyChartMessage(bars);
  const pick = (symbol: string) => onChoose({ symbol });
  return (
    <section id="chart-panel" class="panel">
      <div id="chart-form">
        <SymbolPicker symbol={chart.symbol} assets={assets} favorites={favorites} onPick={pick} onToggleFavorite={onToggleFavorite} />
        <div class="segmented" role="group" aria-label="range">
          {ranges.map((range) => (
            <button key={range} type="button" aria-pressed={chart.range === range} onClick={() => onChoose({ range })}>
              {range}
            </button>
          ))}
        </div>
        <select id="chart-timeframe" aria-label="timeframe" value={chart.timeframe} onChange={(event) => onChoose({ timeframe: event.currentTarget.value as Timeframe })}>
          {rangeSpecs[chart.range].allowed.map((timeframe) => (
            <option key={timeframe} value={timeframe}>
              {timeframe}
            </option>
          ))}
        </select>
        <div class="segmented" role="group" aria-label="chart type">
          {chartKinds.map((kind) => (
            <button key={kind} type="button" aria-pressed={chart.kind === kind} onClick={() => onChoose({ kind })}>
              {kind}
            </button>
          ))}
        </div>
        <button type="button" onClick={onRefresh}>
          refresh
        </button>
        <span id="chart-status" class={status.kind}>
          {status.text}
        </span>
        {streamState === undefined ? null : (
          <span id="stream-status" class={streamState === "live" ? "live" : "muted"}>
            {streamText(streamState)}
          </span>
        )}
      </div>
      <FavoritesRow favorites={favorites} symbol={chart.symbol} onPick={pick} />
      <IndicatorControls chart={chart} onChoose={onChoose} />
      <pre id="chart-readout" class="muted" ref={readout} />
      <div id="chart-frame">
        <div id="chart" ref={container} />
        {empty === undefined ? null : (
          <div id="chart-empty" class={bars.status === "error" ? "error" : "muted"}>
            {empty}
          </div>
        )}
      </div>
      <div id="chart-time-label" class="muted">
        time (UTC)
      </div>
    </section>
  );
}

function overlaysFor(chosen: Indicator[], series: Candle[]): Overlay[] {
  return chosen.map((indicator, index) => ({
    label: indicatorLabel(indicator),
    color: palette.overlays[index % palette.overlays.length]!,
    points: indicatorPoints(indicator, series),
  }));
}

function receive(current: LiveChart, event: ChartEvent): boolean {
  const timeframe = current.state.timeframe;
  if (event.kind === "trade") {
    if (event.trade.symbol !== current.symbol) {
      return false;
    }
    const trade = toLiveTrade(event.trade);
    current.state = applyTrade(current.state, trade);
    current.dirty.add(bucketStart(trade.time, timeframe));
    return true;
  }
  if (event.bar.symbol !== current.symbol) {
    return false;
  }
  const bar = toLiveBar(event.bar);
  current.state = applyMinuteBar(current.state, bar);
  current.dirty.add(bucketStart(bar.time, timeframe));
  return true;
}

function drawLive(current: LiveChart, chartApi: PriceChart, chosen: Indicator[]): void {
  current.frame = undefined;
  const timeframe = current.state.timeframe;
  const buckets = [...current.dirty].sort((left, right) => left - right);
  current.dirty.clear();
  for (const bucket of buckets) {
    const candle = liveCandle(current.state, bucket);
    if (candle === undefined) {
      continue;
    }
    current.candles = upsertCandle(current.candles, candle);
    const closes = current.candles.map((existing) => existing.close);
    const index = current.candles.findIndex((existing) => existing.time === bucket);
    const overlayValues = chosen.map((indicator) => indicatorValues(indicator, closes)[index]);
    if (!chartApi.updateCandle(candle, liveVolume(candle, timeframe, current.iexFrom), overlayValues)) {
      chartApi.setBars(current.candles, current.candles.map((existing) => liveVolume(existing, timeframe, current.iexFrom)));
      chartApi.setOverlays(overlaysFor(chosen, current.candles));
    }
  }
}

function IndicatorControls({ chart, onChoose }: Pick<Props, "chart" | "onChoose">) {
  const [type, setType] = useState<IndicatorType>("sma");
  const [period, setPeriod] = useState("20");
  const add = (event: Event) => {
    event.preventDefault();
    onChoose({ indicators: addIndicator(chart.indicators, { type, period: Number(period) }) });
  };
  const full = chart.indicators.length >= maxIndicators;
  return (
    <form id="chart-indicators" onSubmit={add}>
      <span class="muted">indicators</span>
      {chart.indicators.map((indicator, index) => (
        <span key={indicatorLabel(indicator)} class="chip" style={{ "--chip-color": palette.overlays[index % palette.overlays.length] }}>
          {indicatorLabel(indicator)}
          <button type="button" aria-label={`remove ${indicatorLabel(indicator)}`} onClick={() => onChoose({ indicators: removeIndicator(chart.indicators, indicator) })}>
            ×
          </button>
        </span>
      ))}
      <select aria-label="indicator type" value={type} disabled={full} onChange={(event) => setType(event.currentTarget.value as IndicatorType)}>
        {indicatorTypes.map((option) => (
          <option key={option} value={option}>
            {option.toUpperCase()}
          </option>
        ))}
      </select>
      <input
        type="number"
        aria-label="indicator period"
        min={minPeriod}
        max={maxPeriod}
        step={1}
        required
        disabled={full}
        value={period}
        onInput={(event) => setPeriod(event.currentTarget.value)}
      />
      <button type="submit" disabled={full} title={full ? `at most ${maxIndicators} indicators` : undefined}>
        add
      </button>
    </form>
  );
}
