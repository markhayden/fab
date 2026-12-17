---
name: bigdev
kind: recipe
description: Run a change through the full fab flow, from interview to an open pull request, with approval gates throughout, adversarial review of spec, plan, and code, and docs and style guide upkeep at the end.
disable-model-invocation: true
---

# Bigdev

Run this only when the user named bigdev; otherwise stop reading and handle the request with the skills it asks for.

The full flow for work worth doing carefully: each step's artifact is approved before the next starts, and you can
resume at any point. Begin your first reply with `[bigdev]` and the run's path.

## Steps

Start or join the run as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run), and run it as
[Running a recipe](../../docs/recipes.md#running-a-recipe) says. Run each skill as written; the table says only what
bigdev adds.

| # | Step | Skill | Gate | bigdev adds |
|---|---|---|---|---|
| 1 | Pitch | fab:pitch | kept | Only when asked, or the run already has one. Killed or parked ends the run with bigdev's `skipped` row (`step: pitch <verdict>`). |
| 2 | Interview | fab:grill | kept | When `grill.md`'s Sweep says `skipped: tinydev`, reopen it: run the challenge and the sweep, settle what they raise, then its gate. |
| 3 | Fit check | bigdev | a question | See Rules. |
| 4 | Stories | fab:stories | kept | |
| 5 | Spec | fab:spec | kept | Before its gate, fab:review on `spec.md`. |
| 6 | Reuse | fab:ui-kit (reuse) | kept | No UI: skipped, `step: no UI`. |
| 7 | Design | fab:design | kept | |
| 8 | Plan | fab:plan | kept | Before its gate, fab:review on `plan.md`. |
| 9 | Build | fab:build | each checkpoint | Its push and PR offer waits for step 17. |
| 10 | Simplify | fab:simplify (build's diff) | picks kept; final at 15 | |
| 11 | Test | fab:test | kept | |
| 12 | Internal docs | fab:knowledge (this run) | picks kept; final at 15 | |
| 13 | Public docs | fab:docs (this run) | picks kept; final at 15 | |
| 14 | Style guide | fab:ui-kit (sync) | picks kept; final at 15 | No UI: skipped, `step: no UI`. |
| 15 | Closing | bigdev | kept | Below. |
| 16 | Retro | fab:retro | picks and final kept | Offer it once, on this run, so its commits ship with the rest. |
| 17 | Ship | build's push and PR offer | when CI needed debug | Below. |

**GATE:** at step 15, the closing brief in `bigdev.md` (the records from steps 10 and 12–14 that ran, with commits and
anything unverified), wait for approval. It settles each record it presents.

**GATE:** after step 17, only when a CI failure called fab:debug, `bigdev.md` with the PR link, the CI outcome, and
those debug records, wait for approval.

## Rules

- Personal override: if `~/.config/fab/skills/bigdev.md` exists, read it and apply it on top of this skill.
- **Fit check:** offer fab:tinydev for a small, clear change with nothing left to settle, unless the run came from
  there. Offer to split work with several unrelated outcomes, or too much for one run, into runs that each start at
  grill with their share of `grill.md`. Otherwise, or when the user declines, record "fits" in `bigdev.md` and go on.
- **Sessions:** stay in one session from grill through plan. After plan's approval and each build checkpoint, suggest a
  fresh one, since it can resume from the ledger.
