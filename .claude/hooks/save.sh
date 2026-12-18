#!/bin/sh
#
# hooks/save.sh
#
# Formats and lints the files Claude changes in the Assist and Implement
# workflows. Those workflows opt in by setting CLAUDE_LINT_HOOKS. The hook
# passes the files to each handler script, and each handler picks out its own
# file type. A failed check exits with status 2, the "blocking error" status
# that Claude Code feeds back to the model.
#
# With no argument, as a PostToolUse hook, it checks the files changed in the
# working tree. With --start, as a SessionStart hook, it records the commit the
# session began at and the files that were already changed. The action changes
# some itself before Claude starts, and those are never Claude's to fix. With
# --stop, as a Stop hook, it checks every file changed since that commit and
# blocks one time, so Claude fixes what is left before it finishes.

set -euf

[ "${CLAUDE_LINT_HOOKS:-}" = 'true' ] || exit 0

command -v jq >/dev/null 2>&1 || exit 0

# Prints the files that differ from the given commit, and the untracked ones.
changed_since() {
  {
    git diff --name-only -z "$1"
    git ls-files -z -o --exclude-standard
  } | tr '\0' '\n'
}

mode="${1:-}"
input="$(cat)"

cd "$(printf '%s\n' "${input}" | jq -r .cwd)"
root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
cd "${root}"

session="$(printf '%s\n' "${input}" | jq -r '.session_id // "unknown"')"
state="${RUNNER_TEMP:-${TMPDIR:-/tmp}}/claude-hook-${session}"

base='HEAD'

case ${mode} in
  --start)
    # SessionStart fires again after a compaction, so only the first run counts.
    if [ ! -s "${state}.commit" ]; then
      git rev-parse HEAD >"${state}.commit"
      changed_since HEAD >"${state}.ignored"
    fi
    exit 0
    ;;
  --stop)
    [ "$(printf '%s\n' "${input}" | jq -r '.stop_hook_active // false')" = 'false' ] || exit 0
    [ ! -s "${state}.commit" ] || base="$(cat "${state}.commit")"
    ;;
esac

ignored="${state}.ignored"
[ -s "${ignored}" ] || ignored='/dev/null'

changed="$(changed_since "${base}" | grep -vxFf "${ignored}" || :)"

[ -n "${changed}" ] || exit 0

status=0
for type in \
  go \
  shell \
  yaml; do
  printf '%s\n' "${changed}" | tr '\n' '\0' | xargs -0 "${0%/*}/${type}.sh" || status=2
done

if [ "${mode}" = '--stop' ]; then
  uncommitted="$(changed_since HEAD | grep -vxFf "${ignored}" || :)"

  if [ -n "${uncommitted}" ]; then
    printf '%s\n' 'These files have uncommitted changes. Commit and push them before you finish.' >&2
    printf '%s\n' "${uncommitted}" >&2
    status=2
  fi
fi

exit "${status}"
