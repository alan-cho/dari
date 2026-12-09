# Plan: Live Market Data

Status: `IN PROGRESS`

Date: 2026-12-08

## Goal

Stream live prices from Alpaca so that, while the market is open:
- the chart's forming candle moves with every trade;
- the header's equity and each position's P&L follow the live price;
- the agent's `quote` tool reads the live price.

On today's free data plan, use a hybrid of full-market (SIP) history and live IEX, and switch to SIP everywhere with one setting once the account upgrades.

## Out of Scope

- Paying for or upgrading the Alpaca data plan: the plan only makes the switch one setting
- Options, crypto, news, order-book depth, or any channel beyond trades, quotes, and minute bars
- Live updates for the order list, or order and fill events (Alpaca's trade-updates stream)
- Streaming chat replies (plan 004)
- Showing the agent anything new: its tools, prompt, and tool output formats are unchanged
- Account features beyond live equity and position P&L: the equity curve, order filters, and click to chart stay in plan 017
- Charting several symbols at once, or alerts

## Context

- *Initial problem:* the user wants to see a symbol trading now. The chart (plan 016) shows bars only up to 16 minutes ago, and it changes only when the user picks something, presses refresh, or the agent replies.
- *Data plan (checked 2026-12-08):*
  - The account is on Alpaca's free Basic plan.
  - `GET /v2/stocks/bars?feed=sip` with an end 1 minute ago returned `403 {"message":"subscription does not permit querying recent SIP data"}`. The same request with `feed=iex` returned minute bars up to the last minute.
  - From Alpaca's docs (https://docs.alpaca.markets/docs/about-market-data-api):
    - Basic gives real-time data for the IEX exchange only, at most 30 symbols on the WebSocket, and SIP history except the latest 15 minutes.
    - Algo Trader Plus ($99/month) gives real-time data from all exchanges and an unlimited number of symbols.
- *IEX against SIP:*
  - IEX is one exchange with about 2–3% of US stock volume. Its prices track the market closely, but its volume is a small fraction of the real volume, its highs and lows are narrower, and thinly traded symbols go minutes without an IEX trade.
  - SIP is the consolidated tape of every exchange.
- *Alpaca stream (https://docs.alpaca.markets/docs/real-time-stock-pricing-data, https://docs.alpaca.markets/docs/streaming-market-data):*
  - URL: `wss://stream.data.alpaca.markets/v2/{iex|sip|delayed_sip}`. A test stream at `/v2/test` sends the symbol `FAKEPACA` at all hours.
  - Auth: `{"action":"auth","key":…,"secret":…}` within 10 seconds. Subscribe: `{"action":"subscribe","trades":[…],"quotes":[…],"bars":[…]}`. Each subscribe adds to the session's set, and the server answers with the full list.
  - Messages come as JSON arrays of objects keyed by `T`: `t` trade, `q` quote, `b` minute bar, `u` updated bar, `success`, `subscription`, `error`. Minute bars arrive right after each minute mark, and updated bars after the half-minute when late trades arrive.
  - Errors include 405 (symbol limit), 406 (connection limit exceeded), 407 (slow client), and 409 (insufficient subscription). Most plans allow only 1 connection per account.
- *Currently built:*
  - `market.Alpaca` (`harness/market/alpaca.go`) is REST only.
    - `Bars` asks for `feed=sip` and clamps `end` to `now − sipDelay` (16 minutes).
    - `Quote` reads `GET /v2/stocks/quotes/latest?feed=iex`, so it is already live IEX.
    - The client has a 30-second timeout.
  - The Go server (`harness/server`) serves read routes as JSON through `readHandler`. The Bun proxy (`web/server/proxy.ts`) forwards each route with `fetch` and returns the upstream `Response`.
  - The chart (`web/client/panels/chart.ts`) replaces all its data with `setData` on each load and has no incremental update. `ChartView` and `chartLoaded` (`state/app.ts`, `state/chartView.ts`) drop stale loads.
  - The header's equity and the account tab's market values come from `GET /market/account`, refreshed after replies and chart choices (`Header.tsx`, `AccountPanel.tsx`). `positionLine` (`market/position.ts`) labels the chart's entry-price line.
  - `go.mod` has one direct dependency, `anthropic-sdk-go`.
  - The agent's `bars` tool calls the same `Broker.Bars` (`harness/tools/market.go`), and `place_order` checks its notional against `Broker.Quote` (`harness/tools/orders.go`).
  - `Bun.serve` closes a connection after 10 s without data (`idleTimeout` defaults to 10, `bun-types`). `web/server/main.ts` sets no timeout.
  - lightweight-charts' `series.update(bar)` throws for a time older than the last bar unless `historicalUpdate` is `true` (`typings.d.ts`).
  - A browser `EventSource` that gets a non-200 response, or a body that isn't `text/event-stream`, closes for good and cannot read the error.
  - `alpacaDataURL` and `alpacaTradingURL` are constants (`harness/market/alpaca.go`).
  - In `ChartPanel.tsx`, the effects keyed on `bars` call `setBars` and `showWindow`, and the one keyed on `account` rebuilds the position line. Line mode draws a separate `closes` series, overlays are separate series, and `layers.times` drives the window.
  - `FAKEPACA` has no REST history and is not in the asset list. A free-plan account cannot open the `sip` stream (409).
  - Several worktrees can each run a dari server with the same `.env`, so each would open its own stream on the same account.
- *Missing:* an upstream stream connection, fan-out to browsers, live updates in the chart, header, and positions, the IEX tail for the last 15 minutes of history, a setting to switch feeds, and a way to test outside market hours.

## Design

### Flow

```
 Alpaca stream (wss …/v2/<feed>) ──trades, quotes, minute bars──► live.Hub (one connection per server)
                                                                     │  connects only while someone listens
                                                                     │  keeps the last trade per symbol
          ┌──────────────────────────────────────────────────────────┤
          ▼                                                          ▼
 GET /market/stream?symbols=AAPL,BOLT  (Server-Sent Events)    status: connecting, live,
   Bun proxy streams it through ──► browser EventSource         reconnecting, limited
       │
 agent quote tool ──► REST latest quote, feed = -live-feed (iex now, sip later)
       ├─ chart: applyTrade / applyBar to the forming candle
       ├─ header: liveEquity(account, last prices)
       └─ positions: live market value and P&L

 GET /market/bars (history)
   feed iex (today): SIP bars up to now − 16 min, then IEX bars to now, with iex_from marking the seam
   feed sip (after upgrade): SIP bars to now
```

### Feed setting

- **Server flag.** `-live-feed iex|sip|test`, default `iex`. It is a flag, not `.env`, since `.env` holds only URLs and keys (README).
  - `iex`: stream from `/v2/iex`. History is SIP up to `now − 16 min`, then `feed=iex` bars up to now.
  - `sip`: stream from `/v2/sip`. History is SIP to now, with no clamp and no IEX tail.
  - `test`: stream from `/v2/test` for development. Only `FAKEPACA` streams. History as for `iex`.
- **IEX tail, chart route only.** `server.chartBars` adds the tail; `Alpaca.Bars` and the agent's `bars` tool are unchanged and keep SIP only.
  - The SIP request ends at the seam (`now − 16 min`). The tail is `1Min` IEX bars from the seam to now.
  - A pure `foldTail(bars, tail, timeframe)` folds each tail minute into its candle: it extends the candle that straddles the seam, or starts the next one. The forming `5Min`, `1Hour`, or `1Day` candle then covers the full period.
  - A request that starts after the seam is all IEX instead of failing.
  - `api.BarsResponse` gains `iex_from`, the seam time, omitted on `sip`. A candle whose period ends after it contains IEX data.
  - Under `sip` there is no seam and no tail.
- **Feed-dependent URLs.** The stream URL and the data URL are fields set at startup, so tests point them at local servers.

### Go

- **Package `harness/market/live`.**
  - **Pure parts:**
    - `parseMessages(data) ([]Event, error)`: converts Alpaca's array messages into `Trade`, `MinuteBar`, `Status`, and `StreamError` events, skipping unknown `T` values;
    - `subscriptionChanges(current, wanted) (subscribe, unsubscribe)`;
    - `backoff(attempt, code)`: 1, 2, 4, … up to 30 s, and at least 60 s after a 406;
    - `wantedSymbols(listeners)`: the union of the listeners' symbols, capped at the feed's limit (30 for IEX and test, none for SIP).
  - **`Hub`:** its timing (idle disconnect, heartbeat, backoff) and its stream URL come from a config struct, so tests use milliseconds and a local WebSocket server. Every timing decision is made in the pure functions above.
    - It owns one connection through `github.com/coder/websocket` and connects when the first listener arrives.
    - It authenticates, subscribes to trades and minute bars for the wanted symbols, and changes subscriptions as listeners come and go.
    - It disconnects 60 s after the last listener leaves, so idle servers in other worktrees release the account's only connection.
    - It reconnects with `backoff`, keeps the last trade and quote per symbol, and sends each listener only its own symbols, through a buffered channel.
    - A listener whose buffer is full is dropped with a `slow` status, so one stuck browser cannot block the others or trigger Alpaca's 407.
  - **Status values sent to listeners:** `connecting`, `live`, `reconnecting` (with the error), `limited` (406: another connection is using this account's stream), `symbol_limit` (405), and `unsubscribed` (409: the feed is not in the plan).
- **Route.** `GET /market/stream?symbols=` is Server-Sent Events.
  - It validates symbols with `market.ValidSymbol`, at most 30.
  - It always answers `200 text/event-stream`.
  - It writes `event: trade|bar|status`, with JSON data, and a comment heartbeat every 5 s, flushing after each event.
  - Problems arrive as a `status` event (`no_broker`, `bad_symbols`, `limited`, …) and are never an HTTP error, so the browser can show them. A fatal one (`no_broker`, `bad_symbols`) is followed by a `retry` hint of 60 s, and the stream ends.
  - It ends when the browser disconnects, and sits outside `readHandler`, since it streams.
- **Agent quote.** `Alpaca.Quote` stays a REST call to `/v2/stocks/quotes/latest`, with its `feed` taken from `-live-feed`: `iex` today (as now), `sip` after the upgrade. The agent's `quote` output and `place_order`'s notional check do not depend on any browser being open.

### Web

- **Proxy.** The Bun proxy forwards `/market/stream` with `server.timeout(request, 0)`, so its 10 s idle limit doesn't apply. It passes the browser's abort signal upstream, so a closed tab ends the Go stream, and returns the upstream body without buffering. If the Go server can't be reached, it answers with an SSE `status: server_down` event instead of the 502 JSON.
- **Pure transforms** (`web/client/market/live.ts`, `bun test`):
  - `bucketStart(time, timeframe)`: minutes and hours floor in UTC as Alpaca's bars do. `1Day` floors to New York midnight, so daylight saving moves it.
  - `applyTrade(candles, trade, timeframe)`: updates the forming candle (high, low, close, volume) or starts a new one. A trade older than the last candle is ignored.
  - `liveCandle(minuteBars, trades, bucket)`: a candle is the fold of its confirmed minute bars, plus the trades after the last confirmed minute. Minute bars correct any trade that was missed or that Alpaca's bars leave out, for every timeframe.
  - `minuteBar` events (`b` and `u`) can land on a candle that is no longer the last one, since they arrive after their minute. The chart then updates with `historicalUpdate`.
  - `liveEquity(account, prices)`: `cash + Σ qty × last price`, using `market_value` for symbols with no live price yet.
  - `positionPnl(position, price)`.
- **Live layer.** Live state lives in a ref inside `ChartPanel` and a small store, not in the app reducer, so a trade never re-renders `App` or reruns `setBars`.
  - Events for a symbol other than the one charted are dropped.
  - When `bars` reload (a reply, or a choice), the live candles restart from the new history.
  - After a stream reconnect, the chart reloads its bars once, to recover trades missed during the gap.
  - Prices for the header and positions are published at most once a second.
- **Chart.**
  - `panels/chart.ts` gains `updateLast(candle, volume, historical)`. It updates the candle, the `closes` line, the volume bar, and `layers.times`. It calls `update(…, true)` for a candle older than the last one.
  - Each overlay updates its last point from `indicatorValues` on the live closes.
  - Fill markers are recomputed only when orders reload, as today.
  - Volume bars at or after `iex_from` are drawn lighter, and a note in the status reads "last 15 min and live: IEX only".
  - The stream status shows beside the chart status, for example "live", "reconnecting…", or "live data in use by another dari server".
- **Subscriptions.** One `EventSource` for the page.
  - It subscribes to the charted symbol, then held positions, capped at 30 by a pure `streamSymbols`.
  - It reopens when that set changes, closes while the page is hidden (`visibilitychange`), and reopens when the page is visible again. A background tab therefore releases the account's one connection to other servers.
- **Header and positions.** Equity uses `liveEquity`. The account tab shows each position's live market value and P&L, and the chart's position line title gains the P&L: `long 4 @ 231.50 · +$12.40`.

## Pattern

- [Publisher-Subscriber](https://learn.microsoft.com/en-us/azure/architecture/patterns/publisher-subscriber): the hub consumes Alpaca's stream once and fans it out to each browser, so many listeners share the account's single connection.
- [Retry](https://learn.microsoft.com/en-us/azure/architecture/patterns/retry): reconnects with exponential backoff, longer after a connection-limit error.

## Accepted Decisions

- 2026-12-08 - Hybrid data on the free plan: SIP history up to 16 minutes ago, IEX for the last 15 minutes and live; one setting switches everything to SIP after an upgrade: chosen by the user.
- 2026-12-08 - Live candles update on every trade, and minute bars correct the `1Min` candle: chosen by the user.
- 2026-12-08 - The upstream WebSocket uses `github.com/coder/websocket`; browsers get Server-Sent Events: chosen by the user for the library. SSE needs no browser library and passes through the Bun proxy as a plain HTTP response.
- 2026-12-08 - Live scope is chart candles, header equity, position P&L, and the agent's quote tool: chosen by the user.
- 2026-12-08 - The agent's quote stays a REST call whose feed follows `-live-feed`, not the stream's cache: chosen by the user, so the agent's quotes and order checks never depend on a browser being open.
- 2026-12-08 - The live chart is built from confirmed minute bars plus the trades since the last one, and reloads its bars after a reconnect: minute bars correct missed and excluded trades for every timeframe.
- 2026-12-08 - The IEX tail is added only in the chart route, as `1Min` bars folded into their candles: the agent's `bars` files stay SIP only, and the candle that straddles the seam covers its whole period.
- 2026-12-08 - The stream route always answers 200 SSE and reports problems as `status` events, the page closes its stream while hidden, and the proxy disables Bun's idle timeout for it: a failed `EventSource` cannot recover, and a background tab must not hold the account's one connection.
- 2026-12-08 - Plan 019 is committed and built after PR #15 merges, on a branch from `main`: chosen by the user.
- 2026-12-09 - The hub keeps only the last trade per symbol, not the last quote, and subscribes to trades, bars, and `updatedBars` (Alpaca sends `u` messages only on that channel): nothing reads a streamed quote, since the agent's quote stays REST.
- 2026-12-09 - Live candles fold minute bars from the minute of the bars response's `end`, and trades from `end` itself: Alpaca's REST history stops at the last complete minute (checked 2026-12-09), so the first live minute bar is never counted twice.
- 2026-12-09 - The chart method is `updateCandle`; when a late minute bar lands on a candle the chart has not drawn, the chart redraws from the live candles instead of calling `update`, since `historicalUpdate` only edits existing points.
- 2026-12-09 - The IEX tail's seam is `now − 16 min` floored to the minute, and the SIP request ends one second before it, so the seam minute comes from IEX only and is never counted twice.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | Two dari servers (other worktrees) share one account and its one stream connection; the second gets 406 and retries in a loop. | BLOCKING | MITIGATED | The hub connects only while a browser listens, disconnects 60 s after the last one leaves, and backs off at least 60 s after a 406, showing "in use by another dari server". |
| 2 | IEX volume is a small fraction of real volume, so the live tail looks like a volume collapse next to SIP history. | MINOR | MITIGATED | Bars after `iex_from` are drawn lighter and the status names the source. |
| 3 | Bun's default 10 s idle timeout cuts the stream when nothing trades, or the proxy buffers it or keeps it open after the tab closes. | BLOCKING | MITIGATED | `server.timeout(request, 0)` on the route, a 5 s heartbeat, the abort signal passed upstream; task 3 checks a 30 s quiet period through the proxy. |
| 4 | Outside market hours nothing streams, so the feature cannot be checked. | MINOR | MITIGATED | `-live-feed test` streams `FAKEPACA` at all hours. |
| 5 | A slow browser blocks the hub or makes Alpaca drop the connection (407). | MINOR | MITIGATED | Buffered channel per listener; a full buffer drops that listener only. |
| 6 | More than 30 symbols (chart plus positions) exceed the IEX limit (405). | MINOR | MITIGATED | `wantedSymbols` caps at the feed's limit, and the route refuses more than 30. |
| 7 | Daily candles bucket trades into the wrong day around midnight UTC or a daylight saving change. | MINOR | MITIGATED | `bucketStart` floors `1Day` to New York midnight; tests cover both offsets. |
| 8 | The agent's quote changes behavior or format. | MINOR | MITIGATED | Same REST call and output; only its feed follows `-live-feed`. |
| 9 | A minute bar arrives after the next minute's first trade, and `update` throws on the older time, stopping live updates. | BLOCKING | MITIGATED | `historicalUpdate` for older candles; a test where minute M's bar arrives after a trade in minute M+1. |
| 10 | The agent's `bars` tool picks up unmarked IEX-only bars, with about 2–3% of real volume, at the end of every file. | BLOCKING | MITIGATED | The tail is added only in `server.chartBars`; `Alpaca.Bars` and the tool are unchanged. |
| 11 | The SIP/IEX seam splits a `5Min`–`1Day` candle, so the forming candle misses up to 16 minutes and `iex_from` marks nothing. | BLOCKING | MITIGATED | The tail is `1Min` IEX bars folded into their candles by `foldTail`; tests cover `1Min`, `1Hour`, and `1Day` across the seam. |
| 12 | A non-200 or JSON answer kills the browser's `EventSource` for good: no broker, too many symbols, or the Go server restarting. | BLOCKING | MITIGATED | The route always answers 200 SSE with `status` events; the proxy answers `server_down` as SSE; the client caps its own symbols. |
| 13 | A dari tab left open in the background keeps the stream, so another server stays `limited`. | MINOR | MITIGATED | The page closes its `EventSource` while hidden. |
| 14 | Each trade re-renders the app and redraws or re-fits the chart; the line, overlays, and window ignore live candles; trades missed during a reconnect are never recovered. | BLOCKING | MITIGATED | A ref-held live layer; `updateLast` updates every series; candles fold confirmed minute bars; bars reload after a reconnect. |
| 15 | The agent's quote, and the `place_order` notional check, would depend on whether a browser happens to have the symbol streaming. | MINOR | MITIGATED | No stream cache for the agent: `quote` stays REST, with its feed following `-live-feed`. |
| 16 | Hub tests wait on real 60 s timers, or cannot reach a test server. | MINOR | MITIGATED | Durations and URLs come from config; the timing decisions are pure functions. |
| 17 | `FAKEPACA` has no history, no asset entry, and no position, and `sip` returns 409 on this plan, so most of task 4 and the SIP switch cannot be checked off-hours. | MINOR | MITIGATED | The test feed checks the stream and live candles only; equity, P&L, the seam, and the IEX tail are checked during market hours on `iex`; the `sip` branch has unit tests (no clamp, no tail, the `/v2/sip` URL). |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/019-live-market-data.md` | YES |
| 2 | Go: `-live-feed` and feed-dependent URLs, including `Alpaca.Quote`'s feed; the IEX tail in `server.chartBars` with `foldTail` and `iex_from`; `harness/market/live` with `parseMessages`, `subscriptionChanges`, `backoff`, `wantedSymbols`, and the `Hub` on `coder/websocket`; Tests: message parsing (each `T`, unknown, errors), subscription diffs, backoff after 406, symbol cap, `foldTail` across the seam for `1Min`/`1Hour`/`1Day`, the `sip` branch (no clamp, no tail), and a hub run against a local WebSocket test server (connect when listening, resubscribe, drop a slow listener, disconnect when idle, reconnect) | NO |
| 3 | Go route `GET /market/stream` (SSE, heartbeat, validation, `TOOL_UNAVAILABLE`); Bun proxy streaming with abort. Tests: event formatting, symbol validation, the stream ending when the client leaves. Check with `curl -N` through the proxy on `-live-feed test`, including a 30 s quiet period and a closed client | YES |
| 4 | Web: `bucketStart`, `applyTrade`, `liveCandle`, `streamSymbols`, `liveEquity`, `positionPnl` with tests (including a minute bar after the next minute's trade); the ref-held live layer; `EventSource` subscription; chart `updateCandle`, lighter IEX volume, stream status; live header equity, positions, and position-line P&L. Browser check: on `-live-feed test`, the stream and live candles; during market hours on `iex`, the seam, the lighter IEX volume, live equity and P&L, a reconnect, and a hidden tab | YES |
| 5 | README: the live feed, `-live-feed`, IEX against SIP, and the stream route | NO |
