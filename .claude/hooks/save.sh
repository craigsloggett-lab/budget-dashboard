#!/bin/sh
#
# hooks/save.sh
#
# Formats and lints the files Claude changes in the Assist and Implement
# workflows. Those workflows opt in by setting CLAUDE_LINT_HOOKS. The hook
# passes the files to each handler script, and each handler picks out its own
# file type.
# A failed check exits with status 2, the "blocking error" status that Claude
# Code feeds back to the model.
#
# With no argument, as a PostToolUse hook, it checks the files changed in the
# working tree. With --start, as a SessionStart hook, it records the commit the
# session began at. With --stop, as a Stop hook, it checks every file changed
# since that commit and blocks once, so Claude fixes what is left before it
# finishes.

set -euf

[ "${CLAUDE_LINT_HOOKS:-}" = 'true' ] || exit 0

command -v jq >/dev/null 2>&1 || exit 0

mode="${1:-}"
input="$(cat)"

cd "$(printf '%s\n' "${input}" | jq -r .cwd)"
root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
cd "${root}"

session="$(printf '%s\n' "${input}" | jq -r '.session_id // "unknown"')"
start_file="${RUNNER_TEMP:-${TMPDIR:-/tmp}}/claude-hook-start-${session}"

base='HEAD'

case ${mode} in
  --start)
    git rev-parse HEAD >"${start_file}"
    exit 0
    ;;
  --stop)
    [ "$(printf '%s\n' "${input}" | jq -r '.stop_hook_active // false')" = 'false' ] || exit 0
    [ ! -s "${start_file}" ] || base="$(cat "${start_file}")"
    ;;
esac

changed="$({
  git diff --name-only -z "${base}"
  git ls-files -z -o --exclude-standard
} | tr '\0' '\n')"

[ -n "${changed}" ] || exit 0

status=0
for type in \
  go \
  shell \
  yaml; do
  printf '%s\n' "${changed}" | tr '\n' '\0' | xargs -0 "${0%/*}/${type}.sh" || status=2
done

if [ "${mode}" = '--stop' ] && [ -n "$(git status --porcelain)" ]; then
  printf '%s\n' 'The working tree has uncommitted changes. Commit and push them before you finish.' >&2
  git status --short >&2
  status=2
fi

exit "${status}"
