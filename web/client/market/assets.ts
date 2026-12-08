import type { Asset, AssetsResponse } from "../../shared/api.ts";
import type { Loadable } from "../state/loadable.ts";
import { validSymbol } from "./symbol.ts";

export const searchLimit = 50;
export const fallbackSymbol = "SPY";

function matchRank(asset: Asset, query: string): number | undefined {
  const symbol = asset.symbol.toUpperCase();
  const name = asset.name.toUpperCase();
  if (symbol === query) {
    return 0;
  }
  if (symbol.startsWith(query)) {
    return 1;
  }
  if (name.split(/[^A-Z0-9]+/).some((word) => word.startsWith(query))) {
    return 2;
  }
  return name.includes(query) ? 3 : undefined;
}

export function searchAssets(assets: Asset[], query: string, limit = searchLimit): Asset[] {
  const wanted = query.trim().toUpperCase();
  if (wanted === "") {
    return [];
  }
  return assets
    .flatMap((asset) => {
      const rank = matchRank(asset, wanted);
      return rank === undefined ? [] : [{ asset, rank }];
    })
    .sort((left, right) => left.rank - right.rank || left.asset.symbol.localeCompare(right.asset.symbol))
    .slice(0, limit)
    .map((match) => match.asset);
}

export function pickedSymbol(typed: string, matches: Asset[], highlighted: number | undefined): string | undefined {
  if (highlighted !== undefined && matches[highlighted] !== undefined) {
    return matches[highlighted].symbol;
  }
  const wanted = typed.trim().toUpperCase();
  if (wanted === "") {
    return undefined;
  }
  if (matches.some((asset) => asset.symbol === wanted)) {
    return wanted;
  }
  const typingSymbol = matches.some((asset) => asset.symbol.startsWith(wanted));
  if (!typingSymbol && matches[0] !== undefined) {
    return matches[0].symbol;
  }
  return validSymbol(wanted) ? wanted : undefined;
}

export function initialSymbol(saved: string, favorites: string[], assets: Loadable<AssetsResponse>): string | undefined {
  if (saved !== "") {
    return saved;
  }
  if (favorites[0] !== undefined) {
    return favorites[0];
  }
  switch (assets.status) {
    case "idle":
      return undefined;
    case "error":
      return fallbackSymbol;
    case "ok": {
      const listed = assets.value.assets;
      return listed.some((asset) => asset.symbol === fallbackSymbol) ? fallbackSymbol : (listed[0]?.symbol ?? fallbackSymbol);
    }
  }
}

const noBroker = "TOOL_UNAVAILABLE";

export function assetsNote(assets: Loadable<AssetsResponse>): string | undefined {
  if (assets.status === "error") {
    return assets.code === noBroker ? undefined : `symbol list unavailable: ${assets.message}; type a symbol`;
  }
  if (assets.status === "ok" && assets.value.stale) {
    return `symbol list from ${assets.value.fetched_at.slice(0, 10)}; the broker is not answering`;
  }
  return undefined;
}

export function moveHighlight(highlighted: number | undefined, step: 1 | -1, count: number): number | undefined {
  if (count === 0) {
    return undefined;
  }
  if (highlighted === undefined) {
    return step === 1 ? 0 : undefined;
  }
  const next = highlighted + step;
  return next < 0 ? undefined : Math.min(next, count - 1);
}
