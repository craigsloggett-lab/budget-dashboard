#!/bin/sh
#
# Writes the update the Update workflow found to the job's step summary. The
# summary names the tool, its latest version, and the files the bump steps
# changed. The bump-version action lists those files in a job-scoped file.

set -euf

: "${TOOL:?TOOL is required}"
: "${VERSION:?VERSION is required}"
: "${RUNNER_TEMP:?RUNNER_TEMP is required}"
: "${GITHUB_STEP_SUMMARY:?GITHUB_STEP_SUMMARY is required}"

changed_files="${RUNNER_TEMP}/changed-files.md"

[ -s "${changed_files}" ] || {
  printf '%s\n' "${changed_files} doesn't list any changed files." >&2
  exit 1
}

# shellcheck disable=SC2016 # The backticks are literal Markdown code spans.
{
  printf '%s\n\n' '### Updates Available'
  printf '`%s` can be updated to `%s` in:\n\n' "${TOOL}" "${VERSION}"
  cat "${changed_files}"
  printf '\n'
} >>"${GITHUB_STEP_SUMMARY}"
