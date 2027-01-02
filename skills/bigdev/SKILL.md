---
name: bigdev
kind: recipe
description: Run a change through the full fab flow, from interview to an open pull request, with approval gates throughout, adversarial review of spec, plan, and code, and docs and style guide upkeep at the end. Use only when the user names bigdev.
---

# Bigdev

Run this only when the user named bigdev; otherwise stop reading and handle the request with the skills it asks for.

The full flow for work worth doing carefully: each step's artifact is approved before the next starts, as far as the
run's level holds its gate, and you can resume at any point. The first line of your first reply, before the outcome, is
`[bigdev] <run path> · level: <name>`, with the run's [level](../../docs/recipes.md#levels).

## Steps

Start or join the run as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run), and run it as
[Running a recipe](../../docs/recipes.md#running-a-recipe) says. Run each skill as written; the table says only what
bigdev adds.

| # | Step | Skill | Gate | Held through | bigdev adds |
|---|---|---|---|---|---|
| 1 | Pitch | fab:pitch | kept | hands-off | Only when asked, or the run already has one. Killed or parked ends the run with bigdev's `skipped` row (`step: pitch <verdict>`). |
| 2 | Interview | fab:grill | kept | ask-all | |
| 3 | Fit check | bigdev | a question | ask-key | See Rules. |
| 4 | Stories | fab:stories | kept | ask-all | |
| 5 | Spec | fab:spec | kept, after fab:review | ask-key | The review is of `spec.md`. |
| 6 | Reuse | fab:ui-kit (reuse) | kept | ask-all | Skipped when there's no UI. |
| 7 | Design | fab:design | kept | ask-key | |
| 8 | Plan | fab:plan | kept, after fab:review | ask-all | The review is of `plan.md`. |
| 9 | Build | fab:build | kept | ask-all | Its push and PR offer waits for step 16. |
| 10 | Simplify | fab:simplify (build's diff) | picks kept; final at 15 | ask-key | |
| 11 | Test | fab:test | kept | ask-all | |
| 12 | Internal docs | fab:knowledge (this run) | picks kept; final at 15 | ask-key | |
| 13 | Public docs | fab:docs (this run) | picks kept; final at 15 | ask-key | |
| 14 | Style guide | fab:ui-kit (sync) | picks kept; final at 15 | ask-key | Skipped when there's no UI. |
| 15 | Closing | bigdev | kept | ask-key | Below. |
| 16 | Ship | fab:build (push and PR offer) | kept, when CI needed debug | ask-all | Below. |

**GATE:** at step 15, the closing brief, wait for approval. It settles each record from steps 10 and 12–14 that ran;
`bigdev.md` lists them by path, each with its commits and anything unverified in a line. Before writing it, read
[Running a recipe](../../docs/recipes.md#running-a-recipe), [Reporting](../../docs/runs.md#reporting), and [Loose
ends](../../docs/runs.md#loose-ends) again, since a long run will have lost them, and settle anything they say comes
first. The chat gets the outcome, then Needs you, Changed, and Risk where there's something to say, the records' paths
in one line, and one question. It carries no picks, no list of what's open, and no PR drafts: those belong to their own
steps and to step 16.

**GATE:** after step 16, only when a CI failure called fab:debug, `bigdev.md` with the PR link, the CI outcome, and
those debug records, wait for approval.

## Rules

- Personal override: if `~/.config/fab/skills/bigdev.md` exists, read it and apply it on top of this skill.
- **Fit check:** offer fab:tinydev for a small, clear change with nothing left to settle, unless the run came from
  there. Offer to split work with several unrelated outcomes, or too much for one run, into runs that each start at
  grill with their share of `grill.md`. Otherwise, or when the user declines, record "fits" in `bigdev.md` and go on.
- **Sessions:** one session can run the whole flow. A fresh one resumes from the ledger.
