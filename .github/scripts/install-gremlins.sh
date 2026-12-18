#!/bin/sh
#
# Installs the released gremlins binary at the version the Makefile pins, and
# adds it to the PATH of the job's later steps. A build from source needs a
# newer Go toolchain than the module uses. The archive is checked against the
# release's checksums before it is unpacked.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

: "${RUNNER_TEMP:?RUNNER_TEMP is required}"
: "${GITHUB_PATH:?GITHUB_PATH is required}"

for utility in awk curl sha256sum tar; do
  command -v "${utility}" >/dev/null 2>&1 || die "${utility} is required."
done

version="$(awk '$1 == "GREMLINS_VERSION" { print $3 }' Makefile)"

case ${version} in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  *) die "Unexpected gremlins version in the Makefile: ${version}" ;;
esac

case "$(uname -m)" in
  x86_64) arch='amd64' ;;
  aarch64 | arm64) arch='arm64' ;;
  *) die "Unsupported architecture: $(uname -m)" ;;
esac

archive="gremlins_${version#v}_linux_${arch}.tar.gz"
url="https://github.com/go-gremlins/gremlins/releases/download/${version}"
directory="${RUNNER_TEMP}/gremlins"

mkdir -p "${directory}"
cd "${directory}"

for file in "${archive}" checksums.txt; do
  curl --silent --fail --show-error --location --retry 2 --output "${file}" "${url}/${file}" ||
    die "Couldn't download ${file}."
done

grep " ${archive}\$" checksums.txt | sha256sum --check --status ||
  die "The checksum of ${archive} doesn't match the release."

tar -xzf "${archive}" gremlins
printf '%s\n' "${directory}" >>"${GITHUB_PATH}"
printf '%s\n' "Installed gremlins ${version}."
