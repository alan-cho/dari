import { useEffect, useMemo, useState } from "preact/hooks";
import type { AssetsResponse } from "../../shared/api.ts";
import { assetsNote, moveHighlight, pickedSymbol, searchAssets } from "../market/assets.ts";
import type { Loadable } from "../state/loadable.ts";

type Props = {
  symbol: string;
  assets: Loadable<AssetsResponse>;
  favorites: string[];
  onPick: (symbol: string) => void;
  onToggleFavorite: (symbol: string) => void;
};

const listId = "symbol-matches";

export function SymbolPicker({ symbol, assets, favorites, onPick, onToggleFavorite }: Props) {
  const [typed, setTyped] = useState(symbol);
  const [open, setOpen] = useState(false);
  const [highlighted, setHighlighted] = useState<number | undefined>(undefined);
  const [refused, setRefused] = useState(false);
  useEffect(() => setTyped(symbol), [symbol]);
  const listed = assets.status === "ok" ? assets.value.assets : [];
  const matches = useMemo(() => searchAssets(listed, typed), [listed, typed]);
  const note = refused ? `"${typed.trim()}" is not a symbol` : assetsNote(assets);
  const pick = (chosen: string | undefined) => {
    if (chosen === undefined) {
      setRefused(true);
      return;
    }
    setOpen(false);
    setHighlighted(undefined);
    setTyped(chosen);
    onPick(chosen);
  };
  const keyDown = (event: KeyboardEvent) => {
    switch (event.key) {
      case "ArrowDown":
      case "ArrowUp":
        event.preventDefault();
        setOpen(true);
        setHighlighted(moveHighlight(highlighted, event.key === "ArrowDown" ? 1 : -1, matches.length));
        return;
      case "Escape":
        setOpen(false);
        setHighlighted(undefined);
        return;
      case "Enter":
        event.preventDefault();
        pick(pickedSymbol(typed, matches, open ? highlighted : undefined));
    }
  };
  const starred = favorites.includes(symbol);
  return (
    <div class="symbol-picker">
      <div class="symbol-field">
        <input
          id="chart-symbol"
          role="combobox"
          aria-label="symbol"
          aria-autocomplete="list"
          aria-expanded={open && matches.length > 0}
          aria-controls={listId}
          aria-activedescendant={open && highlighted !== undefined ? `${listId}-${highlighted}` : undefined}
          placeholder="symbol or name"
          autocomplete="off"
          spellcheck={false}
          value={typed}
          onInput={(event) => {
            setTyped(event.currentTarget.value);
            setOpen(true);
            setHighlighted(undefined);
            setRefused(false);
          }}
          onFocus={(event) => event.currentTarget.select()}
          onBlur={() => setOpen(false)}
          onKeyDown={keyDown}
        />
        <button
          type="button"
          class={starred ? "star starred" : "star"}
          aria-pressed={starred}
          aria-label={starred ? `remove ${symbol} from favorites` : `add ${symbol} to favorites`}
          disabled={symbol === ""}
          onClick={() => onToggleFavorite(symbol)}
        >
          {starred ? "★" : "☆"}
        </button>
        {open && matches.length > 0 ? (
          <ul id={listId} role="listbox" class="symbol-matches">
            {matches.map((asset, index) => (
              <li
                key={asset.symbol}
                id={`${listId}-${index}`}
                role="option"
                aria-selected={index === highlighted}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => pick(asset.symbol)}
              >
                <span class="match-symbol">{asset.symbol}</span>
                <span class="match-name">{asset.name}</span>
                <span class="match-exchange muted">{asset.exchange}</span>
                <button
                  type="button"
                  class={favorites.includes(asset.symbol) ? "star starred" : "star"}
                  aria-label={`toggle ${asset.symbol} as a favorite`}
                  onClick={(event) => {
                    event.stopPropagation();
                    onToggleFavorite(asset.symbol);
                  }}
                >
                  {favorites.includes(asset.symbol) ? "★" : "☆"}
                </button>
              </li>
            ))}
          </ul>
        ) : null}
      </div>
      {note === undefined ? null : <span class={refused ? "picker-note error" : "picker-note muted"}>{note}</span>}
    </div>
  );
}

export function FavoritesRow({ favorites, symbol, onPick }: { favorites: string[]; symbol: string; onPick: (symbol: string) => void }) {
  if (favorites.length === 0) {
    return null;
  }
  return (
    <div id="chart-favorites" role="group" aria-label="favorites">
      <span class="muted">favorites</span>
      {favorites.map((favorite) => (
        <button key={favorite} type="button" aria-pressed={favorite === symbol} onClick={() => onPick(favorite)}>
          {favorite}
        </button>
      ))}
    </div>
  );
}
