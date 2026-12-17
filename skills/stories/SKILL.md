---
name: stories
kind: skill
description: Write the user stories for settled work into stories.md, one per behavior someone can do or notice, each with a concrete example. Use after grilling and before the spec, or when the user says "write the stories", "user stories", or "who is this for, exactly?".
---

# Stories

Lists what each person will be able to do or notice once the work ships, because seeing an idea as behavior is where
its gaps show.

## Inputs

- The run: start or join one first, as in [Starting or joining a run](../../docs/conventions.md#starting-or-joining-a-run).
- `grill.md`, anything settled in the conversation, and the repo, for who uses the thing today. If the intent is
  unsettled, offer fab:grill first.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked, except the sample in step 3.
- Personal override: if `~/.config/fab/skills/stories.md` exists, read it and apply it on top of this skill (see fab conventions: Personal layer).

## Process

Follow [Writing during a step](../../docs/conventions.md#writing-during-a-step), and ask as [grill
does](../grill/SKILL.md#asking).

1. **Find who notices:** everyone who will do or see something different, including operators, maintainers, CI, and other
   programs. If nobody will (a pure refactor) and no trust boundary is crossed, propose skipping; on approval, append a
   `skipped` row with the note `step: no observable behavior change` and stop.
2. **Write one story per distinct behavior,** each with one example specific enough to tell whether a spec covers it.
   Include what happens when it goes wrong and, where the work crosses a trust boundary (input, data leaving, auth, a
   destructive path), how it could be abused. Merge variations. Anything unsettled goes under Not covered.
3. **Check a sample with the user:** about a quarter of the stories, at least 3 and at most 20, choosing the ones you're
   least sure of or that matter most if wrong. Ask about them one at a time (confirm, change, or drop), with no
   recommendation, since the point is the user's view. Apply a change to similar stories too, and say which. Then ask
   "any behavior missing?" as an open question.

An answer that changes `grill.md` updates it there (source: the user, during stories). Get that change approved at
grill's gate before going on, then fix the stories it touches.

**GATE:** present the stories, one line each (ID, who, what), with what the sample changed and the path, wait for approval.
Offer it as a choice (approve, or name what to change). In a recipe, this list is the brief.

## Output

`.fab/<run>/stories.md`:

- **Stories:** `S1`, `S2`, …, grouped by who it's for: "As a <who>, I want <what>, so that <why>", then a line starting
  `e.g.` with the example. No acceptance criteria; fab:spec owns those.
- **Checked:** the IDs the user has confirmed or changed.
- **Removed:** IDs of dropped stories. An ID is never reused, because spec cites them.
- **Not covered:** behaviors someone might expect that this work won't deliver, each with its reason.

## Done when

- Every settled, observable behavior in scope has a story, including failures.
- The ledger shows `approved` with the mtime for `stories.md` (or `skipped` with a `gate` note when a recipe skips
  approval, or the `step` note from step 1).
