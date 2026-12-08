import { useEffect, useRef, useState } from "preact/hooks";
import type { Account, AssetsResponse, BarsResponse, OrderView, Timeframe } from "../../shared/api.ts";
import { candles, toSeconds, volumes } from "../market/candles.ts";
import { addIndicator, indicatorLabel, indicatorPoints, indicatorTypes, maxIndicators, maxPeriod, minPeriod, removeIndicator, type IndicatorType } from "../market/indicators.ts";
import { fillMarkers } from "../market/markers.ts";
import { positionLine } from "../market/position.ts";
import { ranges, rangeSpecs, visibleWindow } from "../market/ranges.ts";
import { createPriceChart, type PriceChart } from "../panels/chart.ts";
import { palette } from "../panels/palette.ts";
import { chartKinds, type ChartView } from "../state/chartView.ts";
import { chartStatus, emptyChartMessage } from "../state/dashboard.ts";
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
  onChoose: (change: Partial<ChartView>) => void;
  onToggleFavorite: (symbol: string) => void;
  onRefresh: () => void;
};

export function ChartPanel({ chart, bars, orders, account, assets, favorites, visible, onChoose, onToggleFavorite, onRefresh }: Props) {
  const container = useRef<HTMLDivElement>(null);
  const readout = useRef<HTMLPreElement>(null);
  const priceChart = useRef<PriceChart | undefined>(undefined);
  const series = bars.status === "ok" ? candles(bars.value.bars) : [];
  const window = series.length === 0 ? undefined : visibleWindow(chart.range, series.at(-1)!.time);
  useEffect(() => {
    priceChart.current = createPriceChart(container.current!, readout.current!);
  }, []);
  useEffect(() => {
    if (bars.status !== "ok") {
      priceChart.current?.clear();
      return;
    }
    priceChart.current?.setBars(series, volumes(bars.value.bars));
    priceChart.current?.showWindow(window);
  }, [bars]);
  useEffect(() => {
    const markers = bars.status === "ok" && orders.status === "ok" ? fillMarkers(orders.value.orders, series.map((candle) => candle.time), toSeconds(bars.value.end)) : [];
    priceChart.current?.setMarkers(markers);
  }, [bars, orders]);
  useEffect(() => priceChart.current?.setKind(chart.kind), [chart.kind]);
  useEffect(() => {
    const overlays = chart.indicators.map((indicator, index) => ({
      label: indicatorLabel(indicator),
      color: palette.overlays[index % palette.overlays.length]!,
      points: indicatorPoints(indicator, series),
    }));
    priceChart.current?.setOverlays(overlays);
  }, [bars, chart.indicators]);
  useEffect(() => {
    priceChart.current?.setPosition(positionLine(account.status === "ok" ? account.value : undefined, chart.symbol));
  }, [account, chart.symbol]);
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
