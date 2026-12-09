# Plan: Thinking Setting

Status: `COMPLETE`

Date: 2026-12-09

## Goal

Add a `thinking` runtime setting that dari sends to Ollama on every model call, so thinking models such as Qwen3.5 and models fine-tuned without thinking both give usable replies.

## Out of Scope

- Showing the model's thinking in the CLI or web UI
- Keeping thinking blocks in the conversation history sent back to the model
- A thinking budget or effort level (Ollama ignores `budget_tokens`, see Context)
- Choosing thinking per model automatically
- Tagging order log entries with `thinking` (plan 013 tags only model, strategy, cap, and commit; `maxTokens` and `tools` are not tagged either)
- Restoring eval suites

## Context

- *Initial problem:* plan 020 risk 8. dari sends no `thinking` field, Ollama turns thinking on by default for Qwen3.5, and the fine-tuned `dari-20261209-191306-wikisql` model then writes its whole answer in the thinking block. dari drops thinking blocks (`fromResponse` in `harness/agent/params.go` keeps only text and tool use), so `Send` returns the empty text of the last message (`harness/agent/conversation.go`) with no error.
- *Measured on Ollama 0.40.18, `/v1/messages`, the endpoint dari uses:*

  Short answer ("What is 17*3?"):

  | Model | no `thinking` | `disabled` | `adaptive` | `enabled` (budget 1024) |
  | ----- | ------------- | ---------- | ---------- | ----------------------- |
  | `qwen3.5:4b` | thinking + text, 203 output tokens | text, 2 | thinking + text, 202 | thinking + text, 190 |
  | `llama3.2:3b` | text, 2 | text, 2 | text, 2 | text, 2 |
  | `dari-20261209-191306-wikisql` | thinking only, hit `max_tokens` | text | thinking only | thinking only |

  Tool call (one `quote` tool, "What is AAPL trading at right now?"):

  | Model | no `thinking` | `disabled` | `adaptive` |
  | ----- | ------------- | ---------- | ---------- |
  | `qwen3.5:4b` | thinking + `quote {AAPL}`, 130 tokens | `quote {AAPL}`, 26 | thinking + `quote {AAPL}`, 66 |
  | `dari-20261209-191306-wikisql` | thinking only, `end_turn` | text, `end_turn` | thinking only, `end_turn` |

  Plan step (`planSystem` from `harness/agent/strategy.go`, "Should I buy SPY if it dropped 3% today?", `qwen3.5:4b`): every mode writes the plan as visible text, so plan 007's answer step still sees it. No `thinking`: thinking + text, 1400 tokens. `adaptive`: thinking + text, 755. `disabled`: text, 971.

  - Models without thinking ignore the field, so it is safe to send to every model.
  - `max_tokens` caps thinking and text together: `qwen3.5:4b` with `max_tokens` 300 stopped inside its thinking, which dari reports as `TRUNCATED` (`isFinished` in `harness/agent/loop.go`). The largest measured turn above used 1400 of the default 4096.
  - Ollama accepted a `budget_tokens` larger than `max_tokens`, so it does not enforce the budget.
  - Ollama has no Modelfile parameter for thinking (`PARAMETER think` is rejected), so the request is the only place to set it.
- *Currently built (plan 013):*
  - `agent.Settings`, `DefaultSettings`, `MergeSettings`, `overlay`, `FromAPI`, and `Settings.API` in `harness/agent/settings.go`; `api.Settings` and `api.SettingOptions` in `harness/api/types.go`.
  - `GET /settings` returns `options: {strategy, tools}` from `agent.Client` (`harness/agent/client.go`).
  - `newParams` in `harness/agent/loop.go` builds every model call.
  - The CLI parses `/set` values by the default's JSON type (`parseValue` in `harness/repl/commands.go`), so a string setting needs no parser change.
  - Web: `strategy` is a select from `info.options.strategy` (`web/client/components/SettingsPanel.tsx`); `setText` in `web/client/state/settingsForm.ts` takes `"model" | "strategy"`; `Defaults = Required<Settings>` there, so every `Defaults` literal in the web tests must gain the new key; the header shows `model · strategy` (`web/client/components/Header.tsx`); `web/shared/api.ts` mirrors the Go types.
  - `cmd/eval` has one flag per setting (`harness/cmd/eval/args.go`) and preflights with `MergeSettings(FromAPI(info.Defaults), ...)`.
- *The Anthropic Go SDK* only warns about `enabled` for Claude model names (`thinking_warn.go`), so `adaptive` or `disabled` sent to Ollama prints nothing.

## Design

```
client ──(1) settings.thinking "auto" | "on" | "off" (optional)──► POST /messages
agent.MergeSettings ──(2) fills the default, rejects other values (BAD_REQUEST)──► agent.Settings.Thinking
newParams ──(3) thinkingParam: "on" → {type: adaptive}; "off" → {type: disabled}; "auto" or "" → no field──► Ollama /v1/messages
fromResponse ──(4) still keeps only text and tool use; thinking blocks are dropped as today
GET /settings ──(5) options.thinking ["auto", "on", "off"]──► CLI /set, web settings select, cmd/eval -thinking
```

- `thinking` is a string enum like `strategy`, not a boolean: the CLI parser, the web select, and `options` already handle enums.
- `auto` sends no field, so the model's own Ollama default applies, exactly as today. The zero value `""` behaves as `auto`, so a `Settings` built without `MergeSettings` (for example by `FromAPI` against an older server) never silently turns thinking on or off.
- `on` sends `adaptive`, which needs no budget.
- A pure `thinkingParam(Thinking) anthropic.ThinkingConfigParamUnion` maps the setting; `newParams` uses it.
- The web header shows thinking next to model and strategy when it is not `auto`.
- `runLoop` checks a finished loop: if no message it added has a text block or a tool use, the loop fails with `EMPTY_REPLY`, mapped to HTTP 422 in `harness/server/status.go` like `TRUNCATED`. A loop that ran tools and then ends with an empty message still succeeds, so a placed order is never hidden behind an error. The plan strategy's first step runs through the same loop, so an empty plan is caught too.

## Pattern

- Same as plan 013: [Web API design best practices](https://learn.microsoft.com/en-us/azure/architecture/best-practices/api-design). The option travels in each request, the server fills a default and validates it, and the response echoes the merged settings.

## Accepted Decisions

- 2026-12-09 - Thinking is a per-request setting, not a per-model rule: `chosen in plan 020; Ollama offers no Modelfile default, and the user picks the model per conversation anyway`
- 2026-12-09 - Values are an enum, with `on` sent as `adaptive` and `off` as `disabled`: `an enum reuses the strategy handling in every client; adaptive needs no budget, which Ollama ignores`
- 2026-12-09 - The default is `auto`, which sends no `thinking` field: `every existing conversation keeps exactly today's request; trained models opt into off`
- 2026-12-09 - A loop that produced no text and no tool use fails with `EMPTY_REPLY` (HTTP 422): `a blank answer is never silent, and the message points at /set thinking off`
- 2026-12-09 - `maxTokens` stays 4096 with thinking: `the largest measured turn used 1400 tokens, and TRUNCATED already explains the failure`
- 2026-12-09 - `EMPTY_REPLY` is client-fixable, so its detail reaches the client: `the hint to /set thinking off is the fix, and it was only in the server log`
- 2026-12-09 - Order log entries are not tagged with `thinking`: `outside the goal; plan 013 tags only model, strategy, cap, and commit`

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | The default decides behavior for every existing conversation: `on` or `auto` leave fine-tuned models empty; `off` silently removes thinking from base thinking models | `BLOCKING` | `MITIGATED` | the default is `auto`, which sends no field, so nothing changes until a user sets it; trained models use `/set thinking off`, and risk 2 makes the empty case visible |
| 2 | A reply that ends with only thinking (or nothing) gives the user a blank answer and no error, as the wikisql model does under `auto` and `on` | `BLOCKING` | `MITIGATED` | a finished turn whose reply has no text and no tool use fails with the new code `EMPTY_REPLY` (HTTP 422, like `TRUNCATED`); its message suggests `/set thinking off` |
| 3 | With thinking on, thinking tokens count against `maxTokens` (default 4096). A long thought hits the cap and the turn fails with `TRUNCATED` | `MINOR` | `ACCEPTED` | the largest measured turn used 1400 tokens; `TRUNCATED` already names the problem, and `/set maxTokens` raises the cap |
| 4 | A model sent `thinking` it does not support could fail the request | `MINOR` | `MITIGATED` | measured: `llama3.2:3b` ignores `adaptive`, `enabled`, and `disabled` |
| 5 | With thinking on, the plan strategy's reasoning could land only in thinking, leaving the answer step an empty plan (plan 007) | `MINOR` | `MITIGATED` | measured: `qwen3.5:4b` writes the plan as visible text in every mode; risk 2's `EMPTY_REPLY` catches models that do not |
| 6 | Tool calls could break when thinking is dropped from history or turned off | `MINOR` | `MITIGATED` | measured: `qwen3.5:4b` calls `quote` correctly in all three modes; task 4 repeats it through dari with a real tool |
| 7 | The implement skill wants `make run:eval` results when model behavior can change, but there are no suites | `MINOR` | `MITIGATED` | task 4 repeats the measurement tables above through `make run:cli` and records them in `Results` |
| 8 | dari drops thinking blocks, so with thinking on the user cannot see why a reply took long or used many tokens | `MINOR` | `ACCEPTED` | out of scope; output usage still counts thinking tokens |
| 9 | `EMPTY_REPLY` on a turn that already ran tools (for example `place_order`) would report an error for a conversation that did act | `MINOR` | `MITIGATED` | `EMPTY_REPLY` only when the whole loop produced no text and no tool use |

## Results

Measured through dari's server (`POST /messages`, as `make run:cli` sends it) on 2026-12-09, default `maxTokens` 4096. "Short" asks "What is 17*3? Reply with just the number." with no tools; "tool" asks for AAPL's price with only `quote` enabled. Numbers are output tokens, which include thinking.

| Model | `thinking` | Short | Tool |
| ----- | ---------- | ----- | ---- |
| `qwen3.5:4b` | `auto` | `51`, 197 | calls `quote`, answers, 656 |
| `qwen3.5:4b` | `on` | `51`, 137 | calls `quote`, answers, 217 |
| `qwen3.5:4b` | `off` | `51`, 2 | calls `quote`, answers, 72 |
| `llama3.2:3b` | `auto` / `on` / `off` | `51`, 2 each | calls `quote`, answers, 34–62 |
| `dari-20261209-191306-wikisql` | `auto` | SQL-shaped text, 25 | calls `quote`, then repeats `SELECT`, 293 |
| `dari-20261209-191306-wikisql` | `on` | `EMPTY_REPLY` | `TRUNCATED` |
| `dari-20261209-191306-wikisql` | `off` | `51`, 2 | `SELECT QUOTE FOR AAPL`, no tool call, 6 |

- Plan strategy, `qwen3.5:4b`, "Should I buy SPY if it dropped 3% today?": `off` answered in 9 s with 949 output tokens; `on` answered in 39 s with 4523. Both returned a visible answer, so plan 007's answer step works with thinking on. A first `on` run took about 44 minutes while three models were loaded in Ollama; the rerun with one loaded did not reproduce it.
- `thinking: "maybe"` returns `BAD_REQUEST` naming the allowed values; `GET /settings` reports `thinking` default `auto` and options `auto`, `on`, `off`.
- The wikisql model under `auto` varies between runs: with dari's 4096-token cap it sometimes closes its thinking and writes text, where the 600-token direct call in Context did not. It is only usable with `off`, and it forgets tools, as a model trained only on SQL is expected to.
- The `EMPTY_REPLY` response first carried no hint, because the server sends details only for client-fixable codes. `EMPTY_REPLY` joined that list, so clients see "try /set thinking off".

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `thinking` to `agent.Settings`, `api.Settings`, defaults, merge validation, `options`, `thinkingParam`, and `newParams` | `YES` |
| 2 | Add the setting to `web/shared/api.ts`, the settings panel, `setText`, the header, and the web test fixtures; add `-thinking` to `cmd/eval` | `YES` |
| 3 | Fail empty final replies with `EMPTY_REPLY` | `YES` |
| 4 | Update the README settings table and `model/README.md`; repeat the measurements through `make run:cli` with `qwen3.5:4b`, `llama3.2:3b`, and the wikisql model, including one tool call, and record them in `Results` | `YES` |
