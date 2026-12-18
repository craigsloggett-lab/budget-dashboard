#!/bin/sh
#
# hooks/shell.sh
#
# Lint the shell scripts among the given paths.

set -euf

command -v shellcheck >/dev/null 2>&1 || exit 0

for file in "$@"; do
  shift

  case ${file} in
    *.sh) ;;
    *) continue ;;
  esac

  [ -f "${file}" ] || continue

  set -- "$@" "${file}"
done

[ "$#" -gt 0 ] || exit 0

shellcheck "$@" >&2 || exit 2
