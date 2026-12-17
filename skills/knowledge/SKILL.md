---
name: knowledge
kind: skill
description: Keep a repo's internal docs true (knowledge base, AGENTS.md, ADRs, glossary, committed specs and plans) and carry a run's lasting decisions into them. Use after a run, or when the user says "is the KB stale", "check the internal docs", "write an ADR", or "add to the glossary".
---

# Knowledge

Keeps what agents and maintainers read about a repo true, and keeps the why behind decisions from vanishing with the
run, since `.fab/` is never committed. Public docs are fab:docs's job.

## Inputs

- The target, one of:
  - a **run**, chosen and bounded as in [Looking back at a run](../../docs/repo-work.md#looking-back-at-a-run). Its
    decisions are in `grill.md`, `spec.md`, `design.md`, `plan.md`, `build.md`, and any `debug-*.md`. With no changes
    listed, ask whether to name commits or check the decisions only;
  - an **audit:** a folder or the whole repo;
  - a **decision** or a **term** the user names ("write an ADR for …", "add X to the glossary"): only that one.
- The run anything else records in: the caller's when another step or a recipe calls this (see [Writing during a
  step](../../docs/runs.md#writing-during-a-step)). Called from a review with no run, skip the file and the ledger and
  hold both gates in chat. Otherwise [start or join one](../../docs/runs.md#starting-or-joining-a-run).
- The repo's internal docs: its agent instructions, knowledge folders, ADRs, glossary, and committed specs and plans.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked (picks excepted).
- Personal override: if `~/.config/fab/skills/knowledge.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step),
[Committing during a step](../../docs/repo-work.md#committing-during-a-step), and
[Picks](../../docs/repo-work.md#picks). Read [references/records.md](references/records.md) before writing an ADR, a
status line, or a glossary entry; the repo's own convention wins, and ask if it conflicts with itself.

This skill only edits docs: when a doc is right and the code is wrong (or the repo says the doc wins), report the bug
and offer fab:debug.

1. **Sort the docs in scope:** **living** ones describe how things are now (a KB page, architecture notes, the
   instructions file); **dated** ones record a moment (an ADR, a numbered or dated spec or plan).
2. **Find drift.** Check their claims (paths, commands, names, behavior) against the code: for a run, the docs its
   changes could affect; for an audit, all of them, starting with those last changed before the code they describe. Ask
   about drift that only uncommitted code shows. Fix a living doc. Never rewrite a dated one; only its status line
   changes.
3. **Place each decision** (from the run, or the one named):
   - an **ADR** when it's hard to reverse, surprising without context, and a real trade-off, all three. Ask when one the
     user wants as an ADR isn't;
   - a **KB note** when it's a fact an agent would otherwise have to rediscover: edit the page that covers it or propose
     a new one, and use the instructions file only when there's no knowledge folder;
   - otherwise it stays in the run.
4. **Glossary.** Each project-specific term a run settled, or the one the user named, gets one entry. Ask when two words
   mean one thing or one word means two. An audit corrects entries and proposes new ones.
5. **Commit the fixes together:** living docs, glossary changes, and "outdated as of" status lines for dated records
   that nothing will replace.
6. **GATE:** present `knowledge-<target>.md` with the proposed ADRs, KB pages, and (from an audit) glossary terms, and
   the dated record each would replace, wait for approval. This is the picks gate.
7. **Write the picks,** each in its own commit that also points the record it replaces to it. A dated record whose
   replacement wasn't picked gets an "outdated as of" status in a last commit.

**GATE:** present `knowledge-<target>.md` with every commit, wait for approval. Offer it as a choice (approve, or name
what to change), the way fab:grill asks. When another step or a recipe called this in a run, it goes to the caller's
gate instead.

## Output

Commits, plus `.fab/<run>/knowledge-<target>.md`:

- **Target:** the run, area, decision, or term; the caller if any; and the commits checked.
- **Docs checked:** each one in scope, and whether it was right, fixed or marked (with the SHA), or you can't tell.
- **Decisions and terms:** each one and where it went.
- **Bugs reported:** where the doc was right and the code wrong.
- **Proposed:** each new record, and whether it was picked (with the SHA) or declined.

## Done when

- Every internal doc in scope was checked, and no dated record was rewritten.
- Every decision and settled term has a place.
- In a run, `knowledge-<target>.md` has its ledger rows: `started`, `draft` then `started` around a picks gate, `draft`
  at the end, then `approved` with the mtime (or `skipped` with a `gate` note when the caller or a recipe settles it).
