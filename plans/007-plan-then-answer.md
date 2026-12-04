# Plan: Plan-Then-Answer

Status: `COMPLETE`

Date: 2026-11-28

## Goal

Get the model to think more by splitting each user input into two model calls: a reasoning/plan turn, then an answer turn conditioned on it. Measure the effect against the single-turn baseline with the existing eval suite.

## Out of Scope

- Native API `thinking` parameter (not supported by `llama3.2:3b` via Ollama)
- Self-consistency, self-refine, grounded feedback loops (future plans)
- Rendering intermediate turns specially in CLI or web UI
- Changing eval prompts, cases, or graders

## Context

- *Initial problem:* last eval run (`evals/runs/20261129-012549-adca5e7.json`) passed 7/15; the only reasoning aid is single-turn CoT text in `harness/eval/prompt.go`.
- *Currently built:* `agent.Send` (`harness/agent/conversation.go`) makes one `Messages.New` call and appends `[user, assistant]` to the transcript. Server (`harness/server/server.go`) calls it directly. Eval runner records only `Reply`.
- *Missing:* a way to compose several model calls per input, a switch to pick the strategy, and recording the strategy + intermediate messages in eval runs.

## Design

```
 agent.CreateClient ──(1) picks by STRATEGY env──► strategy func (single | plan), used by agent.Send
 plan strategy:
   (2) call A: transcript + user input, system = "Reason/plan only, do not give the final answer"
        ──► assistant plan
   (3) call B: transcript + input + plan + user "Now give your final answer."
        ──► assistant answer
   (4) returns transcript ++ [user input, assistant plan, user follow-up, assistant answer],
       Reply = answer, Usage = A + B
 eval ──(5) records strategy in run header and messages per result
```

- Intermediate turns are **visible**: they stay in the returned transcript, so later turns see them.
- Roles still alternate user/assistant, so no API changes to `api.Message`.
- Refactor `agent.Send` into a reusable single-call step (`complete(ctx, client, system, messages)`), and build both `Single` and `PlanThenAnswer` from it as pure compositions with the same signature as today's `Send`.
- `STRATEGY` env var is required like `MODEL` (no default), read in `agent.CreateClient` and `cmd/eval`, validated by a new `config.RequireOneOf`; an unknown value reuses `herrors.InvalidEnv`.
- Eval record adds top-level `strategy` and per-result `messages` (`harness/eval/record.go`, `run.go`) so plans can be inspected and runs compared.
- Makefile: `make run:eval STRATEGY=plan` works through the existing `.env` export.

## Pattern

- [Sequential orchestration](https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/ai-agent-design-patterns#sequential-orchestration): each call's output is the next call's input.
- Strategy pattern: `single` and `plan` share one function signature, selected at startup, so further strategies (self-consistency, feedback loops) plug in the same way.

## Accepted Decisions

- 2026-11-28 - Plan → Answer first: simplest composition over a single call; good base for later strategies.
- 2026-11-28 - Intermediate turns visible in transcript: user preference; more context on later turns at the cost of tokens.
- 2026-11-28 - `STRATEGY` required with no default, reusing `InvalidEnv`: matches how every other env var is read.

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/007-plan-then-answer.md` | YES |
| 2 | Extract single-call step from `agent.Send`; add `Single` and `PlanThenAnswer` strategies with summed usage | YES |
| 3 | `STRATEGY` config; server uses selected strategy | YES |
| 4 | Eval record: `strategy` header and per-result `messages` | YES |
| 5 | Run evals for `single` and `plan`, commit both run records, compare | YES |


## Results

Two runs per strategy at `9e82f73`, `llama3.2:3b`, 15 cases.

| Strategy | Run 1 | Run 2 | Knowledge | Logic | Coding | Prompt tokens | Output tokens |
| -------- | ----- | ----- | --------- | ----- | ------ | ------------- | ------------- |
| `single` | 9/15  | 8/15  | 4, 4      | 4, 3  | 1, 1   | ~2.3k         | ~3.7k         |
| `plan`   | 8/15  | 7/15  | 3, 4      | 3, 2  | 2, 1   | ~9.9k         | ~5.7k         |

- `plan` shows no gain and is within noise of `single`, at ~4x prompt tokens, ~1.5x output tokens, and ~1.6x wall time.
- The plan turn ignores the "do not answer yet" system prompt: the eval user prompt asks for a final `Answer:` line, the 3B model follows the user message, and the answer turn copies the plan's answer. In practice `plan` became single-turn CoT plus an echo.
- Follow-up: next strategies should add new information between turns (self-consistency votes, or compiler feedback for coding) instead of re-asking the same model the same question.
