---
paths:
  - '**/Makefile'
  - '**/makefile'
  - '**/GNUmakefile'
  - '**/*.mk'
---

<!-- vale Vale.Spelling = NO -->

## Recipe Shell

- Write recipe shell as strictly POSIX sh. Make runs recipes with `/bin/sh`, so
  no bashisms (no `[[ ]]`, no arrays, no `local`, no `set -o pipefail`).
- Use `printf` for all output. Never use `echo`.
