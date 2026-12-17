---
name: likeimfive
kind: skill
description: Explain something in plain words with a concrete example, or go deeper on a choice with each option's benefits and drawbacks. Use when the user says "explain like I'm five", "wait, what?", "simpler", "go deeper", "benefits and drawbacks", or "pros and cons".
---

# Likeimfive

Answers "what does that mean?" and "what would each choice cost me?" without derailing the step that raised it.

## Inputs

- What to explain: the question another step is waiting on (in a fresh session, rework it from that step's record, or
  ask which question), or whatever the user points at. With nothing named, the last thing you said.
- Depth, from the user's words: **simpler** ("simpler", "like I'm five", "wait, what?") or **deeper** ("deeper", "pros
  and cons", or the **Explain these options** choice). If unclear, go simpler and offer deeper.
- The repo's glossary, when present, for terms.
- Preferences: `~/.config/fab/preferences.md`.
- Personal override: if `~/.config/fab/skills/likeimfive.md` exists, read it and apply it on top of this skill.

## Process

1. **Look it up first,** so the explanation uses the repo's real names and behavior.
2. **Simpler:** plain words in eight lines or fewer, with one concrete example from the user's own work, ending with
   what it means for them in practice. Use an analogy only when the example isn't enough.
3. **Deeper, on a choice:** each real option as

   ```
   **1. <label>**
   - Benefits: <what it gets them>
   - Drawbacks: <what it costs, now and later>
   - Pick it when: <the situation it fits>
   ```

   Then whether it's easy to change later, your recommendation, and what would change it. Every option has a drawback,
   the recommended one included. If the asking step gives no recommendation, neither do you.

   **On anything else:** how it works, what it trades off, and where it breaks.
4. **Hand back.** An explanation settles nothing, so ask a waiting question again with the same number and options. If
   explaining it showed the question is wrong or missing an option, say so and fix it under the same number.

## Output

The explanation, in the conversation. No file and no ledger row.

## Done when

- The user has an example (simpler), or the costs of every option (deeper).
- A waiting question was asked again, still unanswered.
