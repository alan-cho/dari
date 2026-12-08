import { validSymbol } from "./symbol.ts";

export const favoritesKey = "dari.favorites";

export function parseFavorites(raw: string | null): string[] {
  if (raw === null) {
    return [];
  }
  try {
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) {
      return [];
    }
    const symbols = parsed.flatMap((entry) => (typeof entry === "string" ? [entry.trim().toUpperCase()] : [])).filter(validSymbol);
    return [...new Set(symbols)];
  } catch {
    return [];
  }
}

export function toggleFavorite(favorites: string[], symbol: string): string[] {
  return favorites.includes(symbol) ? favorites.filter((favorite) => favorite !== symbol) : [...favorites, symbol];
}
