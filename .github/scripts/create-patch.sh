#!/bin/sh
#
# Writes the changes a formatter or generator made to the working tree as a
# patch, for the Format and Generate workflows. A later job applies and pushes
# it, so the job that runs project code never holds a token that can push.
# Workflow files are left out, because the app can't push changes to them.

set -euf

: "${PATCH:?PATCH is required}"
: "${GITHUB_OUTPUT:?GITHUB_OUTPUT is required}"

git add --all
git diff --cached --binary -- . ':(exclude).github/workflows' >"${PATCH}"

if [ -s "${PATCH}" ]; then
  git diff --cached --stat -- . ':(exclude).github/workflows'
  printf 'changed=true\n' >>"${GITHUB_OUTPUT}"
else
  printf 'changed=false\n' >>"${GITHUB_OUTPUT}"
fi
