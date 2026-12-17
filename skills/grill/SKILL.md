---
name: grill
kind: skill
description: Interview the user relentlessly until intent and the decisions that matter are settled, then write grill.md for the spec. Use before building anything non-trivial, or when the user says "grill me", "interview me", "stress-test this", or "are we sure?".
---

# Grill

Turns a request into a confirmed intent and settled decisions in `grill.md`, so the spec can be written without asking
again. The cheapest time to find a wrong assumption is before anything is written.

## Inputs

- The user's request, and anything already settled in the conversation.
- The run: start or join one first, as in [Starting or joining a run](../../docs/conventions.md#starting-or-joining-a-run).
- `pitch.md`, when the run has one. Finish an unfinished pitch with fab:pitch first, and send one changed since its
  approval back there. A sold pitch's For grill section settles those points ("from the pitch"); its open items become
  questions.
- The repo's glossary (`GLOSSARY.md`, or the area's under a `GLOSSARY-MAP.md`) when present.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/grill.md` exists, read it and apply it on top of this skill (see fab conventions: Personal layer).

## Process

Follow [Writing during a step](../../docs/conventions.md#writing-during-a-step). Run the whole interview yourself: a
sub-agent reporting back interrupts the question the user is answering.

1. **Look it up first.** Never ask what the code, docs, or environment can answer. If something already does what's
   asked, lead with that. Facts from outside the repo go in a research file
   ([Runs and handoff artifacts](../../docs/conventions.md#runs-and-handoff-artifacts)).
2. **Intent.** Settle six things: outcome, who it's for, why now, success, binding constraint, and out of scope. Ask only
   about the gaps, and settle a shaky premise before anything that depends on it.
3. **Challenge.** Name the idea's weakest point and one other way to frame it, then ask: keep it, change it, or take the
   other framing.
4. **Decisions.** Ask each decision that matters, the ones others depend on first. One you could infer is still asked,
   with your inference as the recommendation, because the interview is where gaps in the idea surface. Point out any
   answer that conflicts with an earlier one.
5. **Sweep.** Ask about, or rule out, each area not yet covered: who's affected, failures and edge cases, data stored or
   lost, limits (scale, cost, time), rollout and undo, and what the user would hate to see. Then ask "what's still fuzzy
   for you?" as an open question.
6. **Stop** when someone could write the spec without guessing at a choice that matters. Choices that only affect how the
   work is done can be handed to a later step.

An answer that reopens something settled sends you back to it.

### Asking

- **Ask each question once, one at a time,** numbered (Q1, Q2, …). If your host has a question tool that waits for the
  answer and fits every option, the question goes only there, with any context in a short message before it. Otherwise,
  including when the tool returns before the user answers, skip the tool and end your reply with the question as text:

  ```
  **Q3 · If the export file already exists, should export stop?**

  1. **Stop and show the path (Recommended)**: the existing file is kept; a rerun needs a new name.

  2. **Replace it**: reruns are one step; the previous export is lost.

  3. **Explain these options**
  ```

- Every question offers two or three options, each a short label and its practical consequence, your recommendation
  first, then **Explain these options**, which runs fab:likeimfive. Only a question a step calls open has none. If you
  can't recommend an option, say what you'd need to know.
- With the first question, say once that "simpler" or "deeper" explains any question (also fab:likeimfive). After an
  explanation, ask that question again under the same number.
- "Sounds good" settles a decision only if you recommended something; say what you're recording. "Scalable" or "best
  practice" isn't a decision yet: ask what they'd want if they didn't have to justify it.
- Ask which meaning is right when a term is fuzzy or conflicts with the glossary.
- For a question only someone else can answer, write `questions-<who>.md` in the run, list it under Open, and go on with
  what doesn't depend on it.

**GATE:** present `grill.md`, wait for approval. Offer it as a choice (approve, or name what to change) the same way.

## Output

`.fab/<run>/grill.md`:

- **Intent:** the six, one line each. Out of scope is never empty.
- **Decisions:** numbered: what was decided, why, any fact it rests on, and its source (the user, "from preferences",
  "from the pitch", "from the conversation", or where you looked it up).
- **Sweep:** each area in a few words, or `skipped: <recipe>`.
- **Handed off:** choices left to a later step, with the step that owns each (`spec`, `plan`, `build`).
- **Open:** anything unresolved.

## Done when

- Nothing under Open would change what "done" means.
- The ledger shows `approved` with the mtime for `grill.md` (or `skipped` with a `gate` note when a recipe skips
  approval).
