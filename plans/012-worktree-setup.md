# Plan: Worktree Setup

Status: `COMPLETE`

Date: 2026-12-04

## Goal

Make worktrees made by any tool, including Orca, ready to use without manual steps: copy `.env` into every new worktree automatically, and have the `implement` skill work in the worktree it is already in instead of always creating one under `.worktrees/`.

## Out of Scope

- Orca-specific configuration or scripts *(superseded 2026-12-04: Orca bypasses git hooks, see Risk 1; `orca.yaml` is now in scope)*
- Copying files other than `.env`
- Changing where worktrees live: `.worktrees/<name>` stays the default when the skill must create one
- Any change to the Go harness, web, or evals

## Context

- *Initial problem:* the user creates worktrees in Orca, which puts them in `~/orca/workspaces/dari/<name>`. Those worktrees have no `.env`, because `.gitignore` excludes it, and the `Makefile` needs `.env` for every target. The `implement` skill, step 2, always runs `git worktree add .worktrees/<name>`. So a session started in an Orca worktree makes a second worktree that Orca does not show.
- *Currently built:* the `implement` skill (`.claude/skills/implement/SKILL.md`, step 2) creates the worktree and copies `.env` by hand. The repo has no git hooks: `.git/hooks` holds only samples, and `core.hooksPath` is unset.
- *Verified:* `git worktree add` (git 2.54) runs the `post-checkout` hook inside the new worktree, with a previous HEAD of all zeros. A test hook in a scratch repo copied `.env` from the main checkout into the new worktree.
- *Missing:* a versioned hook, a way to turn it on once per clone, and a skill rule for reusing the current worktree.
- *Found after merge:* the hook never fires for Orca worktrees. The Orca app bundle (`/Applications/Orca.app/Contents/Resources/app.asar`) runs `git worktree add --detach --no-checkout`, and runs some git commands with `-c core.hooksPath=/dev/null`. The reflog of the `feat-charts` Orca worktree shows creation, then a separate `checkout: moving from 803712f to alan-cho/feat/charts` 20 seconds later, whose previous HEAD is not all zeros. That worktree got no `.env`. Orca instead runs `scripts.setup` from an `orca.yaml` committed at the repo root after it creates a worktree, once the user approves the script.
- *Verified:* `orca worktree create` from the CLI does a plain checkout, so the git hook fires there. With `core.hooksPath` unset, a CLI worktree made with `--setup run` got `.env` from `orca.yaml`, and one made with `--setup skip` did not.

## Design

```
 Orca / git worktree add ──(1) checks out──► new worktree
 git ──(2) runs, previous HEAD = 0000…──► .githooks/post-checkout (from the main checkout, via core.hooksPath)
 post-checkout ──(3) main checkout has .env and the worktree does not──► copies .env into the worktree
 make hooks ──(0) once per clone──► git config core.hooksPath <main checkout>/.githooks
 Orca ──(4) after creating a worktree, runs in it──► orca.yaml scripts.setup
 orca.yaml scripts.setup ──(5) worktree has no .env──► copies .env from the main checkout
 implement step 2:
   inside a linked worktree (git-dir ≠ git-common-dir), on a branch that is not main
     ──► use it; rename the branch to <type>/<name> if needed; rebase onto origin/main; copy .env if missing
   otherwise ──► git worktree add .worktrees/<name> as today
```

- The hook only acts when the previous HEAD is all zeros, which happens on worktree creation and not on ordinary branch switches. It never overwrites an existing `.env`.
- `core.hooksPath` is set to an absolute path under the main checkout, found with `git rev-parse --path-format=absolute --git-common-dir`. Every worktree then uses the same hook, even ones branched from a commit that predates it.
- The skill copies `.env` itself as a fallback, for when the hook did not run (hooks not installed, or a tool that creates worktrees with `--no-checkout`).
- README `Requirements` gains `make hooks`.
- `orca.yaml` copies `.env` the same way as the hook: it finds the main checkout with `git rev-parse --git-common-dir`, runs in `ORCA_WORKTREE_PATH` (the current directory if unset), and never overwrites an existing `.env`. The git hook stays for worktrees made by plain git or the `implement` skill.

## Pattern

None. This is repository tooling with no architectural pattern.

## Accepted Decisions

- 2026-12-04 - Use a git `post-checkout` hook rather than an Orca setting: it works for any tool that creates worktrees, and it is versioned in the repo.
- 2026-12-04 - Turn the hook on with an opt-in `make hooks` target: git does not run hooks from a repo without a per-clone config step.
- 2026-12-04 - Add an `orca.yaml` setup script alongside the hook: Orca creates worktrees with `--no-checkout` and hooks turned off, so the hook alone never covers Orca. Supersedes the first decision's claim that the hook works for any tool.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | Orca creates worktrees without a checkout, or with something other than git, so the hook never runs | MINOR | MITIGATED | Happened: Orca uses `--no-checkout` and `core.hooksPath=/dev/null`. `orca.yaml` `scripts.setup` copies `.env`; the skill fallback stays |
| 2 | The main checkout switches to a branch without `.githooks`, so new worktrees get no `.env` | MINOR | ACCEPTED | The main checkout stays on `main` in this workflow, and the skill fallback still copies `.env` |
| 3 | The skill reuses a worktree that already has unrelated commits | MINOR | MITIGATED | Reuse only when the branch has no commits beyond `origin/main` (`git rev-list origin/main..HEAD` is empty); otherwise create a new worktree |
| 4 | `.env` holds the Alpaca keys and is copied into more directories | MINOR | ACCEPTED | Same user and machine, paper keys only (plan 011 decision) |
| 5 | Orca reads `orca.yaml` from the base ref, so worktrees branched from a commit before it get no setup script | MINOR | ACCEPTED | New worktrees branch from `main`, which has it after merge; the skill fallback covers the rest |
| 6 | Orca skips the setup script until the user approves it, and asks again when the script changes | MINOR | ACCEPTED | One approval per change, in Orca's UI; the script is short enough to read |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/012-worktree-setup.md` | YES |
| 2 | `.githooks/post-checkout`, `make hooks`, README; verify that a new worktree gets `.env` and that a branch switch does nothing | YES |
| 3 | `implement` skill step 2: reuse the current worktree, with the fallback `.env` copy | YES |
| 4 | `orca.yaml` setup script that copies `.env`, README; verify that an Orca worktree gets `.env` | YES |
