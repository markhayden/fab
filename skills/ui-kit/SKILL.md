---
name: ui-kit
kind: skill
description: Keep a repo's reusable UI (components, tokens, style guide) in use and in sync - say what plan should reuse, send one-off UI to simplify, and update the style guide after a run. Use for "what components do we have", "update the style guide", or around plan and build for UI work.
---

# UI kit

Keeps a project's UI built from its shared pieces, one job per call. Designing a feature's screens is fab:design's job;
refactoring is fab:simplify's.

## Inputs

- The job: **setup** (record the kit), **reuse** (before plan), **componentize** (after build), or **sync** (at the end
  of a run). The caller names it; otherwise offer the one the run is ready for.
- The repo's **Design system section,** in its docs (or its agent instructions when there's no docs folder): the source
  of truth for components, tokens, and the style guide, where each lives, which wins when they disagree, whether a guide
  was accepted or declined, and guide changes still pending. Any job without one, or with an unfinished
  `ui-kit-setup.md`, runs setup first, with its own record.
- The kit itself: components and tokens in the code, the style guide (Storybook or similar), and any guide in a
  connected design tool (such as Paper).
- The run: the caller's when another step or a recipe calls this (see [Writing during a
  step](../../docs/runs.md#writing-during-a-step)). Called from a review with no run, work on the review's target and
  keep the record in chat. Otherwise start or join one as in [Starting or joining a
  run](../../docs/runs.md#starting-or-joining-a-run), or pick a finished one for componentize or sync as in [Looking
  back at a run](../../docs/repo-work.md#looking-back-at-a-run).
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked (picks excepted).
- Personal override: if `~/.config/fab/skills/ui-kit.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step), [Committing during a
step](../../docs/repo-work.md#committing-during-a-step), and [Picks](../../docs/repo-work.md#picks). Note a design-tool
write in the record before making it, and on resume check the tool before writing it again. Never change product code:
where it disagrees with a guide that's the source of truth, report it and offer fab:debug.

- **Setup.** Inventory the components and tokens, then ask, as [fab:grill does](../grill/SKILL.md#asking), what the
  source of truth is for each, where it lives, and which wins on conflict. With UI but no style guide, offer once to
  start one. Write the Design system section and commit it.
- **Reuse.** Map every piece of UI the spec calls for (starting from `design.md` when there is one) to an existing
  component and tokens, or mark it new. Mark a new piece "make it a shared component" when the work uses it twice or it
  matches a pattern in the kit, and a value with no token "new token". Ask about a design that contradicts the kit. This
  settles at its own gate before plan starts, because plan builds on it.
- **Componentize.** In the run's changes, find UI built more than once, near-copies of kit components, pieces reuse
  marked as shared that weren't, and hard-coded values that have tokens. Hand them to fab:simplify as candidates for an
  area pass over those files, and record how it came out.
- **Sync.** Work on the branch holding the run's commits, with a clean tree; ask otherwise.
  1. List the guide changes needed: those still pending that the code hasn't made moot, plus the stories, tokens page,
     or design-tool page for each component or token the run added, changed, or removed. Starting a guide
     is always a proposal, and one accepted at setup stays on the list until it exists. None where a guide was declined.
  2. **GATE:** present `ui-kit-sync.md` with the guide changes, wait for approval. This is the picks gate, and every
     design-tool change goes through it.
  3. Make the picks: repo changes in a commit, built or rendered to prove them (or marked unverified), and design-tool
     changes through the tool.
  4. Update the section's pending list: add changes that were blocked or rolled back, and remove those applied,
     declined, or made moot. Commit it with the guide changes, or on its own when there are none to commit.

**GATE:** present `ui-kit-<job>.md` with any commits, wait for approval. Offer it as a choice (approve, or name what to
change), the way fab:grill asks. When another step or a recipe called this in a run, it goes to the caller's gate
instead (reuse and setup excepted).

## Output

Commits (the Design system section, repo guide changes), plus `.fab/<run>/ui-kit-<job>.md`:

- **Setup:** the answers recorded in the section.
- **Reuse:** each UI piece and what to use, or "new" (shared or not, new tokens).
- **Componentize:** the candidates and the simplify record they went to.
- **Sync:** each guide change and its result: the SHA or design-tool page, unverified, blocked, or declined, with why.

## Done when

- The repo has a Design system section, and everything the job covers has an outcome in its record.
- In a run, `ui-kit-<job>.md` has its ledger rows: `started`, `draft` then `started` around sync's picks gate, `draft`
  at the end, then `approved` with the mtime (or `skipped` with a `gate` note when the caller or a recipe settles it).
