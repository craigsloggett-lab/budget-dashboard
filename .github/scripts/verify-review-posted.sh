#!/bin/sh
#
# Fails the Review workflow when Claude finished without posting its summary
# comment. Claude can end a run early and still report success, so the
# workflow checks the pull request for a summary from the app since the run
# began. Assist and Implement comment as the same app, so the script matches
# the heading the review prompt asks for.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${GH_TOKEN:?GH_TOKEN is required}"
: "${REPOSITORY:?REPOSITORY is required}"
: "${PR_NUMBER:?PR_NUMBER is required}"
: "${APP_SLUG:?APP_SLUG is required}"
: "${SINCE:?SINCE is required}"

for utility in gh jq; do
  command -v "${utility}" >/dev/null 2>&1 || die "${utility} is required."
done

comments="$(gh api --method GET "repos/${REPOSITORY}/issues/${PR_NUMBER}/comments" \
  --field "since=${SINCE}" --field per_page=100)" ||
  die "Couldn't list the comments on pull request ${PR_NUMBER}."

count="$(printf '%s\n' "${comments}" |
  jq --arg login "${APP_SLUG}[bot]" --arg since "${SINCE}" \
    '[.[] | select(.user.login == $login and .created_at >= $since and
      ((.body // "") | startswith("## Code review")))] | length')" ||
  die "Couldn't read the comments on pull request ${PR_NUMBER}."

[ "${count}" -gt 0 ] || die "Claude finished without posting a review summary."

printf '%s\n' "Found ${count} review summary comment(s) from ${APP_SLUG}[bot]."
