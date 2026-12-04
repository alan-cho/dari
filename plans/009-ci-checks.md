# Plan: CI Checks

Status: `IN PROGRESS`

Date: 2026-12-04

## Goal

Run `make check` automatically on every pull request and every push to `main`, so a change cannot merge with broken formatting, builds, tests, or types.

## Out of Scope

- Running evals or the app in CI (needs a model and an API key)
- Branch protection rules (configured in GitHub settings by the user)
- Coverage thresholds, mutation-testing tools, linters beyond `go vet`
- Release builds or deploys
- Issue templates

## Context

- *Initial problem:* tests and checks only run when someone remembers to run `make check` locally. Nothing prevents a PR from breaking them, so tests rot.
- *Currently built:* `make check` runs gofmt, `go vet`, `go build`, `go test`, and a TypeScript typecheck of `web/client`, `web/server` and `web/shared`. There is no `.github/` directory.
- *Missing:* a CI workflow, and a `make check` that works on a clean checkout. It currently relies on a local `web/node_modules`, and it runs whatever `tsc` version `bunx` resolves at the time.

## Design

```
 GitHub (pull_request to main, push to main) ──(1) triggers──► .github/workflows/check.yml
 check.yml ──(2) sets up──► Go (version from go.mod), Bun
 check.yml ──(3) runs──► make check
 make check ──(4) installs──► web dependencies from bun.lock (frozen)
 make check ──(5) runs──► gofmt, vet, build, go test, tsc (version pinned in web/package.json)
 GitHub ──(6) shows──► pass or fail status on the PR
```

- CI calls `make check` and nothing else, so local and CI checks cannot drift apart.
- `typescript` becomes a pinned dev dependency in `web/package.json`, and `make check` uses the installed `tsc` instead of resolving one through `bunx`.
- `make check` runs `bun install --frozen-lockfile` in `web/` first, so it works on a fresh clone and fails if `bun.lock` is out of date.

## Pattern

- Continuous integration: every change is built and verified automatically before it merges ([Azure DevOps: What is continuous integration?](https://learn.microsoft.com/en-us/devops/develop/what-is-continuous-integration)).

## Accepted Decisions

- 2026-12-04 - CI runs only `make check`: one source of truth for what "passing" means.
- 2026-12-04 - Pin `typescript` in `web/package.json`: typecheck results must not change because a new compiler version was released.
- 2026-12-04 - Pin Bun in CI to the local version (1.4.5) and run `tsc` through Bun: the lockfile format matches, and no Node install is needed.

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/009-ci-checks.md` | YES |
| 2 | Pin `typescript` in `web/package.json`; `make check` installs web dependencies frozen and uses the local `tsc` | YES |
| 3 | Add `.github/workflows/check.yml` running `make check` on pull requests and pushes to `main` | YES |
| 4 | Add `.github/pull_request_template.md` (Summary, Plan, Changes, Tests, Verification) | YES |
| 5 | Open the PR and confirm the workflow passes on GitHub | NO |
