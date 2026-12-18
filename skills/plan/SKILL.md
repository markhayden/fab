---
name: plan
kind: skill
description: Break an approved spec (and design) into plan.md, a set of small vertical-slice tasks, each with checks that prove it, plus the commit strategy and rollback checkpoints. Use after the spec or design, or when the user says "plan this", "break it down", or "what are the steps?".
---

# Plan

Turns the spec into an ordered set of tasks that each deliver something you can see working, so build can take them one
at a time and stop at safe rollback points.

## Inputs

- The run: start or join one first, as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run).
- `spec.md`, plus `design.md` and `stories.md` when present. One whose approval was skipped still counts; one whose step
  was skipped doesn't.
- The reuse record, when the run has one (`ui-kit-reuse.md`, or its latest numbered pass), once settled: tasks name the
  components and tokens they use, and the shared components they create.
- The repo: its agent instructions (commands, branch and commit rules), the code the change touches, existing tests.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/plan.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step), and ask as [grill
does](../grill/SKILL.md#asking). Planning changes no code.

1. **Read the code the change touches.** If a split or an extracted helper would make the change much easier, plan it as
   the first task (a prefactor). Settle choices handed to `plan`; attach those handed to `build` to the tasks they
   affect, still undecided.
2. **Slice vertically.** Each task delivers one behavior that works end to end, can be shown on its own, and fits in
   one fresh session, so every commit is a working rollback point. Never build one layer for a later task to wire up.
   - A rename or retype that breaks every caller at once: add the new form beside the old, move callers in batches, then
     remove the old.
   - A schema change: dropping the old form is its own task, after a checkpoint. A reversible migration's checks include
     its down path.
3. **Prove each task** with checks that fail before the work and pass after, at the seam the spec chose. A different
   seam or a new harness goes back to the spec's gate. Four kinds prove themselves differently, and say which they are:
   - **Prefactor:** the existing checks still pass.
   - **Baseline:** a criterion that's a number ("p95 under 200 ms") starts with a task that records today's measurement.
     The later check states its threshold and how many runs it takes.
   - **Guard:** something already true that must stay true.
   - **User-run:** the building agent can't run it (a permission, a device, the user's hands). List it at its checkpoint
     with the exact command or steps.
4. **Order by what blocks what,** with a checkpoint every 2–4 tasks, where those tasks' checks pass and rolling back is
   safe, and one after the last task. A step git can't undo (a data migration, a deletion outside the repo) gets its
   rollback steps at its checkpoint.
5. **More than six tasks:** show a one-line-per-task outline and let the user merge or split before you write the
   details.
6. **When a requirement is missing or contradictory** and blocks planning, stop and ask. A changed artifact goes back to
   its gate before you continue.

**GATE:** present `plan.md`, wait for approval. Offer it as a choice: approve and build straight through to the final
checkpoint (recommended unless a checkpoint has rollback steps), approve and stop at each checkpoint, or name what to
change. Add the answer to the `approved` row's note: `build: run through` or `build: stop at checkpoints`.

## Output

`.fab/<run>/plan.md`. Build reads the spec and design beside it, so cite them instead of repeating them:

- **Overview:** the approach in a few lines, with any choices settled here and why.
- **Tasks:** `T1`, `T2`, … Each has:
  - **Covers:** the criteria, stories, and design screens or states, by ID or exact name.
  - **Delivers:** what you can see working after it, in a sentence or two, plus anything build couldn't work out from
    the spec and the code.
  - **Checks:** one line each: the behavior and the result that proves it. Build writes the test.
  - **Verify:** the narrowest command that runs its checks, leaving out user-run ones.
  - **Blocked by,** **Files** likely touched, and **Size** (XS–L; split anything bigger).
- **Commits:** the branch and PR approach, and one Conventional Commits message per task.
- **Checkpoints:** `CP1`, `CP2`, …: the task each follows, what must pass, user-run checks, and any rollback
  steps git can't do.
- **Open questions,** if any. One that changes a task's checks blocks approval.

## Done when

- Every spec criterion, and every design Screens row, Described item, and Left to build item, belongs to a task.
- The ledger shows `approved` with the mtime for `plan.md` (or `skipped` with a `gate` note when a recipe skips
  approval).
