---
name: test
kind: skill
description: Verify a build against its spec and design, fill test gaps, and rewrite weak tests, recording evidence in tests.md. Use after build, or for "test this" or "verify it".
---

# Test

Shows, with evidence, that what was built does what the spec says.

## Inputs

- The run: start or join one first, as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run). A
  bug report outside a build goes to fab:debug instead.
- `build.md`, `spec.md`, `plan.md`, and `design.md` when present. One whose approval was skipped still counts; one whose
  step was skipped doesn't.
- The repo's agent instructions: test commands, commit rules, hooks.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/test.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step).

1. **Start at the build's end,** with a clean tree. `HEAD` should be build's final SHA, or that followed only by commits
   this run's simplify records list. Resuming, it's the latest SHA in `tests.md`; sent back by a recipe after later
   commits, it's the new `HEAD`. Otherwise ask. Never edit the approved `build.md`.
2. **Trace.** For every spec criterion, find the tests that prove it (start from `build.md`'s Checks) and read them. A
   test counts only if it asserts that behavior through the spec's seam. A user-run check counts while nothing it covers
   has changed since; otherwise ask the user to rerun it.
3. **Fill gaps.** A criterion with no real test gets one at the spec's seam, with its expected values taken from the
   spec, not the code.
4. **Fix weak tests** from this run: ones that fail [../build/references/tests.md](../build/references/tests.md), or
   that depend on timing or order. Older ones go under Noticed.
5. **Check UI against the design** when there's a `design.md` and a browser tool ([Using a
   browser](../../docs/repo-work.md#using-a-browser)): every Screens row, Described item, and Left to build item, with a
   clean console. Scan each screen with an accessibility scanner (axe or similar) when there is one; critical and
   serious findings are bugs. List as not verified whatever you couldn't check, keyboard and screen-reader use included.
6. **Commit the tests that pass** (`test(<scope>): …`), then **run everything** at that commit ([Running
   checks](../../docs/repo-work.md#running-checks)): the full suite, the repo's checks, and any Verify command they
   don't include. Cite a pass already recorded there.
7. **A failure that traces to the product is a bug,** whichever step finds it. Never change product code unasked or
   commit a failing test: show the evidence and offer to fix it with fab:debug, as a logged deviation. Once the fixes
   the user accepted are in, run everything once more and recheck any screen or user-run check they could affect. A bug
   the user leaves alone is recorded, not rerun. An unexplained failure anywhere in the suite means the verdict isn't a
   pass; a test that flips between runs is weak.

The last commit everything ran at is the final verified SHA.

**GATE:** present `tests.md`, wait for approval. Offer it as a choice (approve, or name what to change), the way
grill asks.

## Output

Commits for tests added or rewritten, plus `.fab/<run>/tests.md`:

- **Verdict:** pass, pass with failures the user accepted, or not passing; and anything not verified, with why.
- **Revision:** the SHA you started from, the final verified SHA, and the commands run with their totals.
- **Criteria:** a table of criterion → tests that prove it (name and file) → result.
- **Design:** a table of screen or state → result.
- **Tests added or rewritten:** each with its criterion and SHA.
- **Bugs:** each with what showed it, what the user decided, and its `debug-<bug>.md` and fix SHA.
- **Noticed:** older weak tests, and [loose ends](../../docs/runs.md#loose-ends) you kept, a line each.

## Done when

- Every criterion and design item is proven at the final verified SHA, listed as not verified, or a bug the user decided
  on.
- The suite and repo checks pass there, or each failure has the user's decision.
- The ledger shows `approved` with the mtime for `tests.md` (or `skipped` with a `gate` note when a recipe skips
  approval). Settling it settles each `debug-<bug>.md` fixed here.
