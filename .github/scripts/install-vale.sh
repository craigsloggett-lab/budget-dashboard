#!/bin/sh
#
# Installs a pinned Vale release on a Linux x86-64 GitHub Actions runner for the
# Lint workflow. The archive must match its pinned SHA-256 checksum, and the
# binary goes on the PATH of the job's later steps.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${VALE_VERSION:?VALE_VERSION is required}"
: "${VALE_SHA256:?VALE_SHA256 is required}"
: "${RUNNER_TEMP:?RUNNER_TEMP is required}"
: "${GITHUB_PATH:?GITHUB_PATH is required}"

for tool in curl sha256sum tar; do
  command -v "${tool}" >/dev/null 2>&1 || die "${tool} is required."
done

archive_name="vale_${VALE_VERSION}_Linux_64-bit.tar.gz"
archive="${RUNNER_TEMP}/${archive_name}"
bin_dir="${RUNNER_TEMP}/vale"

curl -fsSLo "${archive}" "https://github.com/errata-ai/vale/releases/download/v${VALE_VERSION}/${archive_name}" ||
  die "Couldn't download Vale ${VALE_VERSION}."
printf '%s  %s\n' "${VALE_SHA256}" "${archive}" | sha256sum -c - >/dev/null ||
  die "The Vale ${VALE_VERSION} archive doesn't match VALE_SHA256."

mkdir -p "${bin_dir}"
tar -xzf "${archive}" -C "${bin_dir}" vale || die "Couldn't extract Vale ${VALE_VERSION}."
printf '%s\n' "${bin_dir}" >>"${GITHUB_PATH}"
