---
name: pitch
kind: skill
description: Pitch an idea to the user as its honest advocate, defend it against their challenges, and record the verdict (sold, killed, or parked) in pitch.md. Use when the user says "pitch me", "sell me on this", "convince me", or asks to be talked into an idea.
---

# Pitch

Grill reversed: you make the case for the idea and the user attacks it. `pitch.md` keeps what survives.

## Inputs

- The idea, from the user's message or the conversation.
- The run: start or join one first, as in [Starting or joining a run](../../docs/runs.md#starting-or-joining-a-run).
  Pitch comes before the chain, so it never adds `skipped` rows for chain steps. An approved pitch that changed since
  needs a fresh verdict.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/pitch.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step).

1. **Get the facts first.** Label a number you can't confirm as a guess and say what it's based on; leave out one with
   no basis. Facts from outside the repo go in a research file ([Runs and handoff
   artifacts](../../docs/runs.md#runs-and-handoff-artifacts)).
2. **Pitch the strongest true version,** on one screen: the **problem**, who it's **for**, **what** it does with one
   concrete example, what makes it **worth it**, **why now**, its **cost**, what it's **not doing**, and the one thing
   you're **least sure of**. Say so when you can't fill one honestly.
3. **Take challenges one at a time.** When the pitch holds, say why. When a challenge lands, concede, and show only the
   lines that changed. Ask the user something only when the answer turns on what they alone know.
4. **If its core premise falls,** say so and offer one or two one-line pivots that keep what held up. The user picks one
   to pitch properly, or kills it. Keep the pivots in `pitch.md` until they choose.
5. **When challenges run dry,** or the user calls it, go to the gate.

**GATE:** present the final pitch in `pitch.md`, wait for approval. Approval is the verdict: sold, killed, or parked,
offered as a choice the way [fab:grill asks](../grill/SKILL.md#asking) but with no recommendation. If the user already
gave one for this version, record it without asking.

## Output

`.fab/<run>/pitch.md`:

- **Pitch:** the final version, in the fields above.
- **Challenges:** each one that mattered, and how it came out.
- **Verdict,** with the user's reason if they gave one.
- **For grill:** when sold, what the pitch settled and what's still open.

## Done when

- Every number in the pitch has a source, or a "guess" label with its basis.
- The ledger shows `approved` with the mtime for `pitch.md`, and the verdict in the note.
