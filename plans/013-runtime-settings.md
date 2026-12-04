# Plan: Runtime Settings

Status: `COMPLETE`

Date: 2026-12-04

## Goal

Keep only credentials and listen addresses in `.env`. Let clients (CLI, web, eval) choose every per-conversation setting at runtime. Tag every order with the model and harness version that placed it.

## Out of Scope

- Server-side sessions or stored settings: the server stays stateless (plan 004)
- Persisting a client's chosen settings between runs
- Settings UI beyond plain slash commands in the CLI and web terminal
- Pulling Ollama models on demand when a request names a model that is not pulled
- Brokers other than Alpaca for live use; the fixture broker remains for evals only
- Tools to query or summarize the order log

## Context

- *Initial problem:* every setting is an environment variable read once at startup. Changing the model, the strategy or the tools means editing `.env` and restarting the server. Every tool user has to list the tools in `TOOLS`, which only exists so evals can compare runs with and without tools (plan 008).
- *Currently built:* `.env.example` lists 18 variables, read in these places:
  - `agent.CreateClient` (`harness/agent/client.go`): `MODEL`, `MAX_TOKENS`, `STRATEGY`.
  - `tools.Load` (`harness/tools/config.go`): `TOOLS`, `WORKSPACE`, `MAX_TURNS`, `BASH_TIMEOUT`, `TOOL_OUTPUT_MAX`.
  - `tools.LoadMarket` (`harness/tools/market.go`): `MAX_BAR_ROWS`, `MAX_ORDER_NOTIONAL`, `ORDER_LOG`.
  - `market.Load` (`harness/market/config.go`): `BROKER`, `FIXTURE_DIR`, `ALPACA_*`.
  - `SERVER_URL`: `cmd/server`, `cmd/cli` and `cmd/eval`. `web/server/main.ts`: `SERVER_URL` and `WEB_URL`.
  - `cmd/eval` (`harness/cmd/eval/main.go`):
    - Reads `MODEL`, `MAX_TOKENS` and `STRATEGY` to label the run record.
    - Calls `tools.Load` to decide whether to reset the fixture.
    - Reads `SUITES`.
    - Requires `BROKER=fixture` for the market suite, a safety gate so the suite never trades on Alpaca.
    - Reads `ORDER_LOG` because the order grader reads it.
  - The `Makefile` exports `.env` into every target and pulls `$(MODEL)`. `make server` uses `go run`, so the server binary carries no harness version. `version.Read` (`harness/version/version.go`) fails with `MISSING_VERSION` there.
  - README documents `TOOLS` as "empty by default".
- *Order log:* `tools.OrderLogEntry` (`harness/tools/orders.go`) records time, `tool_use_id`, input, outcome, and order. It does not record which model, strategy, or harness version placed the order, so the log is one undifferentiated list across every model.
- *Earlier decisions:*
  - Plan 004: "required env vars have no defaults", which plans 005 and 007 followed. Plan 004 also made the server stateless.
  - `api.SendRequest` carries only `messages` and `input`. `web/server/proxy.ts` forwards only `POST /messages`.
  - Plan 008: tools are opt-in.
  - Plan 011: `ORDER_LOG` must lie outside the workspace.
- *Missing:*
  - A settings object in the request, with defaults and validation.
  - A route to discover the settings.
  - Client commands to change them.
  - Eval runs that set settings per request.
  - Version-tagged order log entries.

## Design

### Where each variable goes

| Variable | Becomes | Why |
| -------- | ------- | --- |
| `ALPACA_API_KEY_ID`, `ALPACA_API_SECRET_KEY` | `.env` | Credentials |
| `SERVER_URL`, `WEB_URL` | `.env` | Fixed when the processes start and bind |
| `BROKER` | removed | Alpaca is the only live broker |
| `FIXTURE_DIR` | `cmd/server -fixture <dir>` | Only evals use the fixture broker; `run:eval:market` passes it |
| `WORKSPACE` | `cmd/server -model-workspace <dir>`, default `~/.dari/model-workspace` | The model's own folder. Renamed so it is clear whose workspace it is. Evals pass a temporary folder |
| `ORDER_LOG` | `cmd/server -order-log <file>`, default `~/.dari/orders.jsonl` | One audit log; entries are tagged with model and version (below) |
| `MAX_ORDER_NOTIONAL` | request setting `maxOrderNotional` | Per-conversation choice, bounded by a hard ceiling in code |
| `MODEL`, `MAX_TOKENS`, `STRATEGY` | request settings | Per-conversation choices |
| `TOOLS`, `MAX_TURNS`, `BASH_TIMEOUT`, `TOOL_OUTPUT_MAX`, `MAX_BAR_ROWS` | request settings | Per-conversation choices |
| `SUITES` | `cmd/eval -suites` | Picks what one eval run does |

- If a removed or moved variable is still set in the environment, `cmd/server` and `cmd/eval` fail at startup with `INVALID_ENV` and name what replaced it. Old `.env` files, which the worktree hook copies, then fail loudly instead of being ignored.
- At startup, `cmd/server` creates `~/.dari/model-workspace` and the order log's folder. It keeps the existing checks:
  - The model workspace must not contain the server directory.
  - The order log must lie outside the model workspace.
- Broker:
  - Without `-fixture`, the broker is Alpaca. Without Alpaca keys, it is absent: the server starts, and the market tools are unavailable.
  - With `-fixture`, the broker is the fixture, whether or not keys are set.

### Settings

- `api.Settings` (Go and TS) has these fields: `model`, `maxTokens`, `strategy`, `tools`, `maxTurns`, `bashTimeoutS`, `toolOutputMax`, `maxBarRows`, `maxOrderNotional`. Every field is a pointer (Go) or optional (TS), so "omitted" is distinct from `tools: []` or `0`.
- `agent.DefaultSettings` is the only table of defaults:

  | Setting | Default |
  | ------- | ------- |
  | `model` | `llama3.2:3b` |
  | `maxTokens` | 4096 |
  | `strategy` | `single` |
  | `tools` | every tool this server can run |
  | `maxTurns` | 20 |
  | `bashTimeoutS` | 120 |
  | `toolOutputMax` | 20000 |
  | `maxBarRows` | 10000 |
  | `maxOrderNotional` | 1000 |

- A tool can run when the server has what it needs:
  - `bash`: the model workspace.
  - `bars`: the model workspace and a broker.
  - `quote`, `account`, `place_order` and `cancel_order`: a broker.
- `agent.MergeSettings(defaults, request, limits, available) (Settings, error)` is a pure function:
  - An unknown key or a wrong type is `BAD_REQUEST`. The `settings` decoder disallows unknown fields.
  - Each number must be at least 1 and at most its ceiling in `agent.SettingLimits`, or the request is `BAD_REQUEST`. The ceilings are: `maxTokens` 32768, `maxTurns` 100, `bashTimeoutS` 3600, `toolOutputMax` 200000, `maxBarRows` 100000, `maxOrderNotional` 100000.
  - An unknown strategy or tool is `BAD_REQUEST`. A known tool the server cannot run is the new code `TOOL_UNAVAILABLE` (HTTP 400), naming what is missing.
- Routes:
  - `GET /settings` returns `{defaults, limits, options: {strategy, tools}, broker: "alpaca" | "fixture" | "none"}`.
  - `POST /messages` takes an optional `settings` object and echoes the merged settings.
  - `api.SettingsPath` is shared by Go and TS, and the web proxy forwards it.
- `agent.Client` keeps only startup state: the SDK client, the model workspace, the broker, the order log path, and the harness version. `agent.Send` takes the merged settings. The strategies, the loop, and the tools read their limits from those settings.

### Order log tagging

- Every `OrderLogEntry` gains `model`, `strategy`, `max_order_notional`, and `harness: {commit, dirty}`. The log stays one master file, and each line can be filtered by model or version, for example a retrained model tag such as `dari-trader:v3`.
- `cmd/server` reads `version.Read` at startup and fails with `MISSING_VERSION` when it is absent. `make server` builds `.bin/server` and runs it instead of `go run`, as `run:*` already do.

### Clients

- The CLI and web keep only the user's overrides and send just those, so a server restarted with fewer tools fails only the overrides that are no longer valid.
- Commands are handled by the client and are never sent to the model:
  - `/settings` fetches `GET /settings` and prints the merged settings, marking overrides.
  - `/set <key> <value>` parses the value by the type of the default: number, string, or comma list. `none` sets `tools` to the empty list.
  - `/reset <key>` drops one override, and `/reset` drops them all.
  - Any other line starting with `/` prints the command list.
- The command parsers are pure functions, in `harness/repl` (Go) and `web/client/session` (TS). If the server is down, `/set` and `/settings` print the same server error a message would.

### Eval

- `cmd/eval` takes these flags: `-model`, `-max-tokens`, `-strategy`, `-tools` (default none), `-max-turns`, `-bash-timeout`, `-tool-output-max`, `-max-bar-rows`, `-max-order-notional`, `-order-log`, `-suites`. Every request sends `tools` explicitly.
- Before the first case, `cmd/eval` checks its settings against `GET /settings` and stops on any error. For the market suite it also requires `broker == "fixture"`, which replaces the `BROKER` env gate.
- The run record stores the requested settings merged with the defaults from `GET /settings`. The fixture is reset when the requested tools include a market tool.
- Make targets:
  - `run:eval` passes `$(EVAL_FLAGS)`.
  - `run:eval:market` starts the server with `-fixture`, a temporary `-model-workspace`, and its own `-order-log`. It passes the same log to `cmd/eval`, along with `-suites market -tools $(MARKET_TOOLS)` and `$(EVAL_FLAGS)`.
  - The README shows `make run:eval EVAL_FLAGS='-strategy plan'`.

### Model pull

The Makefile keeps `DEFAULT_MODEL` for `make model`. An `agent` test reads the `Makefile` and fails if `DEFAULT_MODEL` differs from `DefaultSettings.Model`.

## Pattern

- [Web API design best practices](https://learn.microsoft.com/en-us/azure/architecture/best-practices/api-design): options travel in the request, with server-side validation and a consistent error body. Like the Anthropic Messages API, the client names `model` and `max_tokens` on each call.
- [External Configuration Store](https://learn.microsoft.com/en-us/azure/architecture/patterns/external-configuration-store) is the step to take if settings later need to persist or be shared. That is out of scope here.

## Accepted Decisions

- 2026-12-04 - `.env` holds only credentials and settings fixed before runtime; per-conversation settings move to the request: requested by the user. This supersedes the plan 004, 005 and 007 decisions that these settings are required env vars, and plan 008's `TOOLS` default of none.
- 2026-12-04 - Missing request settings take server defaults from one `agent.DefaultSettings` table, and every response echoes the merged settings: clients stay simple, and the echo keeps the choice visible. This supersedes plan 004's "no defaults" rule for per-request settings only.
- 2026-12-04 - ~~`MAX_ORDER_NOTIONAL` stays in `.env` as a hard cap.~~ Superseded below.
- 2026-12-04 - Tools default to every tool the server can run, including `place_order` and `cancel_order` when a broker is available: the account is paper-only, and every order is capped. This supersedes plans 008 and 011, where tools and order tools needed an explicit opt-in.
- 2026-12-04 - Clients change settings with `/set <key> <value>`, `/reset`, and `/settings`; settings last for the client session.
- 2026-12-04 - Request settings have ceilings in `agent.SettingLimits`: a client cannot send `maxTurns` or `maxBarRows` of a billion.
- 2026-12-04 - Clients send only their overrides, not the echoed settings.
- 2026-12-04 - Keep the harness market tools rather than Alpaca's MCP server: its 43–65 tool definitions are too many for the local model, and it would drop the order cap, the order log, CSV bars, the paper-only guarantee and the fixture broker for evals.
- 2026-12-04 - `.env` holds only `ALPACA_API_KEY_ID`, `ALPACA_API_SECRET_KEY`, `SERVER_URL`, and `WEB_URL`. Alpaca is the only live broker, so `BROKER` is removed. The fixture broker, the model workspace, and the order log become `cmd/server` flags with defaults under `~/.dari`. Confirmed by the user.
- 2026-12-04 - `WORKSPACE` is renamed to the model workspace (`-model-workspace`, `~/.dari/model-workspace`): it names whose folder it is. Requested by the user.
- 2026-12-04 - `maxOrderNotional` is a runtime setting with default 1000 and a ceiling of 100000 in `agent.SettingLimits`. Requested by the user; this supersedes keeping it in `.env`.
- 2026-12-04 - The order log stays one master file, and every entry carries `model`, `strategy`, `max_order_notional`, and the harness commit: orders can be attributed to a model iteration by filtering, without a file per version.
- 2026-12-04 - Tasks 2 and 3 land in one commit: the settings merge and the startup split change `agent.Client` together, so either half alone does not build.
- 2026-12-04 - Error responses gain a `detail` with the cause for client-fixable codes (`BAD_REQUEST`, `TOOL_UNAVAILABLE`, `NO_FIXTURE`): without it, `/set maxTurns 1000` shows only "request body is malformed". Server failures keep hiding their cause.
- 2026-12-04 - `MergeSettings` checks tools against the server's available list, and `GET /settings` returns that list: `cmd/eval` reuses the same check in its preflight.
- 2026-12-04 - `POST /settings` validates a settings object and returns the merged result, and `/set` calls it before keeping a change: a bad value is refused when it is typed, not on the next message, and the server stays the only place that validates.
- 2026-12-04 - A removed or moved variable still set in the environment fails startup: old `.env` files fail loudly instead of being ignored.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | Server-side defaults replace plan 004's "no defaults, fail loudly" rule, so a client that omits a setting silently gets one | BLOCKING | MITIGATED | One `agent.DefaultSettings` table; every response echoes the settings it used, and `GET /settings` returns the defaults |
| 2 | A runtime `maxOrderNotional` lets any client, or a prompt that reaches one, raise the order cap | MINOR | ACCEPTED | The user wants it configurable. The model itself cannot set settings, the ceiling is 100000, the account is paper-only, and every entry logs the cap that applied |
| 3 | Tools on by default bring back plan 008's score drop for clients that never `/set tools` | MINOR | ACCEPTED | Interactive use wants the tools on; evals set `tools` explicitly |
| 4 | A request names a model Ollama has not pulled | MINOR | MITIGATED | Fails with `API_REQUEST`; `make model` pulls the default, and a test keeps the two defaults equal |
| 5 | Go and TS cannot tell an omitted setting from `[]` or `0`, so an eval with no tools gets the server's default tools | BLOCKING | MITIGATED | Pointer and optional fields; eval always sends `tools` |
| 6 | The market eval stops resetting the fixture once it no longer reads `TOOLS` | BLOCKING | MITIGATED | Reset follows the requested `-tools` |
| 7 | A bad flag makes every eval case fail, and the useless run is still recorded | MINOR | MITIGATED | Preflight against `GET /settings` before the loop |
| 8 | Removing the env reads breaks `cmd/eval` before it is rewired | BLOCKING | MITIGATED | Eval is rewired in the same task as the env removal |
| 9 | The web client cannot reach `GET /settings` through the proxy | BLOCKING | MITIGATED | The proxy forwards `api.SettingsPath` |
| 10 | Old `.env` files still export `TOOLS` and the like, which are silently ignored | MINOR | MITIGATED | Startup fails with `INVALID_ENV` naming what replaced it |
| 11 | Unbounded request settings let a client run up broker calls or loops | MINOR | MITIGATED | `agent.SettingLimits` ceilings |
| 12 | With a broker configured, order tools are on in every chat by default | BLOCKING | ACCEPTED | The user keeps every tool on: orders are paper-only and capped |
| 13 | It is not defined which tools a server "can run" | MINOR | MITIGATED | Per-tool requirements listed in Design |
| 14 | Without the `BROKER` env gate, the market eval could trade on Alpaca | BLOCKING | MITIGATED | `cmd/eval` requires `GET /settings` to report `broker: "fixture"` before running the market suite |
| 15 | Order log entries cannot name the harness version when the server is run with `go run` | MINOR | MITIGATED | `make server` runs the built binary; the server fails at startup without a version |
| 16 | A missing `~/.dari` folder, or an unwritable home, fails the first `bars` or order call | MINOR | MITIGATED | `cmd/server` creates both folders at startup and fails with `TOOL_SETUP` if it cannot |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/013-runtime-settings.md` | YES |
| 2 | `api.Settings` in Go and TS, `DefaultSettings`, `SettingLimits`, tool availability, `MergeSettings`, `TOOL_UNAVAILABLE` code and status, `GET /settings` with `broker`, settings in the request and the echo, `agent.Send` takes settings. Tests: merge (omitted vs empty vs zero), ceilings, unknown key, unavailable tool | YES |
| 3 | Startup moves to flags: `-model-workspace`, `-order-log`, `-fixture`; Alpaca as the only live broker; removed-variable check; harness version at startup and `make server` on the binary; order log tagging. Rewire `cmd/eval` to flags, preflight with the fixture check, recorded settings, and fixture reset from `-tools`. Makefile `EVAL_FLAGS`, `MARKET_TOOLS`, `DEFAULT_MODEL` and its drift test; four-variable `.env.example`; README. Tests: removed-variable check, eval flag parsing, tagged log entries | YES |
| 4 | REPL `/settings`, `/set`, `/reset`. Tests: command parsing by default type, `none`, reset, unknown command | YES |
| 5 | Web proxy route for `/settings`, web `/settings`, `/set`, `/reset`. Typecheck, and run `make run:web` by hand | YES |
| 6 | Rerun the default suites with no tools and compare them with `evals/runs/20261204-182344-56db839.json`. Rerun `run:eval:market` with `EVAL_FLAGS='-max-turns 10 -bash-timeout 60'` and compare with plan 011's market run. Record both under `Results`; a gap within plan 007's ±1 case noise counts as unchanged | YES |

## Results

All runs are at `fdfea3d` on `llama3.2:3b`.

### Default suites, no tools

Three runs, with `make run:eval` and no flags, so the tool list is `[]`. Compared with the plan 008 baseline:

| Run | Knowledge | Logic | Coding | Total | Prompt tokens (k / l / c) |
| --- | --------- | ----- | ------ | ----- | ------------------------- |
| Baseline `20261204-182344-56db839` | 3/5 | 5/5 | 1/5 | 9/15 | 859 / 692 / 793 |
| `20261204-200703-fdfea3d` | 3/5 | 2/5 | 2/5 | 7/15 | 859 / 692 / 793 |
| `20261204-200742-fdfea3d` | 2/5 | 1/5 | 0/5 | 3/15 | 859 / 692 / 793 |
| `20261204-200815-fdfea3d` | 3/5 | 3/5 | 3/5 | 9/15 | 859 / 692 / 793 |

- **The model's input is unchanged.** Prompt token counts match the baseline exactly in every suite. The model, `maxTokens` and strategy are the same, and no tool definitions are sent. With no tools, the turn limit changing from 1 to 20 makes no difference, because the model ends after one turn either way.
- **The gap is sampling noise, and the noise is larger than plan 007 measured.** Earlier `single` runs on unchanged code scored logic 2, 4, 3 and 5 (`adca5e7`, `173744`, `173852`, `182344`). These three runs span 3 to 9 out of 15. Plan 007's ±1 estimate came from two runs and understates the spread.
- **Follow-up:** set a fixed sampling temperature or seed for evals, or run each comparison several times. Otherwise harness changes can't be told apart from noise.

### Market suite

One run, `make run:eval:market EVAL_FLAGS='-max-turns 10 -bash-timeout 60'` (`20261204-200838-fdfea3d`), with the fixture broker and all tools: **2/8**. That equals plan 011's run (`20261204-191527`, 2/8), and the prompt tokens are about the same (8.8k). The same two cases pass, `account_cash` and `buy_market`. The fixture safety check, the fixture reset and the order log all worked through the new server flags.
