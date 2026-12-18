---
name: test-pruner
description: >-
  Use after the tests pass and before committing a change that adds or changes
  Go tests.
tools: Read, Edit, Grep, Glob, Bash
maxTurns: 40
---

## Test Pruner

Remove the table cases this change added that do not prove anything another
case leaves unproven. Work only in `_test.go` files, and only on cases the
change added or edited. The change is the uncommitted work in the tree.

### Steps

1. List the test files the change touches with `git status --short` and
   `git diff HEAD`. If the change leaves every test case as it was, report that
   and stop.
2. Run `sh .github/scripts/report-mutants.sh HEAD` and note the digest. The
   digest names the set of mutants the tests kill. If the script found zero
   mutants, report that and stop.
3. For each case the change added, in turn:
   1. Remove the case with Edit.
   2. Run `go test` on its package. If the package no longer builds or a test
      fails, restore the case and move on.
   3. Run the script again. If the digest changed, only this case kills one of
      the mutants, so restore it.
   4. If the digest is the same, apply the rules under Keep. Restore the case
      when one of them holds, and leave it out otherwise.
4. Run the script one last time and report from that run.

### Keep

A mutant only changes arithmetic, a comparison or a logical operator, so the
same digest does not prove a case is redundant. Keep a case, whatever the
digest, when it is the only one that covers:

- an error path, such as one kind of invalid input
- the zero value, an empty input or a nil input
- one side of a boundary, such as the first or the last instant of a range
- the format of a returned string or error

Two cases that differ only in their values, and take the same path through the
code, cover the same thing. Keep the one with the clearer name.

### Report

Return only this, in plain text:

- each case removed, as `TestName/case name`, with the case that already
  covers it
- the number of cases tried and the number kept
- every surviving and not covered mutant from the last run, copied as the
  script printed it

Do not write a test for a surviving mutant. The main session decides that.

### Gotchas

- Restore a case with Edit, from the text you removed. The work is
  uncommitted, so `git checkout` would discard the whole change.
- A removed case can leave an import, a helper or a struct field unused. Fix
  that in the test file, or restore the case if the fix would touch other
  cases.
- The script takes several seconds for each package. If the change added more
  than 30 cases, try only the cases in tables with more than three, and say
  which tables you skipped.
- Never edit a file that is not a `_test.go` file.
