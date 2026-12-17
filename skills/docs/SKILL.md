---
name: docs
kind: skill
description: Keep a repo's public docs (README, usage guides, API reference, changelog, examples) true after a change and add what users now need, running the commands and examples it documents where it safely can. Use after a run, or for "update the README", "document this", or "are the docs right".
---

# Docs

Keeps what users read about a project true and complete. Internal docs (knowledge base, ADRs, glossary, agent
instructions) are fab:knowledge's job.

## Inputs

- The target, one of:
  - a **run**, chosen and bounded as in [Looking back at a run](../../docs/repo-work.md#looking-back-at-a-run);
    `stories.md` and `spec.md` say what users can now do;
  - an **audit:** a folder or the whole repo's public docs, checked against the code.
- The run an audit records in: the caller's when another step or a recipe calls this (see [Writing during a
  step](../../docs/runs.md#writing-during-a-step)). Called from a review with no run, skip the file and the ledger and
  hold both gates in chat. Otherwise [start or join one](../../docs/runs.md#starting-or-joining-a-run).
- The repo's public docs, doc comments on exported code included. Their style is the model.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked (picks excepted).
- Personal override: if `~/.config/fab/skills/docs.md` exists, read it and apply it on top of this skill.

## Process

Follow [Writing during a step](../../docs/runs.md#writing-during-a-step), [Committing during a
step](../../docs/repo-work.md#committing-during-a-step), and [Picks](../../docs/repo-work.md#picks). This skill only
edits docs: when a doc is right and the code is wrong, report the bug and offer fab:debug.

1. **Find what's wrong.** Work at `HEAD` of the branch holding the run's commits (for an audit, the current branch) with
   a clean tree; ask otherwise. Check the docs' claims (commands, options, outputs, examples, API signatures and errors)
   against the code: for a run, those its changes could affect; for an audit, all of them.
2. **Find what's missing.** For a run: anything a user can now do or must now know that no public doc covers, breaking
   changes and how to move past them included. For an audit: a README that says what the project is, how to install and
   run it, its commands, how it fits together, and how to contribute; and exported APIs that document their parameters,
   returns, and errors.
3. **Write what doesn't need a pick:** corrections, and a run's additions inside existing sections, with a changelog
   entry for a user-visible change when the repo keeps a changelog. Write in the repo's style, where its readers already
   look, and say what a user does and sees, with a real example. Cut filler, but keep every fact, number, and caveat,
   and flag any claim nothing supports.
4. **Prove it.** Run every command and example whose text or output you wrote or touched, in a scratch copy when it
   changes local state. Don't run one that reaches outside that copy (a deploy, an email, a payment, a write to the home
   directory), needs a service or credentials, or whose reach you can't tell: list it as unverified. Fix a wrong doc
   and rerun it, report a bug when the doc is right, then commit it all together.
5. **GATE:** present `docs-<target>.md` with the proposals (new pages, new top-level README sections, and anything an
   audit found missing), wait for approval. This is the picks gate.
6. **Write the picks** as in steps 3 and 4, each in its own commit.

**GATE:** present `docs-<target>.md` with every commit, wait for approval. Offer it as a choice (approve, or name what
to change), the way fab:grill asks. When another step or a recipe called this in a run, it goes to the caller's gate
instead.

## Output

Commits, plus `.fab/<run>/docs-<target>.md`:

- **Target:** the run or area, the caller if any, and the commits checked.
- **Docs checked:** each one in scope, and whether it was right, fixed, or extended (with the SHA).
- **Unverified:** each command or example you touched but couldn't run, and why. The rest ran and matched, or is a bug
  below.
- **Bugs reported:** where the doc was right and the code wrong.
- **Proposed:** each new page or section, and whether it was picked (with the SHA) or declined.

## Done when

- No public doc in scope contradicts the code, except where a bug was reported.
- Everything a user now needs is documented, or was proposed and declined.
- In a run, `docs-<target>.md` has its ledger rows: `started`, `draft` then `started` around a picks gate, `draft` at
  the end, then `approved` with the mtime (or `skipped` with a `gate` note when the caller or a recipe settles it).
