# Plan: Premortem Skill

Status: `COMPLETE`

Date: 2026-12-04

## Goal

Add a `premortem` skill that Claude follows to draft and revise plans in `/plans` with the user, and to question the user in order to break the plan before implementation starts.

## Out of Scope

- Any change to the Go harness or what the local model can do
- Automating the `implement` steps after the plan is approved
- Adding `Risks` sections to plans that are already `COMPLETE`

## Context

- *Initial problem:* plans are drafted in one pass and approved with little pushback. Wrong assumptions about the code, missing failure modes, and unmeasurable tasks show up during implementation, when they are expensive. For example, plan 008 only found out after implementation that the local model misuses the `bash` tool.
- *Currently built:* the `implement` skill, step 1, says to draft a plan from `plans/TEMPLATE.md` and get approval. It does not say how to draft the plan or how to test it before approval. The template has no place to track risks.
- *Missing:* a repeatable process to ground the plan in the code, attack it from fixed angles, ask the user only what Claude cannot answer itself, and record each answer and risk in the plan.

## Design

```
 implement step 1 ──(1) invokes──► premortem skill
 premortem skill ──(2) Draft: reads /plans, the code the plan touches, TEMPLATE.md──► DRAFT plan
 premortem skill ──(3) Challenge: applies the lenses for a new plan or a revision──► problems
     └─ plan touches harness code ──► Plan subagent critic, sees only the plan and repo ──► problems
 problems ──(4) answerable from the repo──► Claude fixes the plan, risk MITIGATED
 problems ──(5) needs the user──► risk OPEN, AskUserQuestion, BLOCKING first, recommended answer first
 user ──(6) answers──► Revise: plan updated, decision recorded, risk MITIGATED or ACCEPTED ──► (3) as a revision
 (7) no BLOCKING risk OPEN ──► user approves ──► implement step 2
```

- Lenses: Reality, Failure, Scope, Verification, Model, Order, Simplicity, Conflict (defined in the skill).
- A new plan goes through every lens. A revision goes through only the lenses its changed sections touch.
- `plans/TEMPLATE.md` gains a `Risks` table: risk as a concrete failure, severity `BLOCKING` or `MINOR`, status `OPEN`, `MITIGATED` or `ACCEPTED`, and the response.

## Pattern

- [Maker-checker loop](https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/ai-agent-design-patterns#group-chat-orchestration): one role writes the plan, an independent one checks it against criteria, and the loop repeats until the check passes. The user is the final checker.
- [Pre-mortem](https://hbr.org/2007/09/performing-a-project-premortem): the challenge assumes the plan already failed and asks why.

## Accepted Decisions

- 2026-12-04 - Claude Code skill, not a harness tool: it improves how the harness is planned, not what the local model does.
- 2026-12-04 - Plans that touch harness code also get a fresh `Plan` subagent as critic, without the conversation: the author shares its own blind spots.
- 2026-12-04 - New plans go through all lenses; revisions only through the lenses their change touches: keeps small revisions cheap.
- 2026-12-04 - Skill and docs plans get no independent critic, accepted as a risk: they change no runtime behavior.
- 2026-12-04 - Named `premortem`, not `plan`: avoids clashing with Claude Code's built-in `/plan` command and `Plan` subagent.
- 2026-12-04 - Risks get their own section in the template instead of living in `Accepted Decisions`: open and accepted risks are visible at a glance.

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | Claude criticises its own plan and confirms its own assumptions, so real flaws pass | `BLOCKING` | `MITIGATED` | Independent `Plan` subagent critic for plans touching harness code |
| 2 | A one-line revision triggers all eight lenses and the process is skipped as too heavy | `MINOR` | `MITIGATED` | Revisions apply only the lenses their change touches |
| 3 | Accepted risks are buried among decisions and forgotten during implementation | `MINOR` | `MITIGATED` | `Risks` table added to the template |
| 4 | Plans for skills or docs only never get an independent critic | `MINOR` | `ACCEPTED` | They change no runtime behavior; the user reviews them directly |

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Add `plans/010-premortem-skill.md` | YES |
| 2 | Add `Risks` section to `plans/TEMPLATE.md` | YES |
| 3 | Add `.claude/skills/premortem/SKILL.md` | YES |
| 4 | `implement` step 1 invokes the `premortem` skill | YES |
