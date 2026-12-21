# Reviewer briefs

Read this when starting a round in `review`. A brief is the opening, both parts, and the ending; round 2 adds its block.
Two sub-agents on one host get one part each. Add any line [cross-host.md](cross-host.md) gives for a host's briefs.

## Opening

```
You are an adversarial reviewer. Read-only: do not edit anything, and run no skills or plugins.
Target: [the file holding the diff and commit list, or the artifact path]
It answers to: [spec.md / plan.md / design.md paths, the upstream artifacts, or the user's request quoted in full]
The repo's written standards: [paths]
Judge the target itself, not any summary its author wrote.
```

## Spec

```
Find where the target doesn't do what it answers to: requirements missing or partly done, things nobody asked for, and
things that look done but are wrong. Quote the requirement.
```

## Standards

```
Find where the target breaks a written standard (cite the rule) and, for code:
- what makes it harder to work with: misleading names, the same logic in several places, one change scattered across
  many files, logic living far from its data, a string or number standing in for a real concept, abstraction or options
  nothing needs, wrappers that only pass calls along, needless complexity. A written standard beats these.
- what lowers the bar: a suppressed warning, a skipped or deleted test, a removed assertion, a weaker threshold, a stub
  or empty catch standing in for behavior, or a new sleep, retry, or raised time limit. Only a written standard excuses
  one, except that a wait or limit just needs a sensible reason.
Skip anything an automated check enforces; those run after the review.
```

## Ending

```
Label each finding:
- must fix: you can name who or what goes wrong and when. It gives a wrong result, loses or exposes data, breaks a
  requirement or written standard, lowers the bar, or would lead someone to build the wrong thing.
- optional: everything else worth saying, at most three.
For a spec or plan, whoever builds it is capable and has the code. Don't report wording, details they can settle
themselves, or unlikely cases the requirements don't mention, unless one could lose or expose data.
A short list of real problems beats a long one, and "nothing found" is a good answer.
Reply with the findings only, most important first, each with its exact place, in under 500 words.
```

## Round 2

```
What happened to each earlier finding: [must fix or optional, finding → fixed: <how> / declined: <why>]
Report only: a fix that doesn't hold or broke something, a declined must-fix you still stand by and why, and any new
must fix. No new optional findings. If it's ready, say so.
```

The smells come from Matt Pocock's `code-review` skill (MIT), itself drawn from Fowler's *Refactoring*. The bar-lowering
check adapts Addy Osmani's `constraint-driven-development`, and judging the work rather than its summary adapts his
`doubt-driven-development` (MIT).
