---
name: premortem
description: Draft, revise, and stress-test a plan in /plans with the user before implementation. Grounds the plan in the code, then questions the user to break it, and records every answer in the plan. Use when creating or changing a plan, or when the user asks to challenge one.
---

# Premortem

A plan is ready when it has survived an attempt to break it. Work through these steps in order.

## 1. Draft

- Read `CLAUDE.md`, `plans/TEMPLATE.md`, and every plan related to the work, including the `Results`, `Accepted Decisions`, and `Risks` of completed plans.
- Read the code the plan will touch. Every statement in `Context` must name a file or a result you have read.
- For a new plan, write `plans/<NNN>-<title>.md` with the next free number, status `DRAFT`. Fill every section of the template. Propose a pattern from a reliable source as `CLAUDE.md` requires.
- For a revision of an existing plan, edit it in place. Keep earlier decisions and risks; mark superseded ones instead of deleting them.

## 2. Challenge

Assume the plan was implemented and failed. Find out why.

### Lenses

| Lens | Question to ask the plan |
| ---- | ------------------------ |
| Reality | Does every claim about the code, config, or past results match what is in the repo right now? |
| Failure | What happens on bad input, a timeout, a malformed model reply, a missing file, or a partial write? |
| Scope | What will the work need that `Out of Scope` excludes, or that no task covers? |
| Verification | How does each task prove it works? Which test or eval would fail if it were wrong? |
| Model | How does this change the local open-source model's behavior or eval scores? Is that measured? |
| Order | Does any task depend on a later one? Can each commit pass `make check` on its own? |
| Simplicity | Is there a smaller change, or an existing pattern in the repo, that reaches the goal? |
| Conflict | Does it contradict another plan's decision, `CLAUDE.md`, or the `implement` skill? |

### Which lenses apply

- **New plan:** every lens.
- **Revision of an existing plan:** only the lenses that the changed sections touch, applied to the change and to what depends on it. A change to `Design` always includes Reality and Failure. A change to `Work Breakdown` always includes Verification and Order.

### Independent critic

When the plan touches harness code (`harness/`, `web/`, `evals/`), also launch a fresh `Plan` subagent as critic, in parallel with your own pass. Give it only:

- the plan's path and the paths of related plans;
- the lenses that apply, copied from the table above;
- the instruction to read the code the plan names, assume the plan failed, and return each problem as a concrete failure (given what input or state, what goes wrong), its lens, and the evidence (file and line, or plan section).

Do not give it the conversation or your own reasoning: its value is that it does not share them. Merge its findings with yours and drop duplicates.

### Triage

For each problem found:

- If the repo answers it, fix the plan yourself, add the risk as `MITIGATED`, and tell the user in one line what changed. Do not ask.
- Otherwise add it to `Risks` as `OPEN`, with severity `BLOCKING` if the plan would be built wrong without an answer, `MINOR` otherwise, and ask the user.

Drop problems whose answer would not change the plan.

## 3. Ask

- Ask with `AskUserQuestion`, `BLOCKING` risks first, at most four per call.
- Each question must stand on its own: name the plan section and the concrete failure in the question text.
- Put your recommended answer first. Offer "accept the risk" when the user could reasonably proceed without solving it.

## 4. Revise

- Apply each answer to the plan: change `Design`, `Out of Scope`, or `Work Breakdown` as needed.
- Record each decision in `Accepted Decisions` as `- <DATE> - <DECISION>: <PURPOSE>`.
- Update the risk's `Status` and `Response`: `MITIGATED` with the plan change, or `ACCEPTED` with why the user accepted it.
- Go back to step 2 for the sections that changed, as a revision. Answers often open new holes.

## 5. Approve

- Stop when no `BLOCKING` risk is `OPEN`, or when the user ends the challenge. List any `OPEN` `MINOR` risks in your message.
- Ask the user to approve the plan. Do not set the status to `IN PROGRESS` or write code until they do.
