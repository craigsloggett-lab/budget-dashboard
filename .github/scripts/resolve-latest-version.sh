#!/bin/sh
#
# Resolves the latest released version of a tool for the Update workflow. The
# version is the Version field of a JSON endpoint, such as the Go module proxy's
# latest-version response. It goes to the step's outputs, where the later steps
# read it to bump the pinned version.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${TOOL:?TOOL is required}"
: "${ENDPOINT:?ENDPOINT is required}"
: "${GITHUB_OUTPUT:?GITHUB_OUTPUT is required}"

for utility in curl jq; do
  command -v "${utility}" >/dev/null 2>&1 || die "${utility} is required."
done

response="$(curl --silent --fail --show-error --retry 2 "${ENDPOINT}")" ||
  die "Couldn't fetch the latest ${TOOL} version."
version="$(printf '%s\n' "${response}" | jq -r '.Version // empty')" ||
  die "Couldn't read the ${TOOL} version from the response."

[ -n "${version}" ] || die "The response has no ${TOOL} version."

case ${version} in
  *[!0-9A-Za-z._-]*) die "Unexpected version format for ${TOOL}: ${version}" ;;
esac

printf 'version=%s\n' "${version}" >>"${GITHUB_OUTPUT}"
