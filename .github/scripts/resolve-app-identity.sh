#!/bin/sh
#
# Resolves the commit identity of the GitHub App the workflows act as. The
# name and email are the ones GitHub attributes to the app's bot user, so the
# commits a workflow pushes link to the app. They go to the step's outputs.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${APP_SLUG:?APP_SLUG is required}"
: "${GH_TOKEN:?GH_TOKEN is required}"
: "${GITHUB_OUTPUT:?GITHUB_OUTPUT is required}"

command -v gh >/dev/null 2>&1 || die 'gh is required.'

name="${APP_SLUG}[bot]"
id="$(gh api "/users/${name}" --jq .id)" ||
  die "Couldn't look up the user ID of ${name}."

case ${id} in
  '' | *[!0-9]*) die "Unexpected user ID for ${name}: ${id}" ;;
esac

{
  printf 'id=%s\n' "${id}"
  printf 'name=%s\n' "${name}"
  printf 'email=%s+%s@users.noreply.github.com\n' "${id}" "${name}"
} >>"${GITHUB_OUTPUT}"
