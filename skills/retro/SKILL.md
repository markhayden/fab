---
name: retro
kind: skill
description: Look back over a finished run, propose environment fixes (checks, standards, pointers, preferences) so the same trouble does not recur, and apply the ones the user picks, in retro.md. Use when the user says "retro", "retrospective", "what went wrong", or "how do we stop this happening again".
---

# Retro

Turns what went wrong in a run into changes to the environment the agent works in, never the product code, so the same
trouble doesn't happen again.

## Inputs

- The run, chosen as in [Looking back at a run](../../docs/repo-work.md#looking-back-at-a-run); a single bug fix counts.
  Its files are the evidence: start with the ledger, `build.md`, `tests.md`, and every `review-*.md` and `debug-*.md`,
  and check `grill.md` and `spec.md` for questions already settled before. Another retro on the same run writes
  `retro-2.md`, and so on.
- The current conversation, when it's the session being looked back on. With no run, it's the only evidence: skip the
  file and the ledger, and hold both gates in chat.
- The repo's environment, read before proposing anything: agent instructions, standards, hooks, CI config, linters, and
  the commands they run.
- Preferences: `~/.config/fab/preferences.md` (read; changing it is always asked).
- Personal override: if `~/.config/fab/skills/retro.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step),
[Committing during a step](../../docs/repo-work.md#committing-during-a-step), and
[Picks](../../docs/repo-work.md#picks).

1. **List what went wrong or cost time,** each with where it shows: a deviation, a stuck stop, a review finding, a bug,
   a question asked twice, a long search, a slow or failed command. No evidence, no candidate.
2. **Ask what would have prevented each one,** and propose the cheapest fix that would:
   - **Check:** a mistake with a fixed shape (a banned call, an import rule, a file location) becomes a linter rule, a
     hook, or a CI job. If a check exists but is broken or never runs, fix that instead. A repo where nothing runs its
     tests, lint, or types automatically is worth raising on its own.
   - **Standard:** a judgment call caught late becomes a rule in the repo's standards doc (with none,
     `CODING_STANDARDS.md` and a pointer to it). A rule that misled gets clarified or removed.
   - **Pointer:** time lost finding something becomes one line in the agent instructions.
   - **Cleanup:** an instruction that a check should enforce, or that changes nothing an agent does, moves or goes.
   - **Access or tools:** what the agent couldn't reach, or a slow or costly command, and what would do the job.
   - **Preference:** a decision the user made the same way at least twice becomes an entry for
     `~/.config/fab/preferences.md`. Show its text in chat only; the record says "preference (in chat)".
   - **For fab:** a fab skill that told the agent to do the wrong thing. List it for the user; never edit fab from here.
3. **Rank** by what it cost and how likely it is to happen again.
4. **GATE:** present the record with the numbered candidates, wait for approval. This is the picks gate, held even when
   there are none, so the user sees nothing was found.
5. **Apply the picks,** each in its own commit.
   - A new check must fail on the original mistake (in a fixture or a scratch copy) and pass on the current tree. Never
     loosen an existing one.
   - A preferences entry is shown word for word and written only once the user approves that text, unless the file
     already says it. If you resume without that approved text, ask again.
   - List anything only the user can do (a CI secret, a service setting).

**GATE:** present the record with what was applied, wait for approval. Offer it as a choice (approve, or name what to
change), the way fab:grill asks.

## Output

Commits, plus the record (`.fab/<run>/retro.md`, or `retro-<n>.md`):

- **Scope:** the run, and whether the session itself was included.
- **Candidates:** ranked and numbered, each with its evidence, the change, the effort, and what happened: applied (with
  the SHA, and how a new check was proven), written to preferences, declined, or left for the user.
- **For fab:** skill problems to raise with fab.

## Done when

- Every candidate cites its evidence and has an outcome, and nothing unpicked changed.
- In a run, the record has its ledger rows: `started`, `draft` then `started` around the picks gate, `draft` at the end,
  then `approved` with the mtime (or `skipped` with a `gate` note when a recipe skips the final gate).
