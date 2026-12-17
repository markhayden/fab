# Runs

How a skill starts, saves, and resumes work, and how it applies the user's own settings.

## Personal layer

Optional, private files that live outside the plugin, so plugin updates never touch them:

| Path | Purpose |
|---|---|
| `~/.config/fab/voice.md` | Voice profile read by `voice` |
| `~/.config/fab/preferences.md` | Personal rules that apply across skills (e.g. "no compatibility shims on personal projects") |
| `~/.config/fab/skills/<name>.md` | Per-skill override: extra instructions for one skill or recipe |

**Precedence:** per-skill override → `preferences.md` → fab defaults.

**Limits:** an override may change *how* a skill works. If it conflicts with a gate a recipe promised, or with a
required handoff artifact, the agent surfaces the conflict and asks rather than applying it silently.

A missing file is normal; continue silently. A file that exists but can't be read gets a one-line warning and
the run continues on defaults. Creating any file under `~/.config/fab/` is a write: ask first.

Write overrides as outcomes ("always include a rollback section"), not step references ("in step 3"), so they
keep working when fab changes.

## Runs and handoff artifacts

Workflow skills hand off through files in the target project, not through chat context.

- **Run directory:** `<project>/.fab/<YYYY-MM-DD-slug>/`, where `<project>` is the git top-level directory, or the
  current directory outside git. Resuming takes the slug or the path.
- **Artifacts:** each workflow skill writes one file into the run directory (the set is defined by the chain skills:
  `grill.md`, `stories.md`, `spec.md`, `design.md`, `plan.md`, `build.md`, `tests.md`; plus one `review-<target>.md` per
  review, one `debug-<bug>.md` per bug, one `simplify-<target>.md` per simplify pass, one `knowledge-<target>.md` per
  knowledge pass, one `docs-<target>.md` per docs pass, one `ui-kit-<job>.md` per UI kit job, `retro.md` when a run is
  looked back on (numbered after the first), `pitch.md` when an idea was pitched first, and supporting files grill or
  pitch writes: `research-<topic>.md` and `questions-<who>.md`). A research file answers one question from primary
  sources, cites each, and is linked from the artifact that relied on it. Standalone utility skills (like `voice`) write
  no project state.
- **`ledger.md`:** append-only table, one row per event, its note a few words:

  ```markdown
  | When (UTC) | Step | Artifact | Status | Note |
  |---|---|---|---|---|
  | 2026-11-20T06:40:00Z | spec | spec.md | approved | mtime 1763620800.123456789 |
  ```

  - **Status** is one of `started`, `draft`, `approved`, `skipped`.
  - A `skipped` row's note starts with `gate` (the work was done, approval skipped) or `step` (the work isn't owed in
    this recipe).
  - An `approved` row records the artifact's full-resolution mtime (`stat -f %Fm` on macOS, `stat -c %.9Y` on Linux).

- **Resume:** an unfinished pitch (its latest row `started` or `draft`) comes first: continue it from its Pending item,
  or re-present its verdict gate. Otherwise the next action is the first step with no `approved` or `skipped` row. A
  `draft` artifact is re-presented at its gate, not regenerated. If an approved artifact's current mtime differs from
  the one recorded at approval, re-present it for confirmation before continuing; for `pitch.md`, that means a fresh
  verdict at its gate. Records outside the chain (`review-<target>.md`, `debug-<bug>.md`, `simplify-<target>.md`,
  `knowledge-<target>.md`, `docs-<target>.md`, `ui-kit-<job>.md`, `retro.md`) whose latest row is `started` or `draft`
  never decide the next step (a run a recipe drives follows the recipe's Steps table instead): name them when resuming
  the run, and continue one when the user picks it or calls its skill.

## Starting or joining a run

Every workflow skill does this first, whether a recipe runs it or the user calls it directly. Work can start anywhere,
and nothing approved is ever redone.

1. **A run was named** (slug or path): use it.
2. **Otherwise, look for open runs** in `<project>/.fab/`: a run is open until its last chain step (`test`) has an
   `approved` or `skipped` row, so a run started by one standalone skill stays open for a recipe to pick up. A run a
   recipe drives (its latest recipe row for `<recipe>.md` is `started` or `draft`) stays open until that row is
   `approved` or `skipped`, whatever its chain rows say; once it is, the run is closed. A run whose
   latest pitch row is an `approved` killed or parked verdict is closed too; naming it reopens it. Ignoring `retro`
   rows, a run whose rows are all `debug`, `review`, `simplify`, `knowledge`, `docs`, or `ui-kit` rows (work done
   outside the chain, such as a bug fix) is closed once each record's latest row is `approved` or `skipped`. `retro`
   rows never count toward whether a run is open: a retro never reopens or holds open a run. Exactly one: if the user's
   message clearly continues it (for example, answers its pending question), continue it and say which run; otherwise
   offer it by name and ask whether to continue it or start fresh. Several: list the newest five and ask which. Never
   pick one silently. (Skills that look back offer closed runs instead: see
   [Looking back at a run](repo-work.md#looking-back-at-a-run).)
3. **No run to join:** create one named `<today's date>-<short slug>`, e.g. `.fab/2026-11-20-export-retry/`; the date
   prefix keeps runs in order. Show the path in your first message and let the user rename the slug. Then make sure
   `.fab/` is kept out of git (below).
4. **Joining mid-chain:** an earlier step with no row is not run. Append a `skipped` row with the note
   `step: started later in chain`.
5. **No run at all** is allowed for `review` and `retro` alone, when the work has no run (someone else's branch,
   or a session with no run), and for a skill a runless review calls, directly or through another skill: the record goes
   in chat.
6. **Earlier chat counts:** if the work was already discussed before the run existed, carry what was settled into the
   artifact (marked "from the conversation") instead of asking again.

## Writing during a step

- Append a `started` row when the step begins.
- **Write for whoever reads it next.** An artifact holds what's true now: every decision that stands, why, and the facts
  behind it. Replace what changed instead of adding to it, keeping "not X, because Y" when someone might suggest X
  again. Leave out anything git or the code already shows.
- For interactive steps, save each answer as it settles something, so an interrupted session can work out what to ask
  next.
- When the artifact is complete and waiting at its gate, append a `draft` row. On approval, append an `approved` row
  with the mtime.
- A step with several gates (build's checkpoints) appends a `draft` row at each one, and a `started` row noting the gate
  when an intermediate one is approved. Only its last gate gets the `approved` row. Resuming with a `draft` as the
  step's last row re-presents that gate.
- A record made by a skill another step called (`review`, `debug`, `simplify`, `knowledge`, `docs`, `ui-kit`) uses the
  caller's run, names its caller, and goes to the caller's gate (except `ui-kit`'s setup record, and its reuse record,
  which settles at its own gate before plan starts). Settling that gate (approved or skipped) appends the same status
  for each called record presented there, and for any record those called in turn, approved ones with their own mtime.
  With no run (a review of someone's branch), every record down that chain of calls goes in chat too.
- A decision settled by `~/.config/fab/preferences.md` is not asked, unless the skill reserves it for the user (such as
  picking which changes to make). Say so in the chat in one line ("From your preferences: …") and mark it "from
  preferences" in the artifact, so the user can overrule it at the gate.
- `simplify`, `knowledge`, `docs`, and `ui-kit` (its target is the job, within one run) write one record per target
  (`<skill>-<target>.md`, where `<target>` is a short slug, never a path: `docs/api` becomes `docs-api`). An unfinished
  record for that target is resumed first, where it lives (a called skill resumes only records in its caller's run).
  Another pass over a target whose record is approved or gate-skipped happens only when the user asks, as
  `<skill>-<target>.2.md`, `.3.md`, and so on.

## Keeping `.fab/` out of git

Whenever a skill uses `.fab/`, make sure `.fab/.gitignore` exists and contains the single line `*`. Git then
ignores the whole folder, that file included. It needs no write to `.git/` (which sandboxes often block), works in
linked worktrees, and is harmless outside git.

Never edit a tracked `.gitignore` for this.
