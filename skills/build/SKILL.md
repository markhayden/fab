---
name: build
kind: skill
description: Carry out an approved plan.md task by task, writing each task's checks first, committing each task, and stopping at checkpoints if the user asked, with build.md recording SHAs and deviations. Use after the plan, or when the user says "build it", "implement the plan", or "start coding".
---

# Build

Turns the approved plan into commits, one task at a time, each proven by its checks, so every checkpoint is a state you
can trust and roll back to.

## Inputs

- The run: start or join one first, as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run).
- `plan.md`, `spec.md`, and `design.md` when present. One whose approval was skipped still counts; one whose step was
  skipped doesn't. One changed since its approval is re-presented first.
- `build.md`, if build already started.
- The repo's agent instructions: commands, commit rules, hooks. They always apply.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/build.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step); update `build.md` after every task.

1. **Start or resume.** Switch to the plan's branch, creating it if needed, and record the starting SHA. If the tree
   holds uncommitted changes that aren't this run's, ask before going on. When resuming, re-present a checkpoint still
   waiting for approval; otherwise take the first task not marked done, and ask if `HEAD` isn't the last recorded SHA.
2. **For each task, in order:**
   - **Settle what was left to build,** within the approved criteria and design. Check any API the spec marks
     "unverified" against the docs for the version in use before relying on it; docs that contradict
     the spec are a deviation, and if you can't check, it stays unverified in
     `build.md`.
   - **One check at a time** ([references/tests.md](references/tests.md)): write it, see it fail, then make it pass with
     the simplest thing that works. A prefactor, baseline, guard, or user-run check is proven the way the plan says.
     When any other check passes before the work, find out why; if what it proves has to change, that's a deviation.
   - **Build all the task delivers,** including what only a user-run check covers, and nothing more. Other things you
     notice are [loose ends](../../docs/runs.md#loose-ends).
   - **Visual work** takes exact values from the design tool when it's connected. With no `design.md`, look at it about
     375 px and 1280 px wide ([Using a browser](../../docs/repo-work.md#using-a-browser)), or record why you couldn't.
   - **Run the task's Verify command** ([Running checks](../../docs/repo-work.md#running-checks)), then commit with the
     plan's message through the repo's hooks, never bypassing them, and record the SHA.
3. **Before anything irreversible or outward-facing** (a data migration, a deletion outside the repo, a call to a live
   service), confirm the spec's Boundaries or the user already allow it; otherwise stop and ask. A later checkpoint is
   not permission. In a recipe, the request naming it isn't that allowance either: only a spec or plan the user
   approved at a gate is.
4. **Deviations.** Adapt to small ones (different files, an extra helper) and log them. Stop and ask when one changes a
   check, a criterion, a task boundary, a dependency, or the design; a changed artifact goes back to its gate.
5. **Stuck:** after three attempts at the same failure without progress, stop and report what you tried and what you'd
   try next.
6. **At each checkpoint,** run the checks it lists and record its SHA.
   - **Stop** at the final one, when stopping at checkpoints, when no choice is recorded yet, when a check failed, or
     when it has a user-run check. Append a `draft` row noting the `CP`, and `waiting on <check>` until a user-run
     result is in. Report as [Reporting](../../docs/runs.md#reporting) says, with each user-run check and its command
     or steps under Needs you. Approving one before the last appends a `started` row noting the `CP`. When running
     through, every check passing, user-run ones included, is that approval.
   - **Otherwise, running through,** append a `started` row (`gate: run through, CP<n>`), say in one line that it
     passed, and go on.

   The choice is in plan's `approved` row, or a build `started` row. With none recorded and nothing else settling it,
   ask at the first checkpoint before the last, as plan's gate does, and put the answer in that `started` row.
7. **Before the final checkpoint,** run fab:review on the whole diff (starting SHA to `HEAD`) against `spec.md` and
   `plan.md`. Its full run is this step's full run. At the checkpoint, ask again for any user-run check whose code
   changed since its result. Approving the final checkpoint also approves `review-build.md`.

**GATE:** at each checkpoint you stop at, and always the final one, the progress report and `build.md`, wait for
approval.

8. **At the end,** offer to push the branch and open the PR, with a drafted title and body
   ([references/pr.md](references/pr.md)) and no AI attribution, unless the repo's instructions or preferences already
   settle it. A recipe run at `hands-off` pushes and opens it without offering, never merging, and adds what its
   [level](../../docs/recipes.md#levels) asks to the body. Record the outcome as a ledger note, not in the approved
   `build.md`.

## Output

Commits on the plan's branch, and `.fab/<run>/build.md`. Git holds the code and the messages, so this holds only what it
can't show:

- **Commits:** the starting SHA and the final verified SHA, so review and test can find the whole diff.
- **Tasks:** a table of task → status → SHA.
- **Checks:** a table of task → criteria → test (name and file) → before → after, in a few words each. A baseline or
  numeric check records its measurements, and a user-run check the user's result or "pending". No logs.
- **Checkpoints:** each `CP` → SHA → what passed.
- **Choices:** only those that someone might question or undo later, each with its reason in a line.
- **Deviations:** each change from the plan, why, and whether the user approved it.
- **Noticed:** [loose ends](../../docs/runs.md#loose-ends) you kept, a line each.
- **Review:** a pointer to `review-build.md` and any open disputes.

## Done when

- Every plan task has a SHA and its proof.
- The final checkpoint's checks and the full suite pass at its recorded SHA, after the review's fixes.
- The ledger shows `approved` with the mtime for `build.md` (or `skipped` with a `gate` note when a recipe skips
  approval).
