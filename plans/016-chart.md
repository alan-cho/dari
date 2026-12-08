# Plan: Chart

Status: `DRAFT`

Date: 2026-12-07

## Goal

Make the chart the center of the Trade tab. Let the user pick any tradable symbol from a searchable list, keep favorites in the browser, label the axes, choose ranges with presets, switch between candles and a line, see the held position's entry price, and draw simple indicators.

**Redesign pending:** this draft was written before plan 015 moved the web client to Preact. Its web design (form submit, `textContent` rows, `#chart-symbol`) must be redone on the Preact shell, and the range presets, line toggle, position line, and indicators designed, in this plan's own review after plan 015. The Go side (asset list, cache) still stands.

## Out of Scope

- Saving favorites anywhere but the browser's `localStorage`: no server route, file, or Alpaca watchlist (chosen by the user)
- Letting the agent or the CLI see favorites
- OTC symbols, options, crypto, and anything that is not a tradable US equity or ETF on a listed exchange (plan 011)
- Fundamentals, news, sectors, or screening filters in the picker: it searches symbol and name only
- Strategy reports: plan 018
- Any change to the model's tools or prompt

## Context

- *Initial problem:* the chart's symbol field is a bare text input (`web/client/index.html` `#chart-symbol`, read in `web/client/panels/dashboard.ts`). The user must already know the ticker. The page opens with no symbol, so the chart starts empty with no price or time ticks. The user reported "no values listed on the x and y axis" and attached the chart panel from their browser: its status read "enter a symbol to chart it", so no symbol was loaded and the scales had no data to tick. When a symbol is loaded, the headless-Chrome screenshots taken while building plan 014 (not committed) showed price ticks on the right and date ticks along the bottom, but no axis titles, units, or time zone.
- *Currently built:*
  - `market.Broker` (`harness/market/broker.go`) has `Clock`, `Bars`, `Quote`, `Account`, `PlaceOrder`, `CancelOrder`, and `Orders` (plan 014). It has no list of symbols.
  - The Alpaca adapter (`harness/market/alpaca.go`) calls the trading API with a 30-second timeout. The fixture (`harness/market/fixture.go`) holds bars per symbol in `FixtureData.Bars`. The market fixture has two symbols, `ACME` and `BOLT`.
  - Read routes live in `harness/server/reads.go` behind `server.Reads`. Without a broker they return `TOOL_UNAVAILABLE`, and broker failures return `BROKER_REQUEST`.
  - `tools.parseSymbol` accepts `^[A-Z.]{1,10}$` through the unexported `symbolPattern` (`harness/tools/input.go`). `tools` imports `market`, so `market` cannot import it.
  - `web/client/main.ts` calls `dashboard.refresh()` as soon as the page loads. The symbol field sits inside `<form id="chart-form">`, whose `submit` charts the field's value (`web/client/panels/dashboard.ts`).
  - The web client has no `localStorage` use. Its pure transforms live in `web/client/market/`, tested with `bun test` (plan 014).
  - The chart (`web/client/panels/chart.ts`) uses `lightweight-charts` 5.3, which draws ticks on the price and time scales but has no axis-title option. It ships `createTextWatermark(pane, …)`, which draws text inside a pane.
  - The Alpaca client timeout is 30 s (`alpacaTimeout`, `harness/market/alpaca.go`).
- *Measured (2026-12-07, paper account):* `GET /v2/assets?status=active&asset_class=us_equity` returned 14,464 assets: 6.5 MB, in 1.4 s. 13,536 are tradable. Of those, 310 are on `OTC` and 13,226 on listed exchanges (NASDAQ, NYSE, ARCA, BATS, AMEX, TXSE). Every symbol matches `^[A-Z.]{1,10}$`; preferred shares use dots, such as `RLJ.PRA`. Trimmed to symbol, name, and exchange, the tradable listed set is about 1.2 MB of JSON. Daily SIP bars from 2026-09-01 to 2026-12-01 came back empty for the OTC symbol `RYCEY` and full for `AAPL`.
- *Missing:* a symbol list route, a cache so each page load does not pull 6.5 MB from Alpaca, a searchable picker, browser-stored favorites, a default symbol, and axis labels.

## Design

### Flow

```
 Browser
   (1) on load: GET /market/assets ──► Bun proxy ──► Go server
   Go server:
     (2) cache hit (younger than 24 h) ──► returns the cached list
     (3) cache miss or stale ──► Broker.Assets ──► keeps tradable, non-OTC, symbol-pattern matches
                                 ──► stores {assets, fetched_at} in memory ──► returns it
     (4) broker fails with a stale entry ──► returns the stale entry, marked stale
   Browser:
     (5) keeps the list in memory; favorites come from localStorage "dari.favorites"
     (6) picks the first symbol: first favorite, else SPY if listed, else the first listed symbol
     (7) the picker filters the list as the user types; picking a symbol charts it
     (8) the star toggles a favorite and writes localStorage; the favorites row charts one in one click
```

### Go

- **Broker.** `Assets(ctx) ([]market.Asset, error)`, where `Asset{Symbol, Name, Exchange}`.
  - The symbol pattern moves to `market.ValidSymbol(symbol) bool`, and `tools.parseSymbol` uses it, so the tools and the asset list accept the same symbols.
  - Alpaca calls `GET /v2/assets?status=active&asset_class=us_equity`. It keeps tradable assets that are not on `OTC` and pass `market.ValidSymbol`, sorted by symbol.
  - `market.Asset` has JSON tags `symbol`, `name`, `exchange`, mirrored in `web/shared/api.ts`.
  - The fixture lists the symbols in its bars, each with its own symbol as the name and `FIXTURE` as the exchange.
- **Cache.** `server.assetCache` holds the last list, when it was fetched, and when a failed fetch may be retried, behind a mutex.
  - A pure `assetsAction(entry, now)` returns `serve` or `fetch`: fetch when there is no list, or the list is older than 24 hours and no retry wait is pending.
  - A failed fetch sets a 5-minute retry wait. While it lasts, requests get the old list with `stale: true` at once, without calling the broker. With no list at all, the request returns `BROKER_REQUEST`.
  - The fetch runs with `context.WithoutCancel` and its own 30-second limit, so a reloaded page that cancels its request does not abort the fill. The mutex is held during the fetch, so concurrent misses fetch once.
- **Route.** `GET /market/assets` returns `{assets, fetched_at, stale}`. Without a broker it returns `TOOL_UNAVAILABLE`, as the other read routes do. `api.MarketAssetsPath` is added in `harness/api/client.go` and `web/shared/api.ts`.

### Web

- **Pure transforms** (`web/client/market/`, with `bun test`):
  - `searchAssets(assets, query, limit)`: an empty query returns nothing. Matches rank as an exact symbol, then a symbol prefix, then a word in the name starting with the query, then the name containing it. Ties sort by symbol. The query ignores case and surrounding spaces. At most `limit` results (50).
  - `parseFavorites(raw)`: a JSON array of strings, uppercased, deduplicated, and kept to the symbol pattern. Anything else returns `[]`.
  - `toggleFavorite(favorites, symbol)`: adds a symbol to the end, or removes it.
  - `initialSymbol(favorites, assets)`: the first favorite; else, with no list yet or a failed one, `SPY`; else `SPY` if listed; else the first listed symbol.
  - `pickedSymbol(typed, matches, highlighted)`: the highlighted match if one is highlighted, else the typed text. No row is highlighted when the list opens, so "SP" then Enter charts `SP`; Down then Enter charts the first match.
- **Favorites store** (`web/client/panels/favorites.ts`): reads and writes `localStorage["dari.favorites"]`. A read or write that throws (storage disabled, quota) keeps favorites in memory for the session and shows "favorites will not be saved" once.
- **Picker.** The symbol field becomes a combobox: typing opens a list of matches with symbol, name, exchange, and a star. Up and Down move the highlight, Escape closes the list, and clicking a row charts it. On Enter, the keydown handler writes `pickedSymbol` into the field before the form submits. A typed symbol that is not in the list (a new listing, or the list failed to load) is still charted, as today. Rows use `textContent`, since names come from the broker.
  - A stale list shows "symbol list from <date>; the broker is not answering" under the picker. A failed list shows "symbol list unavailable: <error>; type a symbol".
- **Startup order.** Favorites are read synchronously. If one exists, the chart loads it at once. Otherwise the page waits for the asset list (or its failure) and then applies `initialSymbol`. Either way, the field is filled only while it is still empty, so a symbol the user typed in the meantime wins.
- **Favorites row.** Under the picker, one chip per favorite; clicking a chip charts it. A star button beside the picker toggles the charted symbol.
- **Axes.**
  - "price (USD)" and "volume" are `createTextWatermark` labels in the top-left corner of their panes, so they follow pane resizes with no layout code. "time (UTC)" is static text under the chart.
  - The chart always opens on a symbol (`initialSymbol`). When it has no bars (no symbol yet, a failed load, or no data for the timeframe), a centered message over the grid says why and to pick a symbol, so an empty grid is never left unexplained.

## Pattern

- [Cache-Aside](https://learn.microsoft.com/en-us/azure/architecture/patterns/cache-aside): the server loads the asset list from the broker on a miss, keeps it for 24 hours, and serves a stale copy when the broker is down. The broker stays the source of truth.
- No eval is needed: no tool, prompt, or tool result changes. `go test ./harness/tools` confirms that the `Broker` interface and symbol-pattern changes leave the tools unchanged.
- Plan 014's Gateway Routing and Anti-Corruption Layer carry over: the Bun proxy forwards the new route, and `market.Asset` hides Alpaca's 16-field asset JSON.

## Accepted Decisions

- 2026-12-07 - Favorites live in the browser's `localStorage`: chosen by the user; smallest change, no server state, and no broker writes.
- 2026-12-07 - The symbol list is tradable US equities and ETFs on listed exchanges, without OTC: the SIP feed the chart uses (plan 011) returned no bars for the OTC symbol `RYCEY` over three months, so OTC symbols would chart empty.
- 2026-12-07 - The server caches the list in memory for 24 hours: Alpaca's full list is 6.5 MB and takes 1.4 s, too much for every page load, and listings change daily at most.
- 2026-12-07 - The axes fix is a default symbol, an empty-chart message, and axis titles; tick colors stay: the user's screenshot showed an unloaded chart, not faint ticks.
- 2026-12-07 - The symbol pattern moves to `market.ValidSymbol`: `market` cannot import `tools` without an import cycle.
- 2026-12-07 - No row is highlighted when the picker opens, and Enter charts the highlighted row or else the typed text: ranking prefix matches alphabetically would otherwise turn "SP" into an unrelated symbol.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | "No label or tick numbers" may mean something other than what the plan fixes. | BLOCKING | MITIGATED | The user's attached panel showed no symbol loaded; the chart now opens on a symbol and explains an empty grid, and the axes get titles. |
| 2 | Each page load pulls 6.5 MB from Alpaca. | MINOR | MITIGATED | 24-hour in-memory cache, trimmed to about 1.2 MB. |
| 3 | Alpaca is down or rate-limited when the list is needed. | MINOR | MITIGATED | A stale list is served when one exists; otherwise the picker shows the error and typed symbols still chart. |
| 4 | OTC symbols chart empty. | MINOR | MITIGATED | Filtered out of the list. |
| 5 | `localStorage` is disabled, full, or holds malformed JSON. | MINOR | MITIGATED | `parseFavorites` returns `[]` on bad data; write failures keep favorites in memory with a one-time note. |
| 6 | Asset names come from the broker and could carry markup. | MINOR | MITIGATED | Rendered with `textContent`. |
| 7 | Rendering 13,226 rows makes the list slow. | MINOR | MITIGATED | `searchAssets` returns at most 50 and nothing for an empty query. |

| 8 | `market` cannot use `tools`' unexported symbol pattern without an import cycle. | BLOCKING | MITIGATED | `market.ValidSymbol`, used by `tools.parseSymbol`. |
| 9 | A cancelled first request aborts the 1.4 s fill, and every waiting request then fetches in turn. | MINOR | MITIGATED | The fetch ignores the request's cancellation and has its own 30-second limit. |
| 10 | While Alpaca hangs, every request waits up to 30 s before getting the stale list. | MINOR | MITIGATED | A failed fetch sets a 5-minute retry wait, during which the stale list is served at once; decided by the pure `assetsAction`. |
| 11 | The default symbol overwrites what the user typed during startup, or there is none when the list fails. | MINOR | MITIGATED | Favorites apply at once; the field is filled only while empty; the fallback is `SPY`. |
| 12 | Overlaid axis labels drift when the price scale or panes resize. | MINOR | MITIGATED | Pane labels use `createTextWatermark`; the time label is static text. |
| 13 | Enter on a highlighted row submits the typed text instead. | MINOR | MITIGATED | `pickedSymbol` is written into the field on keydown; no default highlight. |
| 14 | A stale or failed list gives the user no sign. | MINOR | MITIGATED | Named status lines under the picker. |
| 15 | Removing OTC drops 310 symbols for no reason if they do have bars. | MINOR | MITIGATED | Checked: SIP bars for the OTC symbol `RYCEY` came back empty. |
| 16 | The web design targets the plain-DOM page that plan 015 replaces, and the range presets, line toggle, position line, and indicators are not designed. | BLOCKING | OPEN | Redesign on the Preact shell in this plan's review, after plan 015. |
## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/016-chart.md` | NO |
| 2 | `market.ValidSymbol` used by `tools.parseSymbol`; `Broker.Assets` and `market.Asset` in the Alpaca and fixture adapters; the asset cache with `assetsAction` and `GET /market/assets`, with `api.MarketAssetsPath`. Tests: Alpaca filtering (untradable, OTC, bad symbol) and sorting with `httptest`; fixture symbols; `assetsAction` (fresh, old, retry wait); stale-on-error; no-list error; a cancelled caller does not abort the fill; the route body | NO |
| 3 | Web: proxy route and types; `searchAssets`, `parseFavorites`, `toggleFavorite`, `initialSymbol`, `pickedSymbol` with tests | NO |
| 4 | Web: picker combobox, list status lines, favorites store and row, star toggle, startup order and default symbol, empty-chart message, pane watermarks and time label. Run `make run:web` against the fixture and the paper account, and check in a browser at wide and narrow widths | NO |
| 5 | README: the picker, favorites, and the assets route | NO |
