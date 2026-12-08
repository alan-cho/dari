# Plan: Market Tools

Status: `COMPLETE`

Date: 2026-12-04

## Goal

Let the model see US market data and act on a paper-trading account through five narrow, harness-owned tools, while all analysis (indicators, backtests, metrics) stays in scripts the model writes and runs with `bash`.

## Out of Scope

- Live (real-money) trading, or any broker endpoint other than Alpaca paper
- Markets other than US equities and ETFs; options, crypto, futures
- Scheduled or autonomous runs; the agent acts only inside a user or eval request, as today
- Streaming quotes (websockets), news, fundamentals; corporate actions beyond split/dividend-adjusted bars
- A harness-provided indicator library, backtester, or strategy library: the model scripts these
- Sandboxing `bash` (still the future sandbox plan from 008)
- Rich rendering of market tool calls: the CLI and web show them as `name {json}` lines (`harness/repl/render.go`, `web/client/session/tools.ts`)
- A score target for the market suite: the user will retrain an open-source model for trading

## Context

- *Initial problem:* the harness exists to build trading strategies (`CLAUDE.md`, `BUILDING_STRATEGIES.md`), but the model has no market data and cannot place orders.
- *Currently built:*
  - A ReAct loop (`harness/agent/loop.go`) that dispatches `tool_use` blocks through a name-keyed registry (`harness/tools/registry.go`). Every tool has the handler signature `func(ctx, Settings, json.RawMessage) Result`, and tool failures go back to the model as `is_error`. `runLoop` takes a `modelCall` parameter, so a scripted model can drive it.
  - One tool, `bash` (`harness/tools/bash.go`). It runs in `WORKSPACE`, inherits the server's full environment (there is no `command.Env`), and parses `timeout_s` as `*int`.
  - `tools.Load` (`harness/tools/config.go`) reads `TOOLS` and creates `WORKSPACE/.dari/outputs`. It is called by both the server (`agent.CreateClient`) and `cmd/eval`.
  - The Makefile loads and exports `.env` into every target.
  - `STRATEGY=plan` runs the tool loop in both its planning and its answer pass (`harness/agent/strategy.go`).
  - Evals (`harness/eval`): fixed `Suites`, sent as one `{Input}` per case to a single running server. A case whose request fails is recorded as `RequestFailed` before grading (`run.go`). Answers are graded by first-word exact match (`grade.go` `normalize`).
- *Past results:* plan 008 ran `llama3.2:3b` with `bash`. The score dropped from 9/15 to 4/15, and 3 of 7 calls failed because `timeout_s` was sent as `"60"`. Plan 008 also decided that no broker credentials go in the environment while `bash` is unsandboxed.
- *Missing:*
  - A broker boundary that holds the credentials.
  - Tools for market data, account state, and orders.
  - A deterministic broker for tests and evals.
  - Lenient input parsing for small models.
  - A numeric grader and per-case broker state for evals.

## Design

### Tools vs scripts

A tool exists only where the harness must hold a secret or enforce a limit. Everything the model can compute from files is a script.

| Need | Where | Why |
| ---- | ----- | --- |
| Historical bars (split- and dividend-adjusted) | `bars` tool, which writes a CSV to the workspace | Needs credentials; the CSV is the hand-off to scripts |
| Latest quote | `quote` tool | Needs credentials |
| Cash, equity, positions, open orders, and the market clock | `account` tool | Needs credentials; the clock tells the model the time and whether the market is open |
| Submit an order | `place_order` tool | Needs credentials, and the harness enforces limits |
| Cancel an order | `cancel_order` tool | Needs credentials |
| Indicators, signals, backtests, metrics, robustness tests | Scripts run with `bash` | Pure computation over the CSVs |

### Flow

```
 user / eval ──(1) POST /messages──► server ──► agent loop
 agent loop ──(2) tool_use──► tools registry
   all market tools ──(3) parse leniently: symbols uppercased and checked against ^[A-Z.]{1,10}$;
                          numbers accepted as JSON numbers or numeric strings
   bars        ──(4) Broker.Bars (paged, row cap)──► broker
               ──(5) writes WORKSPACE/data/<SYMBOL>_<timeframe>_<start>_<end>.csv
               ──(6) result: path, row count, first and last rows, and whether the cap truncated it
   quote / account ──(4) Broker.*──► result as compact JSON
   place_order ──(4a) limit check: reference price = limit price, else quote ask (buy) or bid (sell);
                      reference price missing or ≤ 0 → reject; qty × reference > MAX_ORDER_NOTIONAL → reject
               ──(4b) Broker.PlaceOrder with client_order_id = tool_use id
   place_order / cancel_order ──(4c) appends {time, tool_use_id, request, outcome} to ORDER_LOG
                                     (submitted, rejected by the limit check, rejected by the broker, cancelled)
   bash        ──(7) runs scripts that read WORKSPACE/data/*.csv, with broker and API credentials removed from its env
 broker (harness/market):
   Broker interface ◄── alpaca adapter (net/http with a timeout; paper and data URLs are constants;
                                         bars: SIP feed, adjustment=all; quote: IEX feed)
                    ◄── fixture adapter (FIXTURE_DIR CSVs, fixed clock, quote = the bar close at the clock time,
                                         market orders fill at the quote, cash and positions update,
                                         state resets on POST /fixture/reset when BROKER=fixture)
```

- **New package `harness/market`.**
  - The `Broker` interface (`Bars`, `Quote`, `Account`, `PlaceOrder`, `CancelOrder`) and the domain types (`Bar`, `Quote`, `Account`, `Position`, `Order`, `Clock`).
  - `market.Load` reads the broker config. It is called only by `agent.CreateClient`, never by `cmd/eval`.
  - Adapters translate broker responses into these types, so tools never see Alpaca JSON.
- **Alpaca adapter.** Uses `net/http` with a 30-second client timeout and follows `next_page_token` until all bars are fetched or `MAX_BAR_ROWS` is reached. Rate-limit and HTTP errors become `is_error` results. Tests use `httptest` with responses written by hand from Alpaca's documentation, so no credentials are needed.
- **Settings.** `tools.Settings` gains `Broker market.Broker`, `MaxOrderNotional`, and `OrderLog`. `prepareWorkspace` also creates `WORKSPACE/data`.
- **Lenient numbers.** A shared `lenientNumber` JSON type accepts `10`, `"10"`, and `"10.0"`. It is used by every market tool and by `bash`'s `timeout_s`, which fixes the plan 008 failure. `qty` must be a whole number of shares. `bars.start` and `bars.end` accept `YYYY-MM-DD` or RFC 3339. `end` defaults to the clock time and `start` to 1 year earlier. `timeframe` is one of `1Min`, `5Min`, `15Min`, `1Hour`, `1Day` and defaults to `1Day`.
- **Order log.** `ORDER_LOG` is a path that must lie outside `WORKSPACE`, so the model's `bash` cannot edit the file the grader reads. If the append fails after the broker accepted an order, the tool still returns success and adds a warning line. It does not return `is_error`, which would invite a retry and a duplicate order.
- **`bash` hardening.** `bash` gets the server's environment with `ALPACA_*` and `ANTHROPIC_*` removed. A denylist is used instead of an allowlist so interpreters and toolchains keep working. `prepareWorkspace` rejects a `WORKSPACE` that is the server's working directory or one of its parents, so the repo and its `.env` are not inside the workspace.
- **Plan strategy.** The planning pass of `STRATEGY=plan` runs without `place_order` and `cancel_order`, so orders can only be placed in the answer pass.
- **Config.** These variables are read only when a market tool is in `TOOLS`:
  - `BROKER` (`alpaca` | `fixture`)
  - `ALPACA_API_KEY_ID` and `ALPACA_API_SECRET_KEY` (alpaca only)
  - `FIXTURE_DIR` (fixture only)
  - `MAX_ORDER_NOTIONAL`, `MAX_BAR_ROWS`, `ORDER_LOG`
  - New error code `BrokerSetup` for startup failures. Broker failures during a turn are `is_error` results.
- **Evals.**
  - A new `market` suite and a `run:eval:market` target, which forces `BROKER=fixture`, `FIXTURE_DIR=evals/suites/market/fixture`, a fresh temporary `WORKSPACE`, and `ORDER_LOG`. `cmd/eval` refuses to run the `market` suite unless `BROKER=fixture`. An optional `SUITES` list selects which suites run.
  - Before each case, `cmd/eval` resets the fixture and records `ORDER_LOG`'s size. After the case, the grader reads only the lines appended since then.
  - Data cases use a numeric grader with a relative tolerance, and their prompts state the rounding.
  - Action cases are graded from the order log even when the request failed.
  - Comparison: market tools against `bash` only, with the fixture CSVs copied into the workspace beforehand.
  - `harness/agent` gets a test in which a scripted `modelCall` drives the full loop against the fixture: fetch bars, read the account, place an order. This proves the tools work end to end whatever the model scores.

## Pattern

- [Gatekeeper](https://learn.microsoft.com/en-us/azure/architecture/patterns/gatekeeper): the market tools are the only route to the broker that the harness offers. They hold the credentials and validate every order.
- [Anti-Corruption Layer](https://learn.microsoft.com/en-us/azure/architecture/patterns/anti-corruption-layer): `harness/market`'s domain types shield the tools from Alpaca's API, as `harness/api` shields the SDK in plan 004. The `fixture` adapter plugs in behind the same interface (ports and adapters).
- The registry from plan 008: new tools are added as entries behind the existing handler signature, and the loop does not change.

## Accepted Decisions

- 2026-12-08 - The fixture broker and the market eval suite are removed (plan 016, task 7): no model is being trained yet. The fixture decisions below are kept for history.
- 2026-12-04 - US equities through Alpaca: the only popular free API that serves both market data and a paper-trading broker from one account.
- 2026-12-04 - Paper trading only, and no live URL can be configured: a malformed call from a small open model must never become a real trade.
- 2026-12-04 - Tools only where the harness holds a secret or enforces a limit; analysis stays in `bash` scripts: follows FreeHand.
- 2026-12-04 - Request-driven only: the same stateless flow as plans 004 and 008; scheduling is a later plan.
- 2026-12-04 - Five tools (`bars`, `quote`, `account`, `place_order`, `cancel_order`), each doing one narrow job: confirmed by the user.
- 2026-12-04 - The market suite runs on the configured `MODEL` with no score target: the user plans to retrain an open-source trading model, so this plan builds the interface and its measurement.
- 2026-12-04 - Paper Alpaca keys may sit in the server environment while `bash` is unsandboxed. This overrides plan 008's no-credentials rule for paper keys only: losses are fake money, and the harness removes the keys from `bash`'s environment and keeps the repo out of the workspace. Any live-trading plan must sandbox `bash` first.
- 2026-12-04 - Duplicate orders after a failed and resent request are accepted: paper money; the order log and `account` make them visible.
- 2026-12-04 - Tool handlers receive a `Call{ID, Input}` instead of the raw input: `place_order` needs the `tool_use` id for `client_order_id` and the order log. The loop passes the id it already has, a one-line change.
- 2026-12-04 - Order log outcomes are `submitted`, `rejected_by_harness` (bad input or over the limit), `rejected_by_broker`, `cancelled`, and `cancel_failed`.
- 2026-12-04 - The market fixture uses made-up tickers (`ACME`, `BOLT`) with seeded random-walk daily bars from 2025-05-01 to 2026-06-01: the model cannot answer from memory, and every expected answer is computed from the committed CSVs.
- 2026-12-04 - Numeric tolerances are just over half a rounding step (0.0051 for 2 decimals, 0.051 for 1 decimal): a first run with ±0.1 let a wrong method (open instead of close) pass.
- 2026-12-04 - `SUITES` defaults to `knowledge`, `logic`, and `coding`, so `make run:eval` is unchanged. `market` runs only through `make run:eval:market`, which takes `MARKET_TOOLS` (default: all market tools plus `bash`). When `bars` is not among them, the fixture CSVs are copied into `WORKSPACE/data`.
- 2026-12-04 - Bars are adjusted (`adjustment=all`) and come from the SIP feed: required by `BUILDING_STRATEGIES.md` §2, and free for data older than 15 minutes.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | `bash` runs unsandboxed as the server's user. Even with broker and API credentials removed from its env, the model can read the Alpaca keys from `.env` (exported by the Makefile), from `ps eww <server pid>`, or from `/proc/<pid>/environ`, and then trade around the order limits. This weakens plan 008's no-credentials rule. | BLOCKING | ACCEPTED | Paper keys only. `bash`'s environment drops `ALPACA_*` and `ANTHROPIC_*`, and a `WORKSPACE` containing the repo is refused. A model can still read the keys by absolute path or from the process list; the user accepted this for paper money. Live trading requires the sandbox plan. |
| 2 | The model does not know today's date and asks for bars over wrong ranges | MINOR | MITIGATED | `account` returns the clock; `bars` defaults `end` to the clock time |
| 3 | A request fails after `place_order` succeeded. The user resends the request, the model makes a new `tool_use` id, and the order is placed twice (Alpaca paper queues orders outside market hours rather than rejecting them). | MINOR | ACCEPTED | Paper money; every order is in `ORDER_LOG`, and `account` shows open orders and positions |
| 4 | Eval results depend on live data or leak state between cases | BLOCKING | MITIGATED | Fixture broker, per-case reset and order-log slice, a fresh workspace, and `cmd/eval` refusing to run `market` unless `BROKER=fixture` |
| 5 | The local model may score about 0 on the market suite | MINOR | ACCEPTED | The user will retrain a trading model; a scripted-model loop test proves the tools work on their own |
| 6 | A missing or zero quote lets an order of any size pass the notional limit | BLOCKING | MITIGATED | Reject when the reference price is missing or ≤ 0 |
| 7 | A `bars` symbol such as `../x` writes outside the workspace | BLOCKING | MITIGATED | Every tool uppercases and checks symbols; `prepareWorkspace` creates `data/` |
| 8 | Exact-match grading fails on `1234.50` against `1234.5` and strips signs | BLOCKING | MITIGATED | Numeric grader with a tolerance |
| 9 | A broker call hangs a turn, or long ranges are silently cut short | MINOR | MITIGATED | Client timeout, paging, `MAX_BAR_ROWS`, and the result reports truncation |
| 10 | Raw bars show false drawdowns at splits | MINOR | MITIGATED | `adjustment=all` |
| 11 | Small models send `"aapl"`, `"10"`, or vague dates and fail validation | MINOR | MITIGATED | Lenient parsing and defaults, also applied to `bash` `timeout_s` |
| 12 | `STRATEGY=plan` places orders during its planning pass | MINOR | MITIGATED | The planning pass runs without the order tools |
| 13 | `cmd/eval` calls `tools.Load` and fails with `BrokerSetup` | MINOR | MITIGATED | Broker setup moves to `market.Load`, called only by the server |
| 14 | The model can edit the order log in its workspace | MINOR | MITIGATED | `ORDER_LOG` must lie outside `WORKSPACE` |
| 15 | The `httptest` fixtures for latest quote (`/v2/stocks/quotes/latest`), cancel (`DELETE /v2/orders/{id}` → 204), and clock (`/v2/clock`) were written from memory, because those Alpaca doc pages returned 404 during the build. Bars, orders, account, and positions were checked against the docs. If a shape is wrong, the adapter fails on a live paper account. | MINOR | OPEN | Run each tool once against a real paper account before relying on them |
| 16 | On the free plan, SIP bars from the last 15 minutes are refused | MINOR | MITIGATED | The adapter moves `end` back to 16 minutes before now |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/011-market-tools.md` | YES |
| 2 | Shared lenient number type, applied to `bash` `timeout_s`; `bash` env denylist and the `WORKSPACE` check, with tests showing a parent `ALPACA_*` variable is not visible and a repo `WORKSPACE` is refused; run the existing evals | YES |
| 3 | `harness/market`: `Broker` interface, domain types, `fixture` adapter, `market.Load` (fixture only), and the `BrokerSetup` code, with tests | YES |
| 4 | Read tools (`bars`, `quote`, `account`), symbol and date parsing, `data/` dir, with fixture tests | YES |
| 5 | Order tools (`place_order`, `cancel_order`), notional limit, `ORDER_LOG`, order tools removed from the planning pass, with fixture tests | YES |
| 6 | Scripted-model loop test against the fixture, covering bars, account, and order | YES |
| 7 | `alpaca` adapter (paper URLs, SIP adjusted bars, IEX quote, paging, timeout), enabled in `market.Load`, with `httptest` tests | YES |
| 8 | `.env.example` and README: Alpaca paper setup, new variables, plain rendering of market tools | YES |
| 9 | `market` suite: fixture data, numeric grader, action grading from the log slice, fixture reset, `SUITES`, and `run:eval:market`; run with market tools and with `bash` only on the local model and record the results | YES |

## Results

### Task 2: lenient `timeout_s` and `bash` env scrubbing

One run at `d018aae` plus the task 2 changes, `llama3.2:3b`, `STRATEGY=single`, `TOOLS=bash`, `MAX_TURNS=10`, `BASH_TIMEOUT=60`, `TOOL_OUTPUT_MAX=20000`. Compared with plan 008's `bash` run.

| Run | Total | Knowledge | Logic | Coding | Tool calls | `is_error` results |
| --- | ----- | --------- | ----- | ------ | ---------- | ------------------ |
| Plan 008 (`56db839`) | 4/15 | 2/5 | 1/5 | 1/5 | 7 | 3 of them from `timeout_s: "60"` |
| Task 2 (`20261204-190033-d018aae`) | 5/15 | 4/5 | 1/5 | 0/5 | 9 | 0 from `timeout_s`; 2 calls sent `"60"` and ran |

- The two calls that sent `timeout_s` as `"60"` now run instead of failing.
- The remaining errors come from the model's own commands (shell syntax errors and files that do not exist).
- The ±1 case gap is within plan 007's run-to-run noise.

### Task 9: market suite

One run each at `9ef33e3` (a work-in-progress commit later squashed into the task 9 commit, with the same code), `llama3.2:3b`, `STRATEGY=single`, `MAX_TURNS=10`, 8 cases. Both runs use the fixture broker.

| Tools | Total | Data (5) | Actions (3) | Turns | Tool calls | Prompt tokens | Output tokens |
| ----- | ----- | -------- | ----------- | ----- | ---------- | ------------- | ------------- |
| `bash` + market tools (`20261204-191527`) | 2/8 | 1/5 | 1/3 | 16 | 8 | ~8.8k | ~1.1k |
| `bash` only, CSVs in `data/` (`20261204-191536`) | 0/8 | 0/5 | 0/3 | 14 | 7 | ~3.8k | ~1.5k |

- With the market tools, the model calls the right tool with valid inputs almost every time: `bars` with sensible dates, `account`, and `place_order`. It fails at the next step. It does arithmetic in its head instead of running a script over the CSV (one SMA answer was 43.67 against 91.60). It describes the cancel instead of calling `cancel_order`. It sends `qty: 1000` for a $900 budget.
- `bash` only scores 0. The model never finds or reads the files in `data/`, and it cannot place orders.
- An earlier run with ±0.1 tolerances scored 4/8, with one pass from the wrong method. One case failed with `TRUNCATED` at `MAX_TOKENS`. Expect several cases of run-to-run noise at this size.
- The scripted-model test (`harness/agent/market_test.go`) shows the tools work end to end, so the gap is the model. This is the baseline for the retrained trading model.
