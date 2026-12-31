---
name: review
kind: skill
description: Adversarial review by one fresh reviewer on each installed host, at least two in all, with a second round to check the fixes; you settle what's left. Use on a diff, a branch, or a run artifact, or when the user says "review this" or "get a second opinion".
---

# Review

Has different models attack the work before anyone relies on it. They find problems; you decide what's worth changing,
and record it in `review-<target>.md`.

## Inputs

- The target: a diff (a fixed point to `HEAD`, e.g. build's starting SHA), a branch, or a run artifact (`spec.md`,
  `plan.md`, …).
- The run: when one is named or open for this work, join it as in [Starting or joining a
  run](../../docs/runs.md#starting-or-joining-a-run). With no run (say, someone else's branch), the record goes in chat
  and there's no gate.
- What the target answers to: for a diff, `spec.md` (plus `plan.md` and `design.md`); for an artifact, the ones before
  it in the chain; with neither, the user's request.
- The repo's written standards: its agent instructions, contributing, and style docs.
- Preferences: `~/.config/fab/preferences.md`. Anything it settles is not asked.
- Personal override: if `~/.config/fab/skills/review.md` exists, read it and apply it on top of this skill.

## Process

In a run, follow [Writing during a step](../../docs/runs.md#writing-during-a-step). Save the record after every round,
with the current SHA, an artifact's mtime, and the fixes made so far. If any of them no longer matches when you resume,
ask before going on.

1. **Pin the target.** Confirm the diff isn't empty, or the artifact exists. Ask before making fixes in a tree that
   holds other uncommitted changes.
2. **Pick the reviewers,** two or three, each read-only with a fresh context:
   - one on every other supported host whose command-line agent is installed, on its most capable model
     ([references/cross-host.md](references/cross-host.md) has the commands);
   - one fresh sub-agent on this host, or two when no other host is available, each taking one part of the brief.

   A reviewer that fails gets one retry, then it's out. If that leaves fewer than two, add one sub-agent on this host;
   if that fails too, cover the gap yourself. Say so in the record.
3. **Round 1: look at everything.** Start them all together with [references/briefs.md](references/briefs.md). Each
   covers both parts, except two sub-agents sharing them:
   - **Spec:** what's missing, what nobody asked for, and what looks done but is wrong.
   - **Standards:** where it breaks the repo's written rules and, for code, makes it harder to work with.

   Then compare what came back: the same finding from two reviewers is one finding.
4. **Answer each finding.** You have the context the reviewers lack, so check a finding before acting on it.
   - **Must fix** (as the briefs define it): fix it, or say why it's wrong. A bug in code goes to fab:debug, usually its
     fast path.
   - **Optional:** take it when it's clearly better and cheap. Otherwise decline it in a few words.
   - Make the smallest fix that settles it. Don't grow a spec or plan to answer a hypothetical, or weaken a test or
     check.
   - A fix that would change a criterion, a check, a dependency, a task boundary, or the design is the user's call: list
     it under Open disputes. An edit to an approved artifact sends it back to its gate.
5. **Round 2: check the fixes.** Skip it when round 1 changed nothing and no must-fix was declined. Otherwise the same
   reviewers get the target with its uncommitted fixes and what happened to each
   finding. They raise only fixes that don't hold, declined must-fixes they still stand by, and must-fixes missed
   before.
6. **Make the call.** Answer round 2 the same way, check those fixes yourself, and stop: there's no third round. A
   must-fix you and a reviewer still disagree on is an open dispute for the user, with your recommendation.
7. **Then test.** Between rounds, don't commit or run the suite; a quick test that proves one fix is fine. For code, now
   run everything ([Running checks](../../docs/repo-work.md#running-checks)) and commit the fixes together once it
   passes. Edits to run artifacts need no tests and stay uncommitted.

A change made after the review (a recipe sends these back) gets one round on that change alone, then steps 6 and 7.

**GATE:** present `review-<target>.md` and any open disputes, wait for approval. When another step called review, the
record goes to that step's gate instead.

## Output

One commit of fixes, or artifact edits, plus `.fab/<run>/review-<target>.md` (e.g. `review-build.md`):

- **Target:** the diff range or artifact, what it answered to, and each reviewer's host and model.
- **Missing reviewers:** any that were skipped or failed, why, and what covered for them, so a gap never reads as a
  clean pass.
- **Findings:** per round, one line each: who raised it, Spec or Standards, its label, the place, the problem, and what
  you did. A declined one says who declined it, you or the user, and why. The same finding from two reviewers is one
  line.
- **Checks:** for code, the full run's result and the fix commit's SHA.
- **Open disputes:** both sides in a line each, and your recommendation.

## Done when

- Round 1 ran with at least two reviewers, or the record says why not. Round 2 ran, unless there was nothing to check
  or the caller asked for one round. Every finding has an answer.
- In a run, `review-<target>.md` has its ledger rows: `started`, `draft` after step 7, then `approved` with the mtime
  when its gate or the calling step's is approved (or `skipped` with a `gate` note when a recipe skips approval).
