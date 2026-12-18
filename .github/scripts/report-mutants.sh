#!/bin/sh
#
# Runs mutation testing on the Go code that differs from a base ref, and prints
# a short Markdown report. The Test workflow writes the report to the job
# summary, and the test-pruner agent reads it. The digest identifies the set of
# killed mutants, so two runs with the same digest killed the same ones.

set -euf

die() {
  printf '%s\n' "$1" >&2
  exit 1
}

base="${1:-HEAD}"

for utility in gremlins jq cksum; do
  command -v "${utility}" >/dev/null 2>&1 || die "${utility} is required."
done

report="$(mktemp)"
trap 'rm -f "${report}"' EXIT

gremlins unleash --silent --diff "${base}" --output "${report}" >&2 ||
  die 'gremlins could not run. Check that the code builds and the tests pass.'

[ -s "${report}" ] || die 'gremlins did not write a report.'

printf '%s\n\n' '### Mutation Testing'

tested="$(jq -r '.mutants_total - .mutants_skipped' "${report}")"

if [ "${tested}" -eq 0 ]; then
  printf '%s\n' "No mutants in the Go code that differs from \`${base}\`."
  exit 0
fi

digest="$(jq -r '[.files[]?.mutations[]? | select(.status == "KILLED") | .id] | sort | .[]' "${report}" |
  cksum | cut -d ' ' -f 1)"

# gremlins counts the mutants outside the diff as skipped, and sets the source
# lines only on a mutant it ran.
jq -r --arg digest "${digest}" --arg tested "${tested}" '
  "Killed \(.mutants_killed) of \($tested) mutants. " +
  "\(.mutants_lived) survived and \(.mutants_not_covered) had no test reach them. " +
  "Digest \($digest).",
  "",
  (.files[]? | .file_name as $file | .mutations[]? |
    if .status == "LIVED" then
      "- LIVED at `\($file):\(.line)`: `\(.original // "" | gsub("^\\s+|\\s+$"; ""))` became " +
      "`\(.mutated // "" | gsub("^\\s+|\\s+$"; ""))`"
    elif .status == "NOT COVERED" then
      "- NOT COVERED at `\($file):\(.line)` in `\(.function // "unknown")`: \(.type // "mutant")"
    else
      empty
    end)
' "${report}"
