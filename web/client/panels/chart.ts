import {
  CandlestickSeries,
  ColorType,
  createChart,
  createSeriesMarkers,
  CrosshairMode,
  HistogramSeries,
  type CandlestickData,
  type IChartApi,
  type ISeriesApi,
  type ISeriesMarkersPluginApi,
  type MouseEventParams,
  type SeriesMarker,
  type Time,
  type UTCTimestamp,
} from "lightweight-charts";
import type { Candle, VolumeBar } from "../market/candles.ts";
import type { FillMarker } from "../market/markers.ts";
import { palette } from "./palette.ts";

export type PriceChart = {
  show(candles: Candle[], volumes: VolumeBar[], markers: FillMarker[]): void;
  clear(): void;
  fit(): void;
};

export function createPriceChart(container: HTMLElement, readout: HTMLElement): PriceChart {
  const chart = createChart(container, {
    autoSize: true,
    layout: {
      background: { type: ColorType.Solid, color: palette.surface },
      textColor: palette.textSecondary,
      fontFamily: palette.font,
      attributionLogo: false,
      panes: { separatorColor: palette.grid },
    },
    grid: { vertLines: { color: palette.grid }, horzLines: { color: palette.grid } },
    crosshair: { mode: CrosshairMode.Normal },
    rightPriceScale: { borderColor: palette.grid },
    timeScale: { borderColor: palette.grid, timeVisible: true, rightOffsetPixels: 96 },
  });
  const prices = chart.addSeries(CandlestickSeries, {
    upColor: palette.up, downColor: palette.down, wickUpColor: palette.up, wickDownColor: palette.down, borderVisible: false,
  });
  const volume = chart.addSeries(HistogramSeries, { priceFormat: { type: "volume" }, priceLineVisible: false, lastValueVisible: false }, 1);
  chart.panes()[0]?.setStretchFactor(4);
  chart.panes()[1]?.setStretchFactor(1);
  const fills = createSeriesMarkers(prices, []);
  chart.subscribeCrosshairMove((event) => showReadout(readout, event, prices, volume));
  return {
    show: (candles, volumes, markers) => show(chart, prices, volume, fills, candles, volumes, markers),
    fit: () => chart.timeScale().fitContent(),
    clear: () => {
      prices.setData([]);
      volume.setData([]);
      fills.setMarkers([]);
      readout.textContent = "";
    },
  };
}

function show(
  chart: IChartApi,
  prices: ISeriesApi<"Candlestick">,
  volume: ISeriesApi<"Histogram">,
  fills: ISeriesMarkersPluginApi<Time>,
  candles: Candle[],
  volumes: VolumeBar[],
  markers: FillMarker[],
): void {
  prices.setData(candles.map((candle) => ({ ...candle, time: candle.time as UTCTimestamp })));
  volume.setData(volumes.map((bar) => ({ time: bar.time as UTCTimestamp, value: bar.value, color: bar.rising ? palette.upMuted : palette.downMuted })));
  fills.setMarkers(markers.map(toSeriesMarker));
  chart.timeScale().fitContent();
}

function toSeriesMarker(marker: FillMarker): SeriesMarker<Time> {
  const buy = marker.side === "buy";
  return {
    time: marker.time as UTCTimestamp,
    position: buy ? "belowBar" : "aboveBar",
    shape: buy ? "arrowUp" : "arrowDown",
    color: buy ? palette.up : palette.down,
    text: marker.text,
    size: 1,
  };
}

function showReadout(readout: HTMLElement, event: MouseEventParams<Time>, prices: ISeriesApi<"Candlestick">, volume: ISeriesApi<"Histogram">): void {
  const candle = event.seriesData.get(prices) as CandlestickData<Time> | undefined;
  if (event.time === undefined || candle === undefined) {
    readout.textContent = "";
    return;
  }
  const bar = event.seriesData.get(volume) as { value?: number } | undefined;
  const time = new Date((event.time as number) * 1000).toISOString().replace("T", " ").slice(0, 16);
  const values = [`O ${candle.open}`, `H ${candle.high}`, `L ${candle.low}`, `C ${candle.close}`, `V ${bar?.value ?? 0}`];
  readout.textContent = `${time} UTC  ${values.join("  ")}`;
}
