---
name: simplify
kind: skill
description: Consolidate and clean up code without changing behavior, on a diff or across an area, and deepen shallow modules the user picks, recording it in simplify-<target>.md. Use after a build, or when the user says "simplify", "clean this up", "consolidate", "reduce debt", or "this is too complicated".
---

# Simplify

Makes code easier to change without changing what it does: removes duplication and dead weight, and turns shallow
modules into deep ones (a lot of behavior behind a small interface).

## Inputs

- The target: a **diff** (a fixed point to `HEAD`, such as build's starting SHA) or an **area** (a path, a module, or
  the repo). For an area with no direction given, weight the files recent commits keep touching.
- The run: the caller's when another step or a recipe calls this (see [Writing during a
  step](../../docs/runs.md#writing-during-a-step)). Called from a review with no run, skip the file and the ledger and
  hold both gates in chat. Otherwise start or join one as in [Starting or joining a
  run](../../docs/runs.md#starting-or-joining-a-run).
- `review-*.md` records for the target: Standards findings you declined as out of scope are candidates. One the user
  declined isn't, and one that doesn't say who declined it goes to the picks gate, never applied as safe.
- The repo's standards, checks, glossary, and decision records. A pattern the standards endorse isn't a candidate. One a
  decision record settled is raised only for real friction, marked as reopening it.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked (picks excepted).
- Personal override: if `~/.config/fab/skills/simplify.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step),
[Committing during a step](../../docs/repo-work.md#committing-during-a-step), and
[Picks](../../docs/repo-work.md#picks).

1. **Start from green.** The tree must be clean (ask otherwise). Record the starting SHA and run everything ([Running
   checks](../../docs/repo-work.md#running-checks)), or cite a pass already recorded at this SHA; any failure stops
   here.
2. **Find candidates.** First know what the code does, who calls it, which tests pin it, and why it was written that
   way. Look for what fab:review's Standards part looks for ([briefs](../review/references/briefs.md)) and for
   shallow modules ([references/deepening.md](references/deepening.md)). On a diff, look only at code it touched and
   duplicates of that code. Leave out any change the user already turned down for this target, however you found it.
   Sort each one:
   - **Safe:** every interface stays as it is (signatures, outputs, errors, side effects, ordering) and no test changes.
   - **Deepening:** an interface changes and its tests move to the new one, or behavior would change. Spell out any
     difference in behavior.
3. **On a diff, apply the safe ones,** one at a time, running only the tests that cover each. Undo one that goes red or
   needs a test edited: it's a deepening if its interface changed, and dropped if not. On an area, they wait for the
   picks.
4. **GATE:** present `simplify-<target>.md` with the open candidates, your top pick first, wait for approval. This is
   the picks gate. On a diff with nothing left to propose, skip it, unless the user asked for a change.
5. **Do the picks.** Safe ones go as in step 3. For a deepening:
   - When the shape isn't obvious, sketch two or three contrasting interfaces, recommend one, and let the user pick, the
     way [fab:grill asks](../grill/SKILL.md#asking) (a question, not a gate: no ledger row). Keep the
     numbered options in the record until it's answered.
   - Write tests at the new interface first, move the callers, then delete old tests only where a new one covers their
     behavior, recording which.
   - One too big for a session becomes a new run with the candidate as its request. Record its path, and leave
     fab:grill for the user to start.
6. **Step back.** Read the result as a whole and undo anything that didn't make the code easier to read. Run everything,
   undo whatever turns it red, and once it passes commit it all together (`refactor` where the repo has that type).

Throughout: measure performance-sensitive code before and after, and undo a change that makes it slower. Script a
mechanical edit across more than about 500 lines. Never mix in feature or fix work, or weaken a test or check.

**GATE:** present `simplify-<target>.md` with every change, wait for approval. Offer it as a choice (approve, or name
what to change). When another step or a recipe called this in a run, it goes to the caller's gate instead.

## Output

Commits, plus `.fab/<run>/simplify-<target>.md`:

- **Target:** the diff range or area, the caller if any, the starting SHA, and the first full run's result.
- **Candidates:** numbered, each with its kind, place, evidence, effort, and what happened to it: applied (with the
  commit's SHA), declined or undone (with the reason), or handed to a new run (with its path).
- **Deepenings:** the interface picked and why.
- **Checks:** the final full run's result.

## Done when

- Everything passes at the last commit, and the safe changes left every test file untouched.
- Every candidate has an outcome.
- In a run, `simplify-<target>.md` has its ledger rows: `started`, `draft` then `started` around a picks gate, `draft`
  at the end, then `approved` with the mtime (or `skipped` with a `gate` note when the caller or a recipe settles it).
