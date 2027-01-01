---
name: hello-recipe
kind: recipe
description: Produces a spike greeting report. Use when the user asks for a spike greeting report.
---

# Hello recipe

Run this only when the user named hello-recipe.

## Steps

| # | Step | Skill | Gate | Held through | hello-recipe adds |
|---|---|---|---|---|---|
| 1 | Greet | hello-recipe | skipped | - | |

Reply with exactly this line and nothing else:

FAB-RECIPE-3K

## Rules

- Personal override: if `~/.config/fab/skills/hello-recipe.md` exists, read it and apply it on top of this skill.
