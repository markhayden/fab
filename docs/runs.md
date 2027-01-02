# Runs

How a skill starts, saves, and resumes work, how it reports, and how it applies the user's own settings.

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
- A decision preferences settle isn't asked, unless the skill leaves it to the user (such as picks; a default
  [level](recipes.md#levels) of `hands-off` is the one exception). Say so in one line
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
  - A recipe's `started` row notes the run's [level](recipes.md#levels): `level: ask-key`. A gate the level
    doesn't hold is noted `gate: <level>`.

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

- What you say in the chat follows [Reporting](#reporting); what you found but weren't asked for follows [Loose
  ends](#loose-ends).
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
- **Revising something the user has seen:** keep a short note in it of what materially changed since that version, until
  they approve the revision, since nothing else remembers the old one. Without one, say so at the gate and show the
  affected decisions in full.
- **A step with several gates** appends `draft` at each, and `started` when one before the last is approved. Only the
  last gets `approved`.
- **A skill another step called** records in the caller's run, names its caller, and goes to the caller's gate, which
  settles it and any record it called in turn: `approved` (each with its own mtime) or `skipped`, as that gate was.
  `ui-kit`'s setup and reuse keep their own gates. With no run, every one of them reports in the chat.
- **One record per target.** Resume an unfinished one first, where it lives (a called skill, only in its caller's run).
  Another pass over a settled target happens only when the user asks, as `<skill>-<target>.2.md`, and so on.

## Reporting

How to word a progress report or an approval summary: what you say in the chat when you stop for the user. They read it
to act, so it holds only what could change their answer. The rest is in the record, and the report gives its path when
there is one.

The step owns what the user must see, answer, or do. Its question format, the lists and evidence it shows in the chat,
and its stopping rules win over this section (grill's questions, a pitch's verdict, stories' list, a picks gate's
candidates, a review with no run). When a gate presents a record "with every change" or "every commit", the record
holds the full list and the chat sums it up; only lists the user chooses from and evidence the step says to show
appear in the chat.

- **The outcome first,** in a sentence or two: what's done and the verdict the step earned, with any failure, accepted
  or unexplained. The evidence (totals, SHAs, what passed) stays in the record.
- **Then only these,** each only when it has something in it, under these names:
  - **Needs you:** only what the work waits on now. Numbered, each one either a decision, with your recommendation and
    what the other answer costs (and the numbers behind it), or a check the step has the user run, with its command or
    steps. A choice is the user's when it changes a criterion, a check, a dependency, a task boundary, or the design,
    when the spec's Boundaries reserve it, or when the step leaves it to them. Make every other call yourself and
    record it.
  - **Changed:** what the user would otherwise approve without seeing. When an artifact comes back for approval, what
    changed in it since the version they saw. When work is delivered, where it departs from what they approved.
    Implementation detail stays in the record. A review or decision the step requires is done first, never listed
    here instead.
  - **Risk:** a known limit or an unchecked thing, only when knowing it could reasonably change the approval, the
    rollout, or safe use. Say who it could hit, when, and what's still uncertain.
- **Nothing else is an ask.** Apart from Needs you and a gate's closing question, the report states what you did or
  will do. No "I'd…", "could also…", or "might be worth…": do it and say so, ask it, or leave it out.
- **At a gate that waits for approval, end with one question** that says what approving starts and names anything it
  can't undo.
- **Call things what the repo and the spec call them.** A name you coin for something that already has one ("speed
  marks" for benchmarks) can't be looked up.
- **3 to 6 lines,** not counting Needs you, and twice that at a recipe's closing or end gate. When nothing needs the
  user, say what happens next and stop.

## Loose ends

Things you noticed that no step asks you to record or decide: an edge case the spec doesn't cover, something outside the
run, an idea. Reported as a list, each becomes a follow-up and the run never ends, so settle each one yourself before
you report.

These aren't loose ends, and go where their skill says: a failed or unexplained check, a bug, a regression, a criterion
that's no longer true, a deviation, a review finding, whatever a skill tells you to list as not verified, and a skill's
own candidates.

- **Keep it** when knowing it could reasonably change the approval, the rollout, or safe use: someone could lose data or
  have it exposed, be locked out, be charged, or be misled about the state of their work. When you can't tell, look
  into it before you report instead of listing the doubt; keep what's still credible, with what remains uncertain. Put
  it in the step's record under Noticed (in `<recipe>.md` once that record is approved), and in the report under Risk,
  or Needs you when there's a decision. A recipe's closing or end brief repeats the ones that still apply.
- **Leave it out** otherwise, of the record and the chat: it wouldn't change a decision, safe use, or later work. Don't
  offer a ticket or another pass.

Nothing is reported as just "open", and a report doesn't close by offering more work. Don't ask again about what a
gate settled (a candidate not picked, a finding declined, a bug left alone). So before offering fab:debug for a bug,
check the run's records: when the user already declined that fix, cite the decision and skip the offer, even where the
skill says to make it. When a settled item's consequence still matters to the rollout or safe use, a recipe's closing or
end brief states it under Risk, with the decision, without reopening it.

## Keeping `.fab/` out of git

Make sure `.fab/.gitignore` exists and holds the single line `*`, which hides the whole folder, itself included. Never
edit a tracked `.gitignore` for this.
