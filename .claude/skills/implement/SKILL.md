---
name: implement
description: Standard workflow for implementing a feature, refactor, or fix in dari, from plan through branch, implementation, verification, and pull request. Use whenever starting code changes in this repository.
---

# Implement

Follow these steps, in order. Do not skip a step.

## 1. Plan

- Find the plan in `/plans` for the work. If none exists, or the work changes it, follow the `premortem` skill (`.claude/skills/premortem/SKILL.md`) to draft or revise it and get the user's approval before writing code.
- Set the plan's status to `IN PROGRESS` when implementation starts.

## 2. Branch

- Work in a worktree branched from the latest `main`, never on `main` itself.
- If the session already runs in a linked worktree (`git rev-parse --git-dir` differs from `git rev-parse --git-common-dir`), for example one Orca created, and its branch is not `main` and has no commits beyond `origin/main`, use it:
  ```
  git fetch origin
  test -z "$(git rev-list origin/main..HEAD)"
  git branch -m <type>/<name>
  git rebase --autostash origin/main
  test -f .env || cp "$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")/.env" .env
  ```
- Otherwise create one:
  ```
  git fetch origin
  git worktree add .worktrees/<name> -b <type>/<name> origin/main
  test -f .worktrees/<name>/.env || cp .env .worktrees/<name>/.env
  ```
- `<type>` matches the commit prefix (`feat`, `ref`, `fix`, `docs`, `chore`). `<name>` is short kebab-case, such as `tool-loop` for branch `feat/tool-loop`.
- One worktree and one branch per plan.

## 3. Implement

- Work through the plan's `Work Breakdown` in order, one commit per task. Mark the task `YES` in the same commit.
- Commit messages are `<type>: <lowercase summary>`, for example `feat: add bash tool`.
- Write tests as described in [Testing](#testing).
- Stop and ask the user before deviating from the plan's design or making a decision the plan does not cover. Record the answer under `Accepted Decisions`.

### Testing

A test exists to catch a specific failure. If it cannot fail, it does not belong in the PR.

- **Test logic that can break:** branches, boundaries, parsing, state transitions, error paths. Do not test struct conversions, environment lookups, trivial arithmetic, the standard library, the SDK, or anything the compiler already guarantees.
- **Test behavior, not implementation:** call the function through its inputs and assert on its outputs. A refactor that keeps behavior must not break the test. Assert on `herrors.Code`, never on error message text.
- **Keep logic pure so tests need no mocks:** put decisions in pure functions, and keep API calls, processes, and file I/O in a thin layer around them. Test the pure core. Verify the I/O layer by running the app.
- **Prove each test can fail:** after writing a test, break the code it covers (flip a condition, shift a boundary by one) and confirm the test fails, then restore the code. Delete any test that still passes.
- **Fix bugs test-first:** write a test that fails on the bug, then fix it.
- **Use table-driven tests** when one function has several cases. Each case gets a name that describes the behavior, such as `truncates long output in the middle`.
- **Model output quality belongs in evals,** not unit tests.

## 4. Verify

- Run `make check` (gofmt, vet, build, Go tests, TypeScript typecheck). It must pass before any commit is pushed.
- Exercise the change in the running app (`make run:cli`, `make run:web`) whenever behavior visible to the user changes.
- When a change can affect model performance, run `make run:eval`, commit the run record, and summarize the results in the plan's `Results` section against the previous baseline.
- Report failures as they are. Never skip, weaken, or delete a check to make it pass.

## 5. Pull Request

- Set the plan's status to `COMPLETE` once every task is `YES`.
- Push the branch and open a PR to `main` with `gh pr create`:
  - Title: same format as commit messages.
  - Body: fill in every section of `.github/pull_request_template.md` and pass it with `--body-file`. `gh pr create --body` skips the template.
  - `Tests` section: one line per added or changed test naming the failure it catches. Any deleted or weakened test is listed with the reason.
  - `Verification` section: check only what was actually run, and give the reason for anything not needed.
- Never merge. The user reviews and merges.
- After the merge, remove the worktree with `git worktree remove .worktrees/<name>`.
