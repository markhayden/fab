---
name: tinydev
kind: recipe
description: Run a small, clear change through a light fab flow - a short spec to approve, then build, review, test, and docs upkeep shown at one end gate, then a pull request. Bug reports go through debug. Use only when the user names tinydev.
---

# Tinydev

Run this only when the user named tinydev; otherwise stop reading and handle the request with the skills it asks for.

The light flow for a change whose scope is obvious: the user approves what "done" means, then the finished work. The
first line of your first reply, before the outcome, is `[tinydev] <run path> · level: <name>`, with the run's
[level](../../docs/recipes.md#levels).

## Steps

Start or join the run as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run), and run it as
[Running a recipe](../../docs/recipes.md#running-a-recipe) says. Run each skill as written; the table says only what
tinydev adds.

First record the request and the route in `tinydev.md`; the routes are under the table.

| # | Step | Skill | Gate | Held through | tinydev adds |
|---|---|---|---|---|---|
| 1 | Fix | fab:debug | final at 12 | ask-key | First switch to a new branch, and record it and the starting SHA in `tinydev.md`; when resuming, reuse both. |
| 2 | Interview | fab:grill | kept | ask-key | Only if the user wants one. Ask once, recommending it only when what "done" means is unclear. |
| 3 | Spec | fab:spec | kept | ask-key | Works from the request and answers in `tinydev.md`, the conversation, and `grill.md` if there is one. With more gaps than spec may ask about, ask the rest yourself first, the way grill asks, and record the answers there. |
| 4 | Size check | tinydev | a question, when too big | ask-key | See Rules. |
| 5 | Design | fab:design | kept | ask-key | Only when the user asks for one, or the spec leaves how the UI looks or behaves unsettled. That part is the whole job: design's depth, coverage, and done-when apply to it alone. Visual work outside it is built and tested as if there were no design. With nothing to design with, the spec walks through the interaction instead. |
| 6 | Plan | fab:plan | skipped | - | Usually one task and a final checkpoint. |
| 7 | Size check, on the plan | tinydev | a question, when too big | ask-key | See Rules, now against the plan. |
| 8 | Build | fab:build | final at 12; others skipped | ask-key | Its review stops after round 1: fix, make the call, then test. It runs through its checkpoints. |
| 9 | Simplify | fab:simplify (the run's diff) | picks kept; final at 12 | ask-key | Only when you can name something it would change. |
| 10 | Test | fab:test | final at 12 | ask-key | |
| 11 | Upkeep | fab:knowledge (this run), fab:docs (this run), fab:ui-kit (sync) | picks kept; final at 12 | ask-key | Call only the ones with something to change. |
| 12 | End | tinydev | kept | ask-key | Below. |
| 13 | Ship | fab:build (push and PR offer) | kept, when CI needed debug | ask-key | Below. |

- **Route `bug`** (a bug report: something broken, or a failing check): rows 1, 9, 11–13.
- **Route `change`** (anything else): rows 2–13.

**GATE:** at step 12, the end brief, wait for approval. It approves build's final checkpoint and `tests.md`, and settles
each record from steps 9 and 11; `tinydev.md` lists them by path with the fix, or the build and its tests, each with its
commits and anything unverified in a line. Before writing it, read [Running a
recipe](../../docs/recipes.md#running-a-recipe), [Reporting](../../docs/runs.md#reporting), and [Loose
ends](../../docs/runs.md#loose-ends) again, since a long run will have lost them, and settle anything they say comes
first. The chat gets the outcome, then Needs you, Changed, and Risk where there's something to say, the records' paths
in one line, and one question. It carries no picks, no list of what's open, and no PR drafts: those belong to their own
steps and to step 13.

**GATE:** after step 13, only when a CI failure called fab:debug, `tinydev.md` with the PR link, the CI outcome, and
those debug records, wait for approval.

## Rules

- Personal override: if `~/.config/fab/skills/tinydev.md` exists, read it and apply it on top of this skill.
- **Size check:** offer to hand the run to fab:bigdev, every approval kept, when the work needs stories (several kinds
  of people notice it, or it crosses a trust boundary), has more than a screen or two to design, or the plan has more
  than about three tasks. Otherwise, or when the user declines, note "stays tiny" for that row in `tinydev.md` and go
  on.
