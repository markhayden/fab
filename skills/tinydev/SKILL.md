---
name: tinydev
kind: recipe
description: Run a small, clear change through a light fab flow - questions only for real gaps, a short spec to approve, then build, review, test, and docs upkeep shown at an end gate, then a pull request. Bug reports go through debug.
disable-model-invocation: true
---

# Tinydev

Run this only when the user named tinydev; otherwise stop reading and handle the request with the skills it asks for.

The light flow for a change whose scope is obvious: the user approves what "done" means, then the finished work. Begin
your first reply with `[tinydev]` and the run's path.

## Steps

Start or join the run as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run), and run it as
[Running a recipe](../../docs/recipes.md#running-a-recipe) says. Run each skill as written; the table says only what
tinydev adds.

First record the route in `tinydev.md`. A bug report (something broken, or a failing check) takes row 1 and skips rows
2–10 and 12 (`step: tinydev bug`). Anything else skips row 1 (`step: tinydev feature`).

| # | Step | Skill | Gate | tinydev adds |
|---|---|---|---|---|
| 1 | Fix | fab:debug | final at 16 | First switch to a new branch, and record it and the starting SHA in `tinydev.md`; when resuming, reuse both. |
| 2 | Interview | fab:grill | skipped | No challenge or sweep (Sweep says `skipped: tinydev`). Ask only what would change what "done" means; often that's nothing. |
| 3 | Size check | tinydev | a question | See Rules. |
| 4 | Stories | fab:stories | — | Skipped, `step: tinydev`. |
| 5 | Spec | fab:spec | kept | Works from `grill.md`. With more gaps than spec may ask about, offer bigdev; if declined, settle them as in row 2 first. |
| 6 | Reuse | fab:ui-kit (reuse) | — | Skipped, `step: tinydev`. |
| 7 | Design | fab:design | — | Skipped, `step: tinydev`. |
| 8 | Plan | fab:plan | skipped | Usually one task and a final checkpoint. |
| 9 | Size check | tinydev | a question | See Rules, now against the plan. |
| 10 | Build | fab:build | final at 16; others skipped | A skipped checkpoint gets a `started` row (`gate: tinydev, CP<n>`); its user-run checks still wait for the user. |
| 11 | Simplify | fab:simplify (the run's diff) | picks kept; final at 16 | |
| 12 | Test | fab:test | final at 16 | |
| 13 | Internal docs | fab:knowledge (this run) | picks kept; final at 16 | |
| 14 | Public docs | fab:docs (this run) | picks kept; final at 16 | |
| 15 | Style guide | fab:ui-kit (sync) | picks kept; final at 16 | No UI: skipped, `step: no UI`. |
| 16 | End | tinydev | kept | Below. |
| 17 | Retro | fab:retro | picks and final kept | Offer it once, on this run, so its commits ship with the rest. |
| 18 | Ship | build's push and PR offer | when CI needed debug | Below. |

**GATE:** at step 16, the end brief in `tinydev.md` (the fix, or the build and its tests, and each record from steps 11
and 13–15 that ran, with commits and anything unverified), wait for approval. It approves build's final checkpoint and
`tests.md`, and settles each record it presents.

**GATE:** after step 18, only when a CI failure called fab:debug, `tinydev.md` with the PR link, the CI outcome, and
those debug records, wait for approval.

## Rules

- Personal override: if `~/.config/fab/skills/tinydev.md` exists, read it and apply it on top of this skill.
- **Size check:** offer to hand the run to fab:bigdev, every approval kept, when grill settled more than a couple of
  real decisions, the work needs stories (several kinds of people notice it, or it crosses a trust boundary), there's UI
  to design, or the plan has more than about three tasks. Otherwise, or when the user declines, record "stays tiny
  (after grill)" or "stays tiny (after plan)" in `tinydev.md` and go on.
