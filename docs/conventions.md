# Conventions

The rules for writing fab skills and recipes. `tools/check` enforces everything marked **(checked)**. If a rule here and
the checker disagree, the checker is wrong: fix it to match this file.

Running a skill never needs this file. What skills follow as they run is in [runs](runs.md),
[repo-work](repo-work.md), and [recipes](recipes.md); a skill links only the sections it needs.

## Naming

- A skill's name is its directory name: `skills/<name>/SKILL.md` with `name: <name>`. **(checked)**
- Names are lowercase letters, digits, and hyphens; they start with a letter; ≤32 chars. **(checked)**
- Names carry no prefix: Claude and Codex add the `fab:` namespace, Antigravity adds none.
- Invocation by host: Claude `/fab:<name>`, Codex `$fab:<name>`, Antigravity `/<name>`.
  Antigravity's own `/plan` and `/voice` win over fab's, so there you ask for those two by name ("run fab's plan
  skill"); recipes read a skill's file directly, so they're unaffected. A new skill name that matches an Antigravity
  built-in command needs the same note in the README.
- **Skills** are named for the action they perform or what they produce: `grill`, `stories`, `spec`, `design`, `plan`,
  `build`, `test`, `voice`.
- **Recipes** that run the build flow are named `<size>dev`: `bigdev` (full ceremony), `tinydev` (light).
  Other recipes get a plain name for the kind of work (e.g. a future `spike`).
- Every new skill or recipe gets a **name review** in its grill session, before it ships.
- Renaming a skill or recipe also renames its override file (`~/.config/fab/skills/<name>.md`) and is a
  **major** version bump.

## Kinds

Every `SKILL.md` declares its kind in frontmatter. **(checked)**

| `kind` | What it is | Invocation |
|---|---|---|
| `skill` | Building block: one job, owns its process | Explicit or automatic |
| `recipe` | Orchestrator: sequences skills with gates; almost no process of its own | **Only when the user names it** |

A recipe runs only when the user names it: as a command (`/fab:<name>`, `$fab:<name>`, `/<name>`) or in a sentence ("use
<name> for this"). A request that merely matches one is handled by the skills it asks for. Two lines say so:

- its description ends with `Use only when the user names <name>.`
- the first line under its title starts with `Run this only when the user named <name>` **(checked)**

Recipes aren't hidden from the model. They were until 1.2.9, and then a host only started one from a command at the very
start of a message: named anywhere else, the agent couldn't see it and said it wasn't installed.

## Skill shape

```markdown
---
name: <name>
kind: skill
description: <≤300 chars: what it does + the phrases that should trigger it>
---

# <Title>

<1–2 lines: the artifact it produces and why it exists>

## Inputs
## Process
## Output
## Done when
## Traps        (optional)
```

- Required sections for `kind: skill`: **Inputs, Process, Output, Done when**. **(checked)**
- Required sections for `kind: recipe`: **Steps, Rules**. **(checked)**
- `description` is non-empty and ≤300 characters. **(checked)** It is loaded into every session, so it
  carries what the skill does and when to use it. Nothing else.
- Aim for ~100 lines. Over 150 lines is a warning (the check still passes). **(checked)** Move detail into
  `skills/<name>/references/*.md`, and have `SKILL.md` say exactly when to read each file.
- Every relative link and `references/` path must resolve. **(checked)**

### Writing the body

- Write only what the model wouldn't do on its own: fab's opinions, file locations, gates, thresholds.
  Don't teach general engineering.
- Give the reason for a rule in one clause instead of capitalizing it. Keep strict ordering for gates.
- Add a **Traps** entry only for a failure you've actually seen.
- "Done when" items are evidence (output, path, commit SHA), never "I checked".
- Stay neutral between hosts: never name host-specific tools or features in a skill body. Say "ask the
  user", "use a fresh sub-agent if available". **(checked)**: see Forbidden strings. The one exception is a
  `references/` file that gives the commands for calling one host's CLI from another (`review`'s cross-host
  reviewers); the skill body still names no host.
- Refer to another skill as `fab:<name>`, with no host sigil (`/` or `$`), so one body works in every host. Every
  `fab:<name>` under `skills/` must name an existing skill. **(checked)**

## Gates

A gate is a point where the agent stops for approval. Always written exactly as:

```markdown
**GATE:** <what to present>, wait for approval.
```

Every gate decision goes in the run's `ledger.md`. A recipe's Steps table says, for each gate, whether it's kept or
skipped, and under **Held through** the last level that holds it.

## Recipe steps

A recipe's `## Steps` section holds one table, which agents follow and programs read, so its cells use fixed forms.
**(checked)**

- **Columns,** exactly: `#`, `Step`, `Skill`, `Gate`, `Held through`, `<recipe> adds`. Rows are numbered 1, 2, 3, …
- **Step:** a name, not empty and not repeated in the recipe.
- **Skill:** the recipe's own name, for a step the recipe does itself, or one or more `fab:<skill>` separated by commas,
  each with an optional mode in parentheses: `fab:ui-kit (reuse)`.
- **Gate:** one of
  - `kept`, `kept, after fab:review`, or `kept, when <text>`;
  - `skipped`;
  - `a question` or `a question, when <text>`;
  - `final at <N>`, `final at <N>; others skipped`, or `picks kept; final at <N>`, where row `<N>` exists.
- **Held through:** `ask-all`, `ask-key`, or `hands-off`: the last level, in that order, at which the gate is held. A
  `skipped` gate takes `-`, and only a skipped one.
- No cell contains `|`, and the section holds no other table.
- **`<recipe> adds`:** free text. A condition ("Skipped when there's no UI") goes here, for an agent to judge.
- **Routes,** when a recipe has more than one way through its table, go under it, one line each:
  ``- **Route `<name>`** (<when>): rows 1, 9, 11–13.`` Every row named exists. A recipe with no such line has one
  route, every row.

## Recipe data

`recipes.json` at the repo root publishes every recipe's Steps table and routes for programs that run recipes. The
tables are the source: write the file with `go run ./tools/check --write`, never by hand. It must match the tables.
**(checked)**

- Each step has its number, name, skills (with modes), whether the recipe does it itself, its gate, the level it's
  held through (empty for a skipped gate), and the recipe's text for it. A gate's `kind` is `kept`, `skipped`,
  `question`, or `final` (its approval waits for step `finalAt`).
- The file opens with `format` and the level names in order. Raise `format` with any change a reader of the old
  format would misread: a field renamed, removed, or given a new meaning, or a new gate kind. A new field that an old
  reader can ignore doesn't raise it.
- The file doesn't carry fab's version, which lives in the plugin files.

## The override line

Every skill and recipe includes this line, verbatim, under **Inputs** (recipes: under **Rules**): **(checked)**

```markdown
- Personal override: if `~/.config/fab/skills/<name>.md` exists, read it and apply it on top of this skill.
```

with `<name>` replaced by the skill's own name. Recipes pass each child skill's override path along when they
run that skill, including in a fresh sub-agent.

## Forbidden strings

`tools/check` fails if any file under `skills/` contains these (case-insensitive). **(checked)** Docs, tooling, and
test fixtures may name them.

| String | Why |
|---|---|
| `agent-skills:` | reference to the old pack's slash commands |
| `waffleoff` | the old global command fab replaces |
| `AskUserQuestion`, `TodoWrite`, `EnterPlanMode`, `ExitPlanMode` | Claude-only tool names |
| `request_user_input`, `update_plan` | Codex-only tool names |
| `run_command`, `ask_question`, `update_steps`, `invoke_subagent` | Antigravity-only tool names |

## Versioning

- The version lives in `.claude-plugin/plugin.json`, `.codex-plugin/plugin.json`, and `.antigravity-plugin/plugin.json`,
  and they must match. **(checked)**
- Bump on every shipped change: **patch** for wording and changes inside existing skills, **minor** for a new skill,
  recipe, or host, or a behavior a user can choose (a level), **major** for a rename or removal.
- A merged bump is released: the workflow tags it `v<version>`. Never make or move a tag by hand.
- Both catalogs (`.claude-plugin/marketplace.json`, `.agents/plugins/marketplace.json`) point at the repo root and list
  the plugin `fab`. **(checked)**

## Commits

Conventional Commits: `<type>(<scope>): <summary>`, with types `feat`, `fix`, `docs`, `chore`, `test`. No co-author or
AI-attribution trailers.
