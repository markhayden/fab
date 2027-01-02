# fab: repo instructions

fab is a plugin of dev skills and recipes for Claude Code, Codex, and Antigravity, built from one `skills/` directory.

## Read first

- `docs/runs.md`, `docs/repo-work.md`, `docs/recipes.md`: the rules skills follow as they run. A rule two skills share
  lives in one of these.
- `docs/conventions.md`: the rules for writing skills and recipes. `tools/check` enforces the ones marked
  **(checked)**; if the two disagree, fix the checker to match the doc.

## Setup (once per clone)

```sh
git config core.hooksPath .githooks   # pre-commit runs tools/check
```

Requires Go 1.24+ for development only. Installing fab as a plugin needs no Go.

## Commands

```sh
go run ./tools/check   # validate skills, recipes, manifests
go run ./tools/check --write   # after changing a recipe's Steps table: rewrite recipes.json, then validate
go test ./...          # validator tests
agy plugin validate .  # when Antigravity is installed; one expected warning (AGENTS.md isn't a plugin rule)
```

## Rules

- Every commit passes `go run ./tools/check`. Never bypass the hook with `--no-verify`.
- Conventional Commits: `<type>(<scope>): <summary>`, types `feat`, `fix`, `docs`, `chore`, `test`.
- No `Co-Authored-By` or any AI-attribution trailer on commits, and no attribution line in PR descriptions.
- Bump the version in all three `plugin.json` files on every shipped change (see conventions: Versioning). The merged
  bump is the release: CI tags it. Never make or move a tag by hand.
- Never put personal data (voice profile, preferences) in this repo. It belongs in `~/.config/fab/`.
- Skill bodies stay host-neutral: no host-specific tool names (see conventions: Forbidden strings).
