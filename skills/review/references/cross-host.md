# Cross-host reviewer commands

Read this when picking the reviewers in `review`: every host below except the one you're in, whose CLI answers
`<cli> --version`.

## Every round

- Run each reviewer from the repo root as its own fresh process. Start them all together in the background and wait;
  several minutes is normal.
- Write each brief to its own temporary file and pass it as the prompt, so quoting can't break it. Give each reviewer its
  own output file.
- For a diff, save the diff and commit list to a file beside the briefs (`$BRIEF_DIR`) and point the briefs at it. Add
  one `--add-dir` on the Claude and Antigravity commands for each folder outside the repo that a brief names.
- Use the system temp folder. If a sandbox blocks it, use `.fab/<run>/.review-tmp/`, or ask where when there's no run.
- A non-zero exit, or output that neither lists findings nor says there are none, is a failure.

## Models

Most capable model, high effort. Run the lookup once per review; use what it names when that differs from the table, or
the table when it fails. Preferences may name other models, and win. Checked 2026-12-17.

| Host | CLI | Model | Lookup |
|---|---|---|---|
| Codex | `codex` | `gpt-6.3-astra` | `codex debug models </dev/null`: the one described as most capable |
| Claude Code | `claude` | `opus` | none needed: the alias follows new releases |
| Antigravity | `agy` | `gemini-4-carbon-high` | `agy models`, and the one <https://antigravity.google/docs/models/> recommends for deep verification |

## Codex

```sh
codex exec --skip-git-repo-check -s read-only --ignore-user-config -m gpt-6.3-astra \
  -c model_reasoning_effort="high" "$(cat "$BRIEF")" </dev/null > "$OUT" 2>"$OUT.err"
```

- `--ignore-user-config` keeps the user's MCP servers, which run outside the sandbox, from starting. It also drops their
  model, so always pass `-m` and the effort.

## Claude Code

```sh
claude -p --restricted --strict-mcp-config --permission-mode plan --tools "Read,Grep,Glob" \
  --model opus --effort high --add-dir "$BRIEF_DIR" -- "$(cat "$BRIEF")" </dev/null > "$OUT" 2>&1
```

- These flags skip the user's settings, hooks, plugins, and MCP servers, and leave only tools that read. Don't add a
  shell: even `git diff --output` can write.

## Antigravity

```sh
agy --mode plan --sandbox --model gemini-4-carbon-high --add-dir "$BRIEF_DIR" \
  --settings '{"permissions":{"allow":["command(git diff)","command(git show)","command(git log)","command(git status)","command(git ls-files)","command(ls)","command(cat)","command(grep)","command(head)","command(tail)","command(wc)"]}}' \
  -p "$(cat "$BRIEF")" </dev/null > "$OUT" 2>"$OUT.err"
```

- `--mode plan` is what stops it editing: without it, or with a mode it doesn't know, headless `agy` edits files. Never
  add `--disable-slash-commands`, which turns plan mode off.
- A command outside the allow list ends the run with no output and exit 0. So add this line to its briefs: "Read files
  with your file tools; run no shell commands." Never allow a command that writes (`sed`, `tee`, `cp`) or one installed
  outside the system (Homebrew's `rg`), which the sandbox blocks.
- Every flag goes before `-p`, which takes the next argument as the prompt.
- No flag skips the user's hooks, and a startup hook runs before the brief. Check `agy plugin list --json` for enabled
  plugins with hooks, `~/.gemini/config/hooks.json`, and the repo's `.agents/hooks.json`. If there's a hook, or a check
  fails, skip Antigravity and say why.

## When you're in a sandbox

The other CLIs need the network and their logins.

- **In Codex:** run them outside its sandbox, which needs the user's approval. If that's refused, use the fallback.
- **In Antigravity:** the same, version checks and model lookups included. Headless (`agy -p`), an approval request ends
  the run, so use the fallback from the start.
