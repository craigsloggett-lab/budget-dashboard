---
paths:
  - '**/*.sh'
---

<!-- vale Vale.Spelling = NO -->

## POSIX Compliance

- Start every script with `#!/bin/sh`. Never use `#!/bin/bash` or
  `#!/usr/bin/env bash`.
- Do not use bashisms such as `[[ ]]`, `local`, arrays, `source` (use `.`), or
  `set -o pipefail`.
- Use `[ ... ]` for tests. Never use `test`.
- Loop with `while :`. Never use `while true`, because `true` is not a
  guaranteed builtin.
- Use `$(( ))` for arithmetic. Never use `expr`.
- Use `printf` for all output. Never use `echo`.
- Single-quote `printf` format strings and pass expansions as `%s` with separate
  double-quoted arguments: `printf '%s\n' "message: ${var}"`.
- Pass values into embedded programs (`sed`, `awk`, `jq`) as data. Never splice
  them into program text.
- `sed` is fine for static patterns. Escape the value first if the replacement
  is dynamic.

## Quoting and Variable Expansion

- Brace and quote every variable expansion as `"${var}"`. Positional parameters
  are the exception and use bare double quotes (`"$1"`, `"$@"`, `"$#"`). Never
  write `"${1}"`.
- Quote all command substitutions: `"$(command)"`.
- Pass arguments through with `"$@"`. Never use `$*`.
- Use `read -r`.

## Error Handling

- Set strict mode at the top of the file, before any function definitions:
  `set -euf`.
- Use `${var:?error message}` for required arguments.
- Check command availability with `command -v <cmd> >/dev/null 2>&1` before use.
- Validate inputs early.
- On failure, exit non-zero with a clear message to stderr.
- Set `trap cleanup EXIT INT TERM HUP` when creating temporary resources.
- Traps don't inherit into subshells, so set them in the scope that owns the
  resource.
- Handle a single-statement failure with `cmd || die "msg"`.
- Wrap a multi-statement failure in `if ! cmd; then ... fi`, and avoid the
  `{ }` block form.
- Check one condition per statement and fail immediately with a specific
  message.
- Don't collect errors to report at the end and don't nest checks.
- Use `cond || die "msg"` for single conditions and
  `if cond1 && cond2; then die "msg"; fi` for compound ones. Avoid
  `cond1 && cond2 && die "msg"`.
- Run a sequence of tools as `tool "$@" || exit 2` (or `|| die "msg"`) so a
  formatter failure stops the linters that would repeat it.
- Inside a loop, end each per-file or per-directory linter run in `|| exit 2`,
  like any other tool run.
- Collect a status (`status=0`, `|| status=2`, `exit "${status}"`) only in a
  dispatcher that runs separate handlers, so one handler's failure doesn't skip
  the formatting the others do.
- Functions `return` a status so the caller decides what to do. That keeps them
  composable (`func || ...`) and sourceable by tests.
- Only the top-level flow and `die()` use `exit`. Reserve it for aborting the
  whole script.

## Linting

- Run all scripts through `shellcheck -x`.

## Debugging

- Use `:` with arguments as a silent trace marker: the line prints its
  expansion only under `set -x` (`+ : HOME is /home/user`).

## Temporary Files

- Use `mktemp` for files and `mktemp -d` for session-scoped directories. Respect
  `$TMPDIR`. Never hard-code `/tmp`.
- Write atomically: `mktemp` a staging file in the target's directory, then `mv`
  into place.
- Don't give staging files predictable `.new`/`.tmp`/`.bak` suffixes.
- Register cleanup via `trap` immediately after `mktemp`, before any failure
  path can leak the resource.
- Set one trap covering all cleanup near the top of `main()` (or top-level for
  scripts without `main`). A second `trap` for the same signal silently
  disables the first.
- Mark session variables `readonly` so nothing can reassign the path the trap
  will `rm -rf`.

## Prelude

- The prelude runs after `set -euf` and before function definitions.
- Assert required inputs with the `:` no-op (validate, don't bind):
  `: "${INPUT_FILE:?file input is required}"`.
- The prelude also holds default assignments (`${VAR:=}`) and tool checks
  (`command -v`).
- Place each validation in the scope that assigns its variable, after the
  assignment, because a check on an unset variable aborts under `set -u`.
- With a `main()`, bind working variables there.
- Without a `main()`, combine assert and bind:
  `file="${INPUT_FILE:?file input is required}"`.
- Add a `check_requirements` function called from `main()` when the script
  supports `--help`, parses arguments before deciding what to do, or when tests
  might source it.

## Script Structure

- Wrap the script body in `main()` and call `main "$@"` as the last line. Small
  single-purpose scripts (hooks, one-shot utilities) may omit `main()` and run
  linearly.
- Define helper functions above `main()`.
- Each logical step gets its own function.
- Open the script with a comment explaining what it does and why it exists or
  where it sits in a larger flow. The "how" belongs in inline comments or is
  self-evident from the code.
- Scope function-local variables with a subshell body `func() ( ... )` rather
  than `_`-prefixed names. Use a plain `{ ... }` body when the function must set
  a variable for the caller to read.
  - `return` propagates function status correctly from subshell-body functions
    in both `/bin/sh` and `dash`.
- Return via exit status (and optionally stdout). Never mutate caller variables
  to return a value.
- State set once in `main()` may be global. Don't use globals as a return
  channel from helpers.
- Transformation helpers take inputs as positional arguments, assigned to named
  locals at the top (`file="${1:?file is required}"`).
- Environment-assertion helpers (validating env-var inputs, checking installed
  tools, writing to fixed destinations) read globals directly.
- Keep positional argument lists to three or fewer.
- Iterate over positional arguments with `for x in "$@"; do`. Never
  `for x in $@` (word-splits) or `utilities="$@"; for x in ${utilities}` (loses
  argument boundaries).
- Prefer `case` over chained `if`/`elif` for fixed alternatives.
- Bind a non-obvious pattern (a regex, glob, or format string) to a
  descriptively named variable so the name documents what it matches, rather
  than inlining the literal in a condition. A lone simple literal may stay
  inline.

## Example Files

- In committed example files users copy and fill in (e.g.
  `environment.example.sh`), assign environment variables directly with
  placeholder values. Never invoke user-specific tooling (`pass`, credential
  helpers, `eval "$(tool ...)"`).
- When a tool would export variables on the user's behalf (e.g.
  `eval "$(doormat aws export ...)"`), list those variables with placeholders
  instead of calling the tool.

## Formatting

- Format with `shfmt -i 2 -ci -s` (2-space indent, indented case bodies,
  simplify).
- Keep functions short and focused: prefer scripts under ~100 lines and
  functions under ~50 lines.
- Name functions and variables in `snake_case`.
- Split embedded program text (`awk`, `jq`, `sed`, SQLite, `python -c`,
  heredocs) across lines when it exceeds one short line. Open the quote on the
  command line, indent the body two spaces, and close the quote on its own line
  dedented to the command with any remaining arguments and redirects there.
  One-liners stay one line.

## Gotchas

- In `mikefarah/yq` (v4), `select(.uses | test(...))` works without a `// ""`
  guard, since `test()` on null returns false.
