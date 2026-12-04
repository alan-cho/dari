# Plan: Evals

Status: `COMPLETE`

Date: 2026-11-28

## Goal

Run a fixed 15-case benchmark sample against the local model through the dari server, and record each run with the harness commit so runs can be compared across harness versions.

## Out of Scope

- Displaying runs in the web frontend
- Multi-turn or tool-use evals
- LLM-as-judge grading
- Full benchmark sets, statistical significance, or contamination analysis
- Sandboxing generated code beyond a temp directory and a timeout

## Context

- *Initial problem:* there is no repeatable way to measure whether a harness change helps or hurts the model's answers.
- *Currently built:* the stateless `POST /messages` server (`harness/server`), the `api.Send` client (`harness/api`), and `START_SERVER` in the Makefile, which builds `.bin/server` and waits until it answers.
- *Missing:* case data, a runner, graders, a harness version, and run records.

## Design

```
 make run:eval ──(1) builds and starts──► dari server (.bin/server)
 cmd/eval ──(2) loads──► evals/suites/*/cases.jsonl
          ──(3) api.Send per case, single turn, no prior messages──► dari server ──► Ollama
          ──(4) grades reply: exact match (knowledge, logic) | go test in a temp dir (coding)
          ──(5) writes──► evals/runs/<timestamp>-<commit>.json
```

```
evals/
  suites/
    knowledge/cases.jsonl   5 MMLU, varied subjects: {id, source, prompt, choices, answer}
    logic/cases.jsonl       5 BBH (formal_fallacies, logical_deduction, boolean_expressions): {id, source, prompt, answer}
    coding/cases.jsonl      5 MultiPL-E humaneval-go: {id, source, prompt, entrypoint}
    coding/testdata/<id>_test.go   package solution; testdata keeps go build ./... from compiling it
  runs/                     committed run records
harness/eval/               pure stages: Load, Prompt, Grade, Record
harness/version/            Read() returns Harness{Commit, Dirty} from debug.ReadBuildInfo (vcs.revision, vcs.modified)
harness/cmd/eval/main.go
```

- Prompts ask the model to end with `Answer: <X>`. The grader takes the last match and normalizes case and whitespace.
- The coding grader takes the first fenced `go` block from the reply, writes it next to the case's test file in `os.MkdirTemp`, and runs `go test` with a timeout.
- Run record: `{startedAt, harness: {commit, dirty}, model, maxTokens, results: [{suite, id, status, reply, usage, durationMs, error}], summary: {<suite>: {passed, total, usage, durationMs}}}`.
- `status` is one of `passed`, `wrong_answer`, `no_answer`, `no_code`, `tests_failed`, `request_failed`, `grade_failed`.
- `cmd/eval` is built with `go build`, not `go run`, because only `go build` embeds the vcs info.
- New codes in `harness/errors` as needed, e.g. for unreadable cases and a failed record write.
- A later plan can display `evals/runs/` in the web frontend.

## Pattern

- [Pipes and Filters](https://learn.microsoft.com/en-us/azure/architecture/patterns/pipes-and-filters): load → send → grade → record as independent stages.
- The runner is another client of the plan 004 API contract, like the CLI and the web UI.

## Accepted Decisions

- [2026-11-28] - Cases come from MMLU, BIG-Bench Hard, and MultiPL-E HumanEval Go: `standard, public, and graded by script; Go grading needs no extra toolchain`
- [2026-11-28] - 5 cases per domain, each with a `source` field holding the original benchmark id: `fast feedback on a local model, traceable to the upstream benchmark`
- [2026-11-28] - Runs go through the HTTP server, not `agent.Send` directly: `the eval measures what the frontends actually use`
- [2026-11-28] - Run records are committed to git: `the history sits next to the commits it measured`
- [2026-11-28] - Coding tests live in `coding/testdata/` under `package solution`: `go tooling ignores testdata, and the grader drops the model's code in as solution.go next to the test`
- [2026-11-28] - Harness version is the git commit plus a dirty flag from the build info: `zero config; runs with uncommitted edits are allowed but marked`
- [2026-11-28] - `version.Read` fails with `MissingVersion` when there is no `vcs.revision` (e.g. `go run`): `a run record without a commit can't be compared, so it fails loudly like MissingEnv`
- [2026-11-28] - Results carry a `status` instead of a `passed` bool: `a run record shows why a case failed, and passed is derived from it`
- [2026-11-28] - Results record `usage` and `durationMs` of the `api.Send` call, and the summary totals both per suite: `tracks model efficiency alongside accuracy; grading time is excluded`

## Work Breakdown

| #   | Task                                                    | Completed |
| --- | ------------------------------------------------------- | --------- |
| 1   | Select and write the 15 cases and the Go test files     | `YES`     |
| 2   | Add the `version` package                               | `YES`     |
| 3   | Build the `eval` package: load, prompt, grade, record   | `YES`     |
| 4   | Add `cmd/eval` and the `run:eval` Makefile target       | `YES`     |
