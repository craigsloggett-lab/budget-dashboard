#!/bin/sh
#
# Resolves the latest released version of a tool for the Update workflow. The
# version comes from a JSON endpoint through a `jq` filter and goes to the step's
# outputs, where the later steps read it to bump the pinned version.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${TOOL:?TOOL is required}"
: "${ENDPOINT:?ENDPOINT is required}"
: "${JQ_FILTER:?JQ_FILTER is required}"
: "${GITHUB_OUTPUT:?GITHUB_OUTPUT is required}"

for tool in curl jq; do
  command -v "${tool}" >/dev/null 2>&1 || die "${tool} is required."
done

response="$(curl --silent --fail --show-error --retry 2 "${ENDPOINT}")" ||
  die "Couldn't fetch the latest ${TOOL} version."
version="$(printf '%s\n' "${response}" | jq -r "${JQ_FILTER} // empty")" ||
  die "Couldn't read the ${TOOL} version from the response."

[ -n "${version}" ] || die "The response has no ${TOOL} version."

case ${version} in
  *[!0-9A-Za-z._-]*) die "Unexpected version format for ${TOOL}: ${version}" ;;
esac

printf 'version=%s\n' "${version}" >>"${GITHUB_OUTPUT}"
