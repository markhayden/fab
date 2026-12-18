# Runs

How a skill starts, saves, and resumes work, and how it applies the user's own settings.

## Personal layer

Optional, private files outside the plugin, so updates never touch them:

| Path | Purpose |
|---|---|
| `~/.config/fab/voice.md` | Voice profile read by `voice` |
| `~/.config/fab/preferences.md` | Personal rules that apply across skills |
| `~/.config/fab/skills/<name>.md` | Extra instructions for one skill or recipe |

- The skill's own file wins over `preferences.md`, which wins over fab's defaults.
- They change *how* a skill works. When one conflicts with a gate a recipe keeps or an artifact a later step needs, say
  so and ask.
- A missing file is normal. Warn in one line about one you can't read, and go on with the defaults.
- Ask before writing any of them. Word an entry as an outcome ("always include a rollback section"), not a step number,
  so it survives changes to fab.
- A decision preferences settle isn't asked, unless the skill leaves it to the user (such as picks). Say so in one line
  and mark it "from preferences" in the artifact, so the user can overrule it at the gate.

## Runs and handoff artifacts

Skills hand work to each other through files in the project, not through the chat.

- **Run directory:** `<project>/.fab/<YYYY-MM-DD-slug>/`, where `<project>` is the git top-level folder, or the current
  one outside git.
- **The chain:** `grill.md`, `stories.md`, `spec.md`, `design.md`, `plan.md`, `build.md`, `tests.md`, one per step, in
  that order.
- **Records,** outside the chain: `pitch.md`, `review-<target>.md`, `debug-<bug>.md`, `simplify-<target>.md`,
  `knowledge-<target>.md`, `docs-<target>.md`, `ui-kit-<job>.md`, and `retro.md`. `<target>` is a short slug, never a
  path.
- **Supporting files:** `research-<topic>.md` answers one question from primary sources, cites each, and is linked from
  the artifact that relied on it. `questions-<who>.md` holds questions for someone else.
- **`ledger.md`:** append-only table, one row per event, its note a few words:

  ```markdown
  | When (UTC) | Step | Artifact | Status | Note |
  |---|---|---|---|---|
  | 2026-11-20T06:40:00Z | spec | spec.md | approved | mtime 1763620800.123456789 |
  ```

  - **Status** is `started`, `draft`, `approved`, or `skipped`.
  - A `skipped` note starts with `gate` (the work was done, approval skipped) or `step` (the work wasn't needed).
  - An `approved` note has the artifact's full-resolution mtime (`stat -f %Fm` on macOS, `stat -c %.9Y` on Linux).

- **Resume:** an unfinished pitch comes first. Otherwise the next action is the first chain step with no `approved` or
  `skipped` row; a recipe follows its own Steps table instead. Present a `draft` again at its gate; don't redo it. When
  an approved artifact's mtime no longer matches its row, get it approved again, with a new row, before going on. Name
  any unfinished record, and continue it when the user picks it or calls its skill.

## Starting or joining a run

Every workflow skill does this first, however it was called. Work can start at any step, and nothing approved is redone.

1. **A run was named:** use it.
2. **Otherwise, look for open runs** in `<project>/.fab/`. With one, continue it if the message clearly does (say
   which), or offer it by name against starting fresh. With several, list the newest five and ask. Never pick one
   silently. What closes a run:
   - **Run by a recipe:** the recipe's latest row is `approved` or `skipped`, whatever its other rows say.
   - **Killed or parked pitch:** that verdict, until the user names the run again.
   - **Only records** other than a pitch (a bug fix, a review): each one's latest row is `approved` or `skipped`.
   - **Anything else:** `test` has an `approved` or `skipped` row.

   A `retro` row never counts. (Skills that look back offer closed runs instead: see [Looking back at a
   run](repo-work.md#looking-back-at-a-run).)
3. **None to join:** create `.fab/<today's date>-<short slug>/`, show its path in your first message, and let the user
   rename it. [Keep it out of git](#keeping-fab-out-of-git).
4. **Joining mid-chain:** append a `skipped` row for each earlier chain step that has none, noting
   `step: started later in chain`. Not in a recipe's run: its record says what it left out.
5. **No run at all** is fine only for `review` and `retro` when the work has none (someone else's branch), and for any
   skill they call. Their records go in the chat.
6. **Earlier chat counts:** carry over what was already settled, marked "from the conversation", instead of asking
   again.

## Writing during a step

- Append a `started` row when the step begins, a `draft` row when its artifact waits at the gate, and an `approved` row
  with the mtime once it's approved.
- **Write for whoever reads it next.** An artifact holds what's true now: every decision that stands, why, and the facts
  behind it. Replace what changed instead of adding to it, keeping "not X, because Y" when someone might suggest X
  again. Leave out anything git or the code already shows.
- **Size it to the change.** A one-line change gets a few lines in each file, not every heading filled in:
  - Leave out a section with nothing to say, and don't write "None". Keep a result even when it's empty-handed (a
    verdict, a finished round with no findings, no open disputes), and anything the skill says is never empty.
  - Say each thing once, in the file that owns it; elsewhere, point to it. Ledger notes stay as the skill gives them.
  - Use a sentence, not a table, when every row would say the same, except for a table the skill names.
- Save each answer as it settles something, so an interrupted session can work out what to ask next.
- **A step with several gates** appends `draft` at each, and `started` when one before the last is approved. Only the
  last gets `approved`.
- **A skill another step called** records in the caller's run, names its caller, and goes to the caller's gate, which
  settles it and any record it called in turn: `approved` (each with its own mtime) or `skipped`, as that gate was.
  `ui-kit`'s setup and reuse keep their own gates. With no run, every one of them reports in the chat.
- **One record per target.** Resume an unfinished one first, where it lives (a called skill, only in its caller's run).
  Another pass over a settled target happens only when the user asks, as `<skill>-<target>.2.md`, and so on.

## Keeping `.fab/` out of git

Make sure `.fab/.gitignore` exists and holds the single line `*`, which hides the whole folder, itself included. Never
edit a tracked `.gitignore` for this.
