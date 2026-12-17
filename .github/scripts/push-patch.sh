#!/bin/sh
#
# Applies a patch from the Format or Generate workflow to the pull request's
# head branch and pushes it as one commit. The patch was made against
# HEAD_SHA, so the script pushes only while the branch is still at that commit.
# A newer commit has its own run.

set -euf

: "${PATCH:?PATCH is required}"
: "${MESSAGE:?MESSAGE is required}"
: "${HEAD_REF:?HEAD_REF is required}"
: "${HEAD_SHA:?HEAD_SHA is required}"
: "${BOT_NAME:?BOT_NAME is required}"
: "${BOT_EMAIL:?BOT_EMAIL is required}"

remote_sha="$(git ls-remote origin "refs/heads/${HEAD_REF}" | cut -f1)"

[ "${remote_sha}" = "${HEAD_SHA}" ] || {
  printf '%s\n' "${HEAD_REF} has moved past ${HEAD_SHA}. Nothing pushed."
  exit 0
}

git apply --index "${PATCH}"
git -c "user.name=${BOT_NAME}" -c "user.email=${BOT_EMAIL}" commit --message "${MESSAGE}"
git push origin "HEAD:refs/heads/${HEAD_REF}"
