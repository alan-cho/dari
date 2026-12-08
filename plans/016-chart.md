# Plan: Chart

Status: `COMPLETE`

Date: 2026-12-07

## Goal

Make the chart the center of the Trade tab. Let the user pick any tradable symbol from a searchable list, keep favorites in the browser, label the axes, choose ranges with presets, switch between candles and a line, see the held position's entry price, and draw SMA and EMA overlays.

## Out of Scope

- Saving favorites or the chart view anywhere but the browser's `localStorage`: no server route, file, or Alpaca watchlist (chosen by the user)
- Letting the agent or the CLI see favorites or the chart view
- OTC symbols, options, crypto, and anything that is not a tradable US equity or ETF on a listed exchange (plan 011)
- Fundamentals, news, sectors, or screening filters in the picker: it searches symbol and name only
- Indicators other than SMA and EMA: Bollinger Bands, RSI, VWAP, and separate indicator panes (chosen by the user)
- Drawing tools, multiple charts, or comparing symbols
- Account features: P&L, equity curve, order filters, and click to chart from the account tab (plan 017)
- Strategy reports: plan 018
- Any change to the model's tools, prompt, or tool results

## Context

- *Initial problem:* the chart's symbol field is a bare text input (`#chart-symbol` in `web/client/components/ChartPanel.tsx`). The user must already know the ticker. The app starts with `chart: { symbol: "", timeframe: "1Day" }` (`web/client/state/app.ts`), so the chart opens empty. The user reported "no values listed on the x and y axis" and attached the chart panel from their browser. Its status read "enter a symbol to chart it" (`chartStatus`, `web/client/state/dashboard.ts`), so no symbol was loaded and the scales had no data to tick. With a symbol loaded, the headless-Chrome screenshots taken while building plan 014 (not committed) showed price ticks on the right and date ticks along the bottom, but no axis titles or time zone.
- *Currently built (Go):*
  - `market.Broker` (`harness/market/broker.go`) has `Clock`, `Bars`, `Quote`, `Account`, `PlaceOrder`, `CancelOrder`, and `Orders`. It has no list of symbols.
  - The Alpaca adapter (`harness/market/alpaca.go`) calls the trading API through an `http.Client` with a 30-second timeout (`alpacaTimeout`). When bars pass `MaxRows`, it keeps the first `MaxRows` rows from the start (`bars[:request.MaxRows]`), so a truncated chart lacks the most recent bars.
  - The fixture (`harness/market/fixture.go`) holds bars per symbol and a fixed `Clock` from its JSON (`evals/suites/market/fixture/fixture.json`). It has two symbols, `ACME` and `BOLT`, and no `SPY`. It has daily bars only (`evals/suites/market/fixture/bars/ACME_1Day.csv`, `BOLT_1Day.csv`); any other timeframe returns `ErrNoData` (`selectBars`), which the route returns as `BROKER_REQUEST`. Short positions carry a negative `qty` in the fixture and in Alpaca. Its clock's `now` is `2026-06-01T20:30:00Z`, and the last daily bar is `2026-06-01T04:00:00Z`. `latestQuote` takes the latest bar at or before `now` across all timeframes, so intraday bars would set the quote, and with it the fill price. The market eval cases (`evals/suites/market/cases.jsonl`) read `ACME_1Day.csv` and `BOLT_1Day.csv`. The Go golden test (`harness/tools/golden_test.go`) builds its own fixture, not this one. Its clock is not the browser's clock, so a start date computed in the browser can fall after the fixture's data.
  - `GET /market/bars` (`chartBars`, `harness/server/reads.go`) reads `symbol`, `timeframe`, `start`, and `end`. `tools.ParseChartRequest` (`harness/tools/chart.go`) defaults the start by timeframe: 2 days for `1Min`, 7 for `5Min`, 20 for `15Min`, 60 for `1Hour`, and one year for `1Day`. The end defaults to the broker clock's `now`. The route's `MaxBarRows` is the default setting, 10,000 (`harness/cmd/server/main.go`, `harness/agent/settings.go`).
  - Read routes sit behind `server.Reads`, which is passed by value (`chartBars`, `requireBroker`, `NewHandler`).
  - The Bun proxy (`web/server/proxy.ts`) does not pass the browser request's signal upstream, so a reloaded page does not cancel the Go request.
  - `App.refresh` dispatches each chart load when it arrives, with no check that it is still the current view. Without a broker they return `TOOL_UNAVAILABLE`, and broker failures return `BROKER_REQUEST`.
  - `tools.parseSymbol` accepts `^[A-Z.]{1,10}$` through the unexported `symbolPattern` (`harness/tools/input.go`). `tools` imports `market`, so `market` cannot import it.
- *Currently built (web, plan 015):*
  - `App.tsx` holds one reducer (`state/app.ts`). `chartChosen` merges a `Partial<ChartChoice>` (`symbol`, `timeframe`), and `choose` reloads the account and the chart. After each reply, `latestChartSymbol` (`market/symbol.ts`) switches the chart to the agent's last `bars` or `place_order` symbol.
  - `ChartPanel.tsx` is a form: the symbol input submits on Enter, and the timeframe select reloads on change. `panels/chart.ts` builds one `lightweight-charts` 5.3.0 chart with a candlestick series, a volume pane, fill markers (`createSeriesMarkers`), and a crosshair readout in UTC. `show` calls `fitContent()` on every load.
  - `state/storage.ts` exports `browserStorage`, which falls back to memory when `localStorage` throws. `useLayout` in `App.tsx` writes `dari.layout` through it and shows a one-time notice that says only layout changes are lost.
  - `Account.positions` carries `symbol`, `qty`, and `avg_entry_price` (`web/shared/api.ts`). The account reloads with the chart after every reply and every chart choice.
  - Preact escapes text in JSX, so names from the broker render as text.
  - `lightweight-charts` 5.3.0 ships `LineSeries`, `createPriceLine`, `setVisibleRange`, and `createTextWatermark` (checked in `node_modules/lightweight-charts/dist/typings.d.ts`). It has no axis-title option.
  - The Bun proxy (`web/server/main.ts`) forwards each route by name.
- *Measured (2026-12-07, paper account):* `GET /v2/assets?status=active&asset_class=us_equity` returned 14,464 assets: 6.5 MB, in 1.4 s. 13,536 are tradable. Of those, 310 are on `OTC` and 13,226 on listed exchanges (NASDAQ, NYSE, ARCA, BATS, AMEX, TXSE). Every symbol matches `^[A-Z.]{1,10}$`; preferred shares use dots, such as `RLJ.PRA`. Trimmed to symbol, name, and exchange, the tradable listed set is about 1.2 MB of JSON. Daily SIP bars from 2026-09-01 to 2026-12-01 came back empty for the OTC symbol `RYCEY` and full for `AAPL`.
- *Missing:* a symbol list route and its cache, a searchable picker, favorites, a saved chart view and an opening symbol, range presets, a line mode, a position line, SMA and EMA overlays, and axis labels.

## Design

### Flow

```
 Browser
   (1) on load: reads "dari.chart" and "dari.favorites"; GET /market/assets ──► Bun proxy ──► Go server
   Go server:
     (2) cache hit (younger than 24 h) ──► returns the cached list
     (3) cache miss or stale ──► Broker.Assets ──► keeps tradable, non-OTC, symbol-pattern matches
                                 ──► stores {assets, fetched_at} in memory ──► returns it
     (4) broker fails with a list in hand ──► returns the old list, marked stale
   Browser:
     (5) opening symbol: the saved view's symbol, else the first favorite, else (after the list) SPY if listed, else the first listed
     (6) the picker filters the list as the user types; picking a symbol charts it
     (7) a range preset sends GET /market/bars?symbol&timeframe&days ──► the server computes the start from the broker clock
     (8) the chart draws bars, volume, fills, the position line, and SMA/EMA overlays, and shows the preset's window
     (9) each view change writes "dari.chart"; the star writes "dari.favorites"
```

### Go

- **Broker.** `Assets(ctx) ([]market.Asset, error)`, where `Asset{Symbol, Name, Exchange}`.
  - The symbol pattern moves to `market.ValidSymbol(symbol) bool`, and `tools.parseSymbol` uses it, so the tools and the asset list accept the same symbols.
  - Alpaca calls `GET /v2/assets?status=active&asset_class=us_equity`. It keeps tradable assets that are not on `OTC` and pass `market.ValidSymbol`, sorted by symbol.
  - `market.Asset` has JSON tags `symbol`, `name`, `exchange`, mirrored in `web/shared/api.ts`.
  - The fixture lists the symbols in its bars, each with its own symbol as the name and `FIXTURE` as the exchange.
- **Cache.** `*server.assetCache` is created once in `NewHandler` and shared by pointer, so `Reads` stays copyable (`go vet` copylocks). It holds the last list, its fetch time, the last error, the end of the retry wait, and whether a fetch is running, behind a mutex that is never held during a fetch.
  - A pure `assetsAction(entry, now)` returns one of:
    - `serve`: a list younger than 24 hours, or an old list while a fetch runs or a retry wait lasts (then marked `stale: true`);
    - `fail`: no list while a fetch runs or a retry wait lasts; the last error is returned as `BROKER_REQUEST` at once;
    - `fetch`: no fetch running and no retry wait, with no list or an old one.
  - One request fetches at a time (single flight). A request with no list waits for that fetch; every other request gets `serve` or `fail` at once. A failed fetch sets a 5-minute retry wait.
  - The fetch uses the request's context and the Alpaca client's existing 30-second timeout.
- **Assets route.** `GET /market/assets` returns `{assets, fetched_at, stale}`. Without a broker it returns `TOOL_UNAVAILABLE`, as the other read routes do. `api.MarketAssetsPath` is added in `harness/api/client.go` and `web/shared/api.ts`.
- ~~**Intraday fixture bars.**~~ Removed with the fixture broker (task 7). A deterministic generator writes `ACME` and `BOLT` CSVs for `1Min` (the last 10 sessions), `5Min` (25), `15Min` (60), and `1Hour` (140) into `evals/suites/market/fixture/bars/`. Each comes from its daily bar, for regular hours 9:30 to 16:00 in New York time (so daylight saving moves them in UTC):
  - the session's first bar opens at the daily open, and its last bar closes at the daily close;
  - every high and low stays within the daily range, and both extremes are reached;
  - volumes sum to the daily volume.
  - The last bar before `now` closes at the daily close, so quotes and fill prices are unchanged. A Go test loads the fixture and checks these rules for every session, and that `latestQuote` equals the daily close.
  - The generator is a pure function from daily bars to intraday bars, run by `UPDATE_FIXTURE=1 go test ./harness/market` in the same way as plan 015's golden file. Without that variable, the test fails if the files differ from the generator's output.
- **Bars by days.** `GET /market/bars` accepts `days`, an integer from 1 to 3,660. `tools.ChartQuery` gets `Days`. When `days` is set and `start` is not, the start is `end − days`, where `end` defaults to the broker clock's `now`. `days` with `start` is `BAD_REQUEST`. Without either, today's per-timeframe default stands, so the agent's `bars` tool and older clients are unchanged.

### Web

- **Chart view.** The reducer's `ChartChoice` becomes a `ChartView`:

  | Field | Values | Reloads data |
  | ----- | ------ | ------------ |
  | `symbol` | a symbol | yes |
  | `range` | `1D`, `5D`, `1M`, `3M`, `6M`, `1Y`, `5Y` | yes |
  | `timeframe` | one of the range's allowed timeframes | yes |
  | `kind` | `candles`, `line` | no |
  | `indicators` | up to 4 of `{type: "sma" \| "ema", period: 2..200}` | no |

  - `chartChosen` keeps its name and merges a partial view. `App.choose` reloads only when `symbol`, `range`, or `timeframe` changed (pure `needsReload(before, after)`), so toggling the line or an indicator does not refetch.
  - Each change writes `localStorage["dari.chart"]`. A pure `parseChartView(raw)` returns the default view (`1Y`, `1Day`, `candles`, no indicators, no symbol) for bad data, and drops invalid fields one at a time.
  - The agent following (`latestChartSymbol`) stays as it is. It sets `symbol` through `chartChosen`, so the saved view follows it too (chosen by the user).
- **Range presets.** A button row next to the timeframe select. A pure `rangeRequest(range, timeframe)` returns `{timeframe, days}`, and `rangeWindowDays(range)` the visible window:

  | Range | Default timeframe | Allowed timeframes | Visible window |
  | ----- | ----------------- | ------------------ | -------------- |
  | `1D` | `5Min` | `1Min`, `5Min`, `15Min` | 1 day |
  | `5D` | `15Min` | `5Min`, `15Min`, `1Hour` | 7 days |
  | `1M` | `1Hour` | `15Min`, `1Hour`, `1Day` | 31 days |
  | `3M` | `1Day` | `1Hour`, `1Day` | 92 days |
  | `6M` | `1Day` | `1Day` | 183 days |
  | `1Y` | `1Day` | `1Day` | 366 days |
  | `5Y` | `1Day` | `1Day` | 1,827 days |

  - Fetched days are `window + warmup(timeframe) + 4`. `warmup` is the calendar days that hold 200 bars at the fewest bars a regular session has, with a 1.5× margin for weekends and holidays (`1Min`: 3, `5Min`: 7, `15Min`: 18, `1Hour`: 66, `1Day`: 450). The 4 extra days cover a long weekend before the window. So the window is filled across weekends and holidays, and every overlay up to period 200 is warm at the window's left edge. The extra bars stay loaded, and the user can scroll back to them.
  - After a load, the chart calls `setVisibleRange` from `lastBarTime − window` to `lastBarTime`, in place of `fitContent()`. The window is measured from the last bar, not from now, so a weekend or the fixture's fixed clock still shows bars.
  - Choosing a range sets its default timeframe. The timeframe select lists only the range's allowed timeframes, so no choice can pass 10,000 rows and lose the recent bars to truncation. A test checks every allowed pair: fetched days times the most bars a day can hold (`1Min`: 960, `5Min`: 192, `15Min`: 64, `1Hour`: 16, `1Day`: 1) stays under 10,000; the largest is `1D`/`1Min` at 7,680. Warm-up is checked against the paper account in the browser (task 4), not by a unit test, since a test of these constants against themselves cannot fail.
  - The Trade tab's re-fit on show (plan 015) applies the same window.
- **Line mode.** A `candles | line` toggle. `panels/chart.ts` keeps a `LineSeries` of closes beside the candles and shows one of them with `applyOptions({visible})`. Fill markers and the position line move to the visible series.
- **Position line.** A pure `positionLine(account, symbol)` returns `{price, title}` for a held position in the charted symbol, or nothing. The title is `long <qty> @ <avg>` or `short <|qty|> @ <avg>`. The chart draws it with `createPriceLine` as a dashed line. It updates with every account reload and disappears when the position closes or the account fails to load.
- **Overlays.** Pure `sma(closes, period)` and `ema(closes, period)` return one value per bar, with `undefined` until the period is filled. EMA is seeded with the SMA of its first `period` closes. Each indicator is a `LineSeries` on the price pane, with a color from a fixed list of 4 in `palette.ts`. An "indicators" control adds an SMA or EMA with a period, and each active one shows as a removable chip `SMA 20`. The crosshair readout appends the indicators' values.
- **Assets and picker.**
  - The asset list loads once on mount into `data.assets` as a `Loadable`, and the proxy forwards `GET /market/assets`.
  - Pure transforms in `web/client/market/`:
    - `searchAssets(assets, query, limit)`: an empty query returns nothing. Matches rank as an exact symbol, then a symbol prefix, then a word in the name starting with the query, then the name containing it. Ties sort by symbol. The query ignores case and surrounding spaces. At most `limit` results (50).
    - `pickedSymbol(typed, matches, highlighted)`: the highlighted match if one is highlighted; else an exact symbol match; else, when no match is a symbol prefix and some match by name, the first name match (so "apple" charts `AAPL`); else the typed text, trimmed and uppercased, if it passes the symbol pattern; else nothing, and the picker says "not a symbol".
  - A `SymbolPicker` component replaces the form input. It is a combobox (`role="combobox"` with a `role="listbox"` of rows): typing opens matches with symbol, name, exchange, and a star. Up and Down move the highlight, Escape closes the list, Enter and a click chart `pickedSymbol`. No row is highlighted when the list opens. A typed symbol that is not in the list (a new listing, or a list that failed) is still charted.
  - A chart load carries the view it was requested for. The reducer drops a load whose `symbol`, `range`, or `timeframe` no longer match the current view, so quick clicks never draw old bars under a new range.
  - Under the picker: "symbol list from <date>; the broker is not answering" for a stale list, and "symbol list unavailable: <error>; type a symbol" for a failed one.
- **Favorites.** Pure `parseFavorites(raw)` (a JSON array of strings, uppercased, deduplicated, kept to the symbol pattern; anything else is `[]`) and `toggleFavorite(favorites, symbol)` (adds to the end, or removes). They are stored in `localStorage["dari.favorites"]` through `browserStorage`. A star beside the picker toggles the charted symbol, and a row of chips under it charts a favorite in one click.
- **Opening symbol.** A pure `initialSymbol(saved, favorites, assets)` returns the saved view's symbol, else the first favorite, else `SPY` when the list failed, else `SPY` if listed, else the first listed symbol, else nothing while the list is loading. The page charts at once when the saved view or a favorite answers. Otherwise it charts when the list arrives or fails. Either way, it charts only if no symbol has been chosen in the meantime (by the user or the agent).
- **Storage notice.** One notice for all browser storage: "this browser is not saving data: layout, chart, and favorites last until the page reloads". It is shown once, the first time any write fails, by one helper that layout, the chart view, and favorites share.
- **Axes and empty chart.**
  - "price (USD)" and "volume" are `createTextWatermark` labels in the top-left corner of their panes, so they follow pane resizes with no layout code. "time (UTC)" is static text under the chart, matching the readout's UTC.
  - When the chart has no bars (no symbol yet, a failed load, or no bars in the range), a centered message over the grid says why, from `chartStatus`. An empty grid is never left unexplained.

## Pattern

- [Cache-Aside](https://learn.microsoft.com/en-us/azure/architecture/patterns/cache-aside): the server loads the asset list from the broker on a miss, keeps it for 24 hours, and serves a stale copy when the broker is down. The broker stays the source of truth.
- Plan 014's Gateway Routing and Anti-Corruption Layer carry over: the Bun proxy forwards the new route, and `market.Asset` hides Alpaca's 16-field asset JSON.
- Plan 015's single reducer with pure transitions: the view, presets, overlays, and favorites are pure functions tested with `bun test`, and the components only render them.
- No tool, prompt, or tool result changes. `go test ./harness/tools` (including the plan 015 golden file) confirms that the `Broker` interface, the symbol pattern, and `ChartQuery.Days` leave the tools' output unchanged.
- The market fixture gains intraday bars, so the market eval suite is rerun with the local model before and after task 2. Scores should match within run-to-run noise; a drop is investigated before merging.

## Accepted Decisions

- 2026-12-07 - Favorites live in the browser's `localStorage`: chosen by the user; smallest change, no server state, and no broker writes.
- 2026-12-07 - The symbol list is tradable US equities and ETFs on listed exchanges, without OTC: the SIP feed the chart uses (plan 011) returned no bars for the OTC symbol `RYCEY` over three months, so OTC symbols would chart empty.
- 2026-12-07 - The server caches the list in memory for 24 hours: Alpaca's full list is 6.5 MB and takes 1.4 s, too much for every page load, and listings change daily at most.
- 2026-12-07 - The axes fix is an opening symbol, an empty-chart message, and axis titles; tick colors stay: the user's screenshot showed an unloaded chart, not faint ticks.
- 2026-12-07 - The symbol pattern moves to `market.ValidSymbol`: `market` cannot import `tools` without an import cycle.
- 2026-12-07 - No row is highlighted when the picker opens, and Enter charts the highlighted row or else the typed text: ranking prefix matches alphabetically would otherwise turn "SP" into an unrelated symbol.
- 2026-12-07 - ~~The chart opens on the first favorite, else SPY.~~ Superseded: the chart remembers its last view (below).
- 2026-12-07 - The web design is redone on the Preact shell of plan 015: the draft targeted the plain-DOM page plan 015 removed.
- 2026-12-07 - Range presets fetch from the server, each with a default timeframe; the timeframe select stays as an override limited to the range's allowed timeframes: chosen by the user. The limit keeps every choice under 10,000 rows, since truncation drops the most recent bars.
- 2026-12-07 - The bars route takes `days` and computes the start from the broker clock: the fixture's clock is fixed, so a start computed from the browser's clock would fall after its data.
- 2026-12-07 - The visible window is measured from the last bar, not from now: weekends, holidays, and the fixture's clock still show bars.
- 2026-12-07 - The first indicators are SMA and EMA overlays only, computed in the browser: chosen by the user.
- 2026-12-07 - The chart remembers its last view (symbol, range, timeframe, line or candles, indicators) in `localStorage["dari.chart"]`; the opening symbol is the saved one, else the first favorite, else SPY: chosen by the user.
- 2026-12-07 - ~~The market fixture gains intraday bars generated from its daily bars: chosen by the user, so every range can be checked offline. The bars match their daily bar, so quotes, fills, and the market eval answers stay the same.~~ Superseded: the fixture broker and its CSVs were removed (below).
- 2026-12-07 - The saved view and favorites are not kept per broker: the user expects to use one broker for now.
- 2026-12-08 - Overlays keep a limit of 4, each with its own color (`#f2cc60`, `#00a888`, `#e6edf3`, `#c084fc`): chosen by the user. These pass the full-color-vision check against each other and against the candles, but only 3 hues can pass the colorblind check together; the user does not need it. Each line's name is shown on the price axis and in its chip.
- 2026-12-08 - The fixture broker, its CSVs, the `-fixture` flag, `POST /fixture/reset`, every eval suite, and the eval run records are removed; the eval runner is kept: chosen by the user, since no model is being trained yet and the chart should only show real data. Go tests use a small scripted broker, `harness/market/markettest`, in place of the fixture. Brokers now name themselves through `Broker.Name()`.
- 2026-12-07 - The chart keeps following the agent's last `bars` or `place_order` symbol: chosen by the user; a favorite is one click back.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | "No label or tick numbers" may mean something other than what the plan fixes. | BLOCKING | MITIGATED | The user's attached panel showed no symbol loaded; the chart now opens on a symbol and explains an empty grid, and the axes get titles. |
| 2 | Each page load pulls 6.5 MB from Alpaca. | MINOR | MITIGATED | 24-hour in-memory cache, trimmed to about 1.2 MB. |
| 3 | Alpaca is down or rate-limited when the list is needed. | MINOR | MITIGATED | A stale list is served when one exists; otherwise the picker shows the error and typed symbols still chart. |
| 4 | OTC symbols chart empty. | MINOR | MITIGATED | Filtered out of the list. |
| 5 | `localStorage` is disabled, full, or holds malformed JSON. | MINOR | MITIGATED | `parseFavorites` and `parseChartView` return defaults on bad data; `browserStorage` keeps values in memory, with one shared notice. |
| 6 | Asset names come from the broker and could carry markup. | MINOR | MITIGATED | Preact renders them as text; no `dangerouslySetInnerHTML` in the picker. |
| 7 | Rendering 13,226 rows makes the list slow. | MINOR | MITIGATED | `searchAssets` returns at most 50 and nothing for an empty query. |
| 8 | `market` cannot use `tools`' unexported symbol pattern without an import cycle. | BLOCKING | MITIGATED | `market.ValidSymbol`, used by `tools.parseSymbol`. |
| 9 | ~~A cancelled first request aborts the 1.4 s fill.~~ | MINOR | MITIGATED | Superseded: the Bun proxy never cancels the Go request, and Alpaca's client already times out at 30 s; the fetch uses the request's context. |
| 10 | While Alpaca hangs or is down, every request waits up to 30 s, including when no list was ever fetched. | MINOR | MITIGATED | Single-flight fetch with the mutex released; `assetsAction` adds `fail` for "no list, wait pending"; a 5-minute retry wait after a failure. |
| 11 | The opening symbol overwrites one the user or the agent chose during startup, or there is none when the list fails. | MINOR | MITIGATED | The saved view and favorites apply at once; the list's answer applies only if nothing was chosen; the fallback is `SPY`. |
| 12 | Overlaid axis labels drift when the price scale or panes resize. | MINOR | MITIGATED | Pane labels use `createTextWatermark`; the time label is static text. |
| 13 | Enter on a highlighted row charts the typed text instead. | MINOR | MITIGATED | The picker's Enter handler charts `pickedSymbol`; no default highlight. |
| 14 | A stale or failed list gives the user no sign. | MINOR | MITIGATED | Named status lines under the picker. |
| 15 | Removing OTC drops 310 symbols for no reason if they do have bars. | MINOR | MITIGATED | Checked: SIP bars for the OTC symbol `RYCEY` came back empty. |
| 16 | The web design targets the plain-DOM page that plan 015 replaces, and the range presets, line toggle, position line, and indicators are not designed. | BLOCKING | MITIGATED | Redesigned on the Preact shell: `ChartView` in the reducer, presets, line mode, position line, and SMA/EMA overlays. |
| 17 | A range computed from the browser's clock asks the fixture for bars after its fixed `now`, so the chart is empty against the fixture. | BLOCKING | MITIGATED | The bars route takes `days` and computes the start from the broker clock; the window is measured from the last bar. |
| 18 | A long range with a short timeframe passes 10,000 rows; the adapter keeps the oldest rows, so the chart lacks the latest bars. | BLOCKING | MITIGATED | Each range allows only timeframes that fit, checked by a test against bars-per-day bounds. |
| 19 | A `1D` range on a Monday morning or a holiday shows an empty window. | MINOR | MITIGATED | Ranges fetch more days than they show, and the window ends at the last bar. |
| 20 | An SMA 200 on a short window starts partway across the chart. | MINOR | MITIGATED | Fetched days add a per-timeframe warm-up with a 1.5× margin, checked in the browser; overlays start where their period is filled. |
| 21 | Toggling the line or an indicator refetches bars and the account. | MINOR | MITIGATED | `needsReload` reloads only on symbol, range, or timeframe changes. |
| 22 | The agent's symbol switch replaces the user's saved view. | MINOR | ACCEPTED | Chosen by the user: the chart keeps following the agent, and favorites bring a symbol back in one click. |
| 23 | Adding `days` to the chart route changes what the agent's `bars` tool accepts. | MINOR | MITIGATED | `days` is only on `ChartQuery`; `barsInput` and the tool's schema are unchanged, and the golden file confirms the tool output. |
| 24 | Quick range or symbol clicks draw an older load's bars under the newer view, and save that view. | BLOCKING | MITIGATED | Each load carries its view; the reducer drops loads that no longer match. |
| 25 | Typing a company name and pressing Enter charts the name as a ticker, or sends an invalid symbol. | MINOR | MITIGATED | `pickedSymbol` takes an exact symbol, else the first name match when no symbol prefix matches, else a valid typed symbol. |
| 26 | `assetCache` as a value field in `Reads` fails `go vet` copylocks. | MINOR | MITIGATED | A pointer created in `NewHandler`. |
| 27 | Short positions show a negative quantity in the price line title. | MINOR | MITIGATED | The title uses the absolute quantity; `positionLine` is tested with a short position. |
| 28 | Task 3 changes `ChartChoice` while its users change in later tasks, so task 3 fails typecheck; the client's `days` request belongs to no task. | MINOR | MITIGATED | Task 3 includes the `ChartView` change in its users, `getBars` with `days`, and `loadChart`. |
| 29 | ~~The fixture has daily bars only, so `1D` and `5D` always fail against it, and `1M` fails until switched to `1Day`. | BLOCKING | MITIGATED | Superseded: the fixture was removed. |
| 30 | ~~Intraday fixture bars change the fixture's quote, so fills and the market eval results shift.~~ | BLOCKING | MITIGATED | Superseded: the fixture and the market eval were removed. |
| 31 | The saved view and favorites carry over between the fixture and the paper account, so one opens on a symbol the other does not have. | MINOR | ACCEPTED | The user expects one broker for now; the error message explains it, and picking a symbol fixes it. |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/016-chart.md`; redesign it on the Preact shell | YES |
| 2 | Go: intraday fixture bars with their generator and consistency test, and the market eval rerun before and after; `market.ValidSymbol` used by `tools.parseSymbol`; `Broker.Assets` and `market.Asset` in the Alpaca and fixture adapters; the asset cache with `assetsAction` and `GET /market/assets`, with `api.MarketAssetsPath`; `days` on the bars route. Tests: Alpaca filtering (untradable, OTC, bad symbol) and sorting with `httptest`; fixture symbols; `assetsAction` (fresh, old, fetch running, retry wait with and without a list); stale-on-error; no-list error; concurrent requests fetch once; the route body; `days` start from the broker clock, `days` with `start` rejected, bounds | YES |
| 3 | Web state: proxy route and types; `getBars` with `days` and `loadChart` from `rangeRequest`; `ChartView` in the reducer with `needsReload`, `parseChartView`, and dropping loads for an old view, updated in `App.tsx`, `ChartPanel.tsx`, and `dashboard.ts` so the commit typechecks; `rangeRequest`, `rangeWindowDays`; `sma`, `ema`; `positionLine`; `searchAssets`, `pickedSymbol`, `parseFavorites`, `toggleFavorite`, `initialSymbol`; the shared storage notice. Tests for each, including every allowed range and timeframe pair under 10,000 rows, a stale load dropped, and a short position | YES |
| 4 | Web chart: range buttons and the limited timeframe select, visible window after load and on tab show, line mode, position line, overlays and the indicators control, readout values, pane watermarks, time label, empty-chart message | YES |
| 5 | Web picker: `SymbolPicker` combobox, list status lines, star and favorites row, opening symbol and saved view. Run `make run:web` against the fixture and the paper account, and check in a browser at wide and narrow widths: each range, SMA 200 warm at the window's left edge on the paper account, line mode, an open position, SMA and EMA, favorites across a reload, the saved view across a reload, and the agent switching symbols | YES |
| 6 | README: the picker, favorites, ranges, overlays, and the assets route | YES |
| 7 | Remove the fixture broker, its CSVs, `-fixture`, `POST /fixture/reset`, the market suite and order grading in the eval runner, all eval suites and run records; add `markettest.Broker` for Go tests and `Broker.Name()`; README and `evals/README.md` | YES |

## Results

- **Market eval (task 2).** `llama3.2:3b`, three runs each with the default market tools. Before the intraday bars: 2/8, 3/8, 1/8. After: 2/8, 1/8, 3/8. No change beyond run-to-run noise. Run records are in `evals/runs/20261208-0349*` and `20261208-0350*`.
- **Browser checks (tasks 4 and 5).** Headless Chrome at 1400, 900, and 700 px wide.
  - *Fixture:* 1Y showed 283 daily bars and 1D showed 624 `5Min` bars, with the window on the last session. Line mode and SMA 20 drew, with the SMA already set at the window's left edge. An unknown symbol and no symbol showed their messages over the grid. Typing "bo", Down, and Enter charted BOLT. The star added a BOLT chip. After a reload, the saved 5D view and the favorite came back.
  - *Fixture with the market open:* the agent bought 4 BOLT. The chart followed it to BOLT and drew `long 4 @ 231.50` as a dashed line in both candles and line mode, with the fill arrow. A reload on `#account` then the Trade tab showed the fitted window. The first order, for 10 shares, was rejected by the $1,000 order limit, but the chart still followed the agent.
  - *Paper account:* the list held 13,226 assets: 0.58 s on a miss and 12 ms from the cache. A fresh browser opened on SPY. "apple" and Enter charted AAPL. Every allowed range and timeframe pair loaded untruncated with at least 200 warm-up bars before the window (the fewest: 311 for `3M`/`1Day`; the most rows: 5,371 for `1D`/`1Min`), and SMA 200 drew from the left edge of 1M. One request hit a TLS handshake timeout to Alpaca; the asset list then failed fast for its retry wait, as designed.
  - Three bugs were found and fixed: the empty-chart message sat under the chart canvas; `setVisibleRange` dropped the right margin and cut off fill labels, so the window now uses a logical range with a margin (`logicalWindow`); and the rewrite had dropped the refresh button.
- **Fixture removal (task 7).** The fixture checks above ran before the removal. The golden tool results changed only in order ids (`fixture-N` became `order-N`): the scripted broker gives the same fills, queue, rejection, cancel, and account as the fixture did for every golden call.
- **Deviations.**
  - `assetsAction` has a fourth outcome, `waitForAssets`: a request with no list waits while another request fetches, as the design's single-flight bullet says, instead of failing at once.
  - A caller that gives up during a fetch gets an error, and no retry wait is set. A mutation check found that without this, `list` fetched again forever with the cancelled context; `TestAssetCacheReturnsWhenTheCallerGivesUp` covers it.
  - `make run:eval:market` copies only the `*_1Day.csv` files into the model's workspace when the `bars` tool is off, so the intraday files do not change what the model sees.
  - The fixture quote's price is unchanged, but its time is now the last intraday bar (`19:59Z`) instead of the daily bar (`04:00Z`).
