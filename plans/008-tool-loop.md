# Plan: Tool Loop and Bash Tool

Status: `COMPLETE`

Date: 2026-12-04

## Goal

Let the model act, not just answer: run a ReAct-style loop that executes tool calls until the model replies without one, and give it a single `bash` tool as the first step toward the FreeHand-style harness.

## Out of Scope

- Sandboxing or containerizing tool execution (next plan)
- Model-editable context file, append-only journal, session resume
- Showing a cost, time, or context meter to the model
- Rewriting the system prompt or wiring in `BUILDING_STRATEGIES.md`
- Tools other than `bash`, MCP, parallel tool execution
- Images, streaming, interrupting a running turn
- Rich rendering of tool calls in the CLI or web UI beyond plain lines
- New eval suites for agentic or trading tasks

## Context

- *Initial problem:* dari can only produce text. FreeHand (`microsoft/FreeHand`) shows a frontier model with one `bash` tool and a minimal harness can do better than harnesses that come with many built-in tools. Strategy research (data, backtests, out-of-sample validation) requires the model to run code.
- *Currently built:* `agent.Send` runs a strategy made of `complete` calls (`harness/agent/conversation.go`). `api.Message` is `{Role, Text}`, and the same shape is used in `web/shared/api.ts`. A `tool_use` stop reason fails with `UnsupportedToolUse`. Eval runs record per-result `messages`.
- *Missing:* messages built from content blocks, a loop that feeds tool results back to the model, a tool registry, a `bash` tool with model-set timeouts and output truncation, and config to turn tools on and set where they run.

## Design

```
 agent.Send ──(1) runs strategy──► strategy (single | plan)
 strategy ──(2) calls instead of complete──► loop
 loop:
   (3) Messages.New(transcript, tools) ──► assistant message (text + tool_use blocks)
   (4) stop_reason == tool_use ──► registry dispatches each tool_use by name ──► tool handler
   (5) tool handler ──returns──► tool_result block (content, is_error)
   (6) loop appends [assistant message, user message of tool_results] and goes back to (3)
   (7) stop_reason == end_turn ──► returns transcript, final text, summed usage
   (8) turn count > MAX_TURNS ──► returns TurnLimit error with the transcript so far
 bash handler:
   (a) runs `bash -c <command>` in WORKSPACE, in its own process group
   (b) kills the group after timeout_s (model-set, default BASH_TIMEOUT)
   (c) returns exit code + combined output, truncated in the middle past TOOL_OUTPUT_MAX;
       the full output is written to WORKSPACE/.dari/outputs/<id>.log and the path is named in the result
```

- `api.Message` becomes `{Role, Blocks}`. A `Block` is a tagged union of `text`, `tool_use` (`id`, `name`, `input`) and `tool_result` (`tool_use_id`, `content`, `is_error`). `Reply` stays the final assistant text.
- The tool registry is a `map[string]tool` keyed by name, holding the API definition and a pure handler signature `func(ctx, input) toolResult`. This follows the `strategies` map.
- A tool that fails (bad input, non-zero exit, timeout) returns an `is_error` result to the model. It is not a harness error. Only API failures, `max_tokens`, refusals and the turn limit end the loop with an error.
- The tool description tells the model it may set `timeout_s` and that long jobs can be detached (`nohup CMD > LOG 2>&1 &`) and read later. Nothing else about how to work goes in the prompt.
- New config: `TOOLS` (comma list, empty means none, validated against the registry), `WORKSPACE` (required when tools are enabled), `MAX_TURNS`, `BASH_TIMEOUT`, `TOOL_OUTPUT_MAX`. All are read with the existing `config.Require*` helpers.
- `UnsupportedToolUse` is removed. `TurnLimit` and `ToolSetup` (workspace missing or unwritable) are added to `harness/errors/codes.go`.
- The server validates block types and roles. The web client and REPL render `text` blocks as today, and render `tool_use` and `tool_result` as one plain line each (`$ command`, exit code).
- Eval records already store `messages`. Add the per-result tool call count and turn count so runs with and without tools can be compared.

## Pattern

- [ReAct](https://arxiv.org/abs/2210.03629): the model alternates reasoning and actions, and observations are fed back until it finishes. The loop follows Anthropic's [tool use](https://docs.anthropic.com/en/docs/build-with-claude/tool-use/overview) protocol: a `tool_use` stop is answered with `tool_result` blocks.
- Registry, in the same style as the strategy pattern from plan 007: tools are looked up by name behind one handler signature, so later tools or a sandboxed `bash` drop in without changing the loop.

## Accepted Decisions

- 2026-12-04 - One `bash` tool only, following FreeHand: the model builds what it needs from a shell instead of the harness predicting it with many tools.
- 2026-12-04 - Tools are opt-in through `TOOLS`, with none by default: existing text-only evals and the local `llama3.2:3b` setup keep working unchanged. FreeHand reports that this approach only pays off with frontier models.
- 2026-12-04 - `MAX_TURNS` is required: a safety limit on runaway loops and cost until the meter plan gives the model its own budget signal.
- 2026-12-04 - No sandbox in this plan: `bash` runs with the user's permissions inside `WORKSPACE`. Until the sandbox plan lands, run tool-enabled sessions only in a container or VM, with no broker or API credentials in the environment.
- 2026-12-04 - Tool failures go to the model as `is_error` results rather than harness errors, so the model can recover.
- 2026-12-04 - No `thinking` block type: the harness targets open-source models through Ollama, which neither signs thinking nor requires it to be passed back, so thinking blocks are dropped from the transcript.
- 2026-12-04 - Evals run against the local open-source model, not a frontier model: that is the model the harness is built for.

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/008-tool-loop.md` | YES |
| 2 | Block-based `api.Message` in Go and `web/shared/api.ts`; conversion to and from SDK params; server validation | YES |
| 3 | Tool registry, tool config (`TOOLS`, `WORKSPACE`, `MAX_TURNS`, `BASH_TIMEOUT`, `TOOL_OUTPUT_MAX`), new error codes | YES |
| 4 | Tool loop replacing `complete` in both strategies, with summed usage and the turn limit | YES |
| 5 | `bash` tool: process-group timeout, combined output, middle truncation, full output spilled to a file | YES |
| 6 | REPL and web render `tool_use` and `tool_result` as plain lines | YES |
| 7 | Eval records tool call and turn counts; run the coding suite with and without `TOOLS=bash` on the local open-source model and record results | YES |

## Results

One run each at `56db839`, `llama3.2:3b`, `STRATEGY=single`, 15 cases. Tools run: `MAX_TURNS=10`, `BASH_TIMEOUT=60`, `TOOL_OUTPUT_MAX=20000`.

| Tools  | Total | Knowledge | Logic | Coding | Turns | Tool calls | Prompt tokens | Output tokens |
| ------ | ----- | --------- | ----- | ------ | ----- | ---------- | ------------- | ------------- |
| none   | 9/15  | 3/5       | 5/5   | 1/5    | 15    | 0          | ~2.3k         | ~3.9k         |
| `bash` | 4/15  | 2/5       | 1/5   | 1/5    | 22    | 7          | ~7.4k         | ~2.1k         |

- `bash` hurts the 3B model: 9/15 to 4/15, mostly in logic. Coding is unchanged because the model never called the tool on coding cases.
- The tool calls are not useful: the model `echo`s its own reasoning, calls commands that do not exist (`gdpbycountry`), and answers right after the first result. Output tokens drop because replies get shorter, and `no_answer` rises.
- 3 of 7 calls failed with `is_error` because the model sent `timeout_s` as a JSON string (`"60"`). The loop returned the error as designed, but the model gave up instead of retrying.
- The loop, turn limit, and records worked end to end. Plan 007 showed ±1 case of run-to-run noise, which is far below this gap.
- Follow-up: try a larger open-source tool-calling model before drawing conclusions about the harness. Consider accepting numeric strings for `timeout_s`.
