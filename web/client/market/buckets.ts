import type { Timeframe } from "../../shared/api.ts";

const bucketSeconds: Partial<Record<Timeframe, number>> = { "1Min": 60, "5Min": 300, "15Min": 900, "1Hour": 3600 };
const newYorkParts = new Intl.DateTimeFormat("en-US", { timeZone: "America/New_York", year: "numeric", month: "numeric", day: "numeric", hour: "numeric", hourCycle: "h23" });
const newYorkOffsetsHours = [4, 5];

function newYorkDate(seconds: number): { year: number; month: number; day: number; hour: number } {
  const parts = Object.fromEntries(newYorkParts.formatToParts(new Date(seconds * 1000)).map((part) => [part.type, Number(part.value)]));
  return { year: parts.year!, month: parts.month!, day: parts.day!, hour: parts.hour! };
}

export function bucketStart(seconds: number, timeframe: Timeframe): number {
  const width = bucketSeconds[timeframe];
  if (width !== undefined) {
    return Math.floor(seconds / width) * width;
  }
  const local = newYorkDate(seconds);
  const midnights = newYorkOffsetsHours.map((offset) => Date.UTC(local.year, local.month - 1, local.day, offset) / 1000);
  return midnights.find((candidate) => newYorkDate(candidate).hour === 0) ?? midnights[0]!;
}

export function iexVolume(time: number, timeframe: Timeframe, iexFrom: number | undefined): boolean {
  return iexFrom !== undefined && time >= bucketStart(iexFrom, timeframe);
}
