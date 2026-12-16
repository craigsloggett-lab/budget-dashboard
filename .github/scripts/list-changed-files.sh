#!/bin/sh
#
# Lists the files the Update workflow's bump steps changed, as a Markdown list
# in the step's outputs. An empty list tells the later steps the pinned version
# is already current.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${GITHUB_OUTPUT:?GITHUB_OUTPUT is required}"

command -v git >/dev/null 2>&1 || die "git is required."

changed="$(git diff --name-only)" || die "Couldn't list the changed files."

{
  printf 'files<<EOF\n'
  # shellcheck disable=SC2016 # The backticks are literal Markdown code spans.
  [ -z "${changed}" ] || printf '%s\n' "${changed}" | sed 's/.*/- `&`/'
  printf 'EOF\n'
} >>"${GITHUB_OUTPUT}"
