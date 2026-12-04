import type { Bar } from "../../shared/api.ts";

export type Candle = {
  time: number;
  open: number;
  high: number;
  low: number;
  close: number;
};

export type VolumeBar = {
  time: number;
  value: number;
  rising: boolean;
};

export function toSeconds(iso: string): number {
  return Math.floor(Date.parse(iso) / 1000);
}

export function candles(bars: Bar[]): Candle[] {
  return bars.map((bar) => ({ time: toSeconds(bar.time), open: bar.open, high: bar.high, low: bar.low, close: bar.close }));
}

export function volumes(bars: Bar[]): VolumeBar[] {
  return bars.map((bar) => ({ time: toSeconds(bar.time), value: bar.volume, rising: bar.close >= bar.open }));
}
