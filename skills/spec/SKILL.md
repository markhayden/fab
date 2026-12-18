---
name: spec
kind: skill
description: Turn settled intent, decisions, and user stories into spec.md, with testable success criteria, scope, implementation and testing decisions, and boundaries. Use after grilling, or when the user says "write the spec", "spec this out", or "what exactly are we building?".
---

# Spec

Writes the one description of what will be built and how anyone will know it's done, so design and plan work from it
instead of the chat. It brings together what's settled; it doesn't interview again.

## Inputs

- The run: start or join one first, as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run).
- `grill.md` and `stories.md` from the run, plus anything settled in the conversation. With one missing, use what there
  is. Stories that were skipped, or that a recipe leaves out, aren't missing: cite the requirements instead.
- The repo: its agent instructions, docs, glossary (its terms are the spec's terms), tests, and the code the change
  touches.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/spec.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step).

1. **Carry over what's settled,** without reopening it. Settle what grill handed to `spec`; what it handed to a later
   step stays with that step.
2. **Ask only what blocks:** a gap that would change a success criterion, or settled requirements that conflict with
   each other or with a limit the repo sets (behavior the change replaces isn't a conflict). At most three questions,
   asked as [grill does](../grill/SKILL.md#asking); if more remain, offer to run fab:grill or fab:stories first. Record
   any smaller assumption.
3. **Write success criteria.** Each is one observable result in a sentence or two, citing the stories it proves (`S1,
   S3`), or the settled requirement when there are none. Split one that needs a paragraph. Misuse stories become
   criteria like any other.
4. **Pick where each criterion is tested:** the cheapest existing public boundary whose test would really catch it
   breaking (a function, an HTTP API, a CLI's output). Save end-to-end tests for the main user flows and what only the
   full app can show. Ask before adding a new public interface or a new harness (no test drives that boundary yet),
   since either adds work.
5. **Name what the work relies on:** each library, framework, or external API a decision depends on, with its version
   and a link to that version's docs, or "unverified" for build to check.

**GATE:** present `spec.md`, wait for approval. Offer it as a choice (approve, or name what to change), the way
grill asks.

## Output

`.fab/<run>/spec.md`, where each fact appears once:

- **Problem** and **Solution,** from the user's side, a few lines each.
- **Success criteria:** numbered.
- **Scope** and **Out of scope.** Out of scope is never empty.
- **Implementation decisions:** the modules, interfaces, data shapes, and contracts that are settled, and why; not what
  the criteria already say. No file paths or code, which go stale, except a type or schema that says it better than
  prose. What step 5 found goes here.
- **Testing decisions:** a table of criterion → seam → existing or new, plus existing tests to copy.
- **Boundaries:** what whoever builds it always does, asks about first, and never does.
- **Assumptions** and **Open questions,** if any.
- New project with no agent instructions: also **Commands** (build, test, lint, run), **Structure**, and **Code style**.

## Done when

- Every story in `stories.md` (except Removed) is covered by a criterion, and every criterion can be tested.
- No open question changes a success criterion.
- The ledger shows `approved` with the mtime for `spec.md` (or `skipped` with a `gate` note when a recipe skips
  approval).
