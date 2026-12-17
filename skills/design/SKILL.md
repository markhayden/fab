---
name: design
kind: skill
description: Design what the spec describes in a connected design tool (such as Paper) or from design files the user provides, then index it in design.md for plan and build. Use after the spec, or when the user says "design this", "mock it up", or "prototype the screens".
---

# Design

Settles every screen and state on a canvas before anything is planned, so build doesn't invent them.

## Inputs

- The run: start or join one first, as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run).
- `spec.md`, and `stories.md` unless its step was skipped (then cite the spec's criteria instead of stories).
- A connected design tool (such as Paper), or design files the user provides (mockups, screenshots, exports).
- The existing design system: tokens, components, and screens in the repo or the design file.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/design.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step), and ask as [grill
does](../grill/SKILL.md#asking).

1. **Check there's something to design.** Otherwise append a `skipped` row, say so in one line, and stop:
   - Nothing in the spec is visual: `step: nothing visual to design`.
   - No design tool and no design files: `step: no design tool`. Say the user can call fab:design again once there is
     one; that call reopens the step with a new `started` row.
2. **Agree on the depth.** Propose one with a one-line reason. The least is a full-fidelity prototype of every moving
   part (each screen, flow, and state the stories need); the most is high-fidelity designs of every visual aspect.
3. **Provided files are the design.** Map each to the stories it covers. For each gap (an error state, an empty list, a
   narrow screen), ask: design it in the tool, describe it in words, or leave it to build.
4. **Design the rest in the tool,** following the tool's own instructions. Build on the existing design system; make one
   only when there is none, and say so. Every visual story gets its screens, with the states the spec calls for (empty,
   loading, error).
5. **When designing shows a problem in the spec,** stop and ask. A changed `spec.md` goes back to its gate before you
   continue.

**GATE:** present `design.md` and where to view the design, wait for approval. Offer it as a choice (approve, or
name what to change).

## Output

`.fab/<run>/design.md`, an index; the design itself stays in the tool or the files:

- **Source:** the design file (name and link) and any provided files (paths).
- **Depth:** as approved.
- **Screens:** a table of screen or state → stories or criteria it covers → where it is (artboard, page, file, or
  Described).
- **Components** and **tokens** used, new ones marked.
- **Described:** gaps settled in words, a few lines each.
- **Decisions:** choices made while designing, why, and whose they were; mark your own so the user can check them.
- **Left to build:** gaps the user chose to leave.

Build takes exact values (spacing, colors, type, markup) from the design tool when it's connected, never from
screenshots.

## Done when

- Every visual story (or criterion) is in the Screens table or under Left to build.
- The ledger shows `approved` with the mtime for `design.md` (or `skipped` with a `gate` note when a recipe skips
  approval, or a `step` note from step 1).
