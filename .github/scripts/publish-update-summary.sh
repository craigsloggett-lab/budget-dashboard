#!/bin/sh
#
# Writes the update the Update workflow found to the job's step summary. The
# summary names the tool, its latest version, and the files that pin it.

set -euf

: "${TOOL:?TOOL is required}"
: "${VERSION:?VERSION is required}"
: "${FILES:?FILES is required}"
: "${GITHUB_STEP_SUMMARY:?GITHUB_STEP_SUMMARY is required}"

# shellcheck disable=SC2016 # The backticks are literal Markdown code spans.
{
  printf '%s\n\n' '### Updates Available'
  printf '`%s` can be updated to `%s` in:\n\n' "${TOOL}" "${VERSION}"
  printf '%s\n\n' "${FILES}"
} >>"${GITHUB_STEP_SUMMARY}"
