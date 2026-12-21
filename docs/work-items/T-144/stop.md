---
kind: spec-mismatch
sha: ff46621555bae00798f49150b8085e397514b09f
---

# T-144 build stopped: AC-1's ceiling of 86,500 is out of reach within the item's scope

Built and committed on the branch, each green: AC-4 (the shared binary, `internal/testbin`, D-243), AC-2 (`tools/process` at 4,755 to 4,806 files, `packageBounds`, D-244), AC-3 (borrowed objects, D-245), and the plan's lever D-F (`pack.writeReverseIndex=false`, D-246). `make test` passes but for `TestAcceptanceT144Bound` (AC-1).

| make test-churn at the defaults, 2026-12-21 | total |
|---|---|
| plan's start (origin/main 48e51b11) | 173,053 |
| after stages 1 to 3 | 148,501 |
| after D-246 | 141,248 |

- After stages 1 to 3 and D-246, `make test-churn` at the defaults reads 141,248 files (one run, `TMPDIR` on the scratch volume); AC-1's ceiling (`tools/churn/acceptance_t144_test.go:42`, `t144Check`, 86,500) needs 54,700 more, 39% of what is left.
- What is left is spread over every writing package: `internal/runner` 32,055, `cmd/factory/prtest` 13,576, `internal/state` 12,748, `statustest` 12,663, `mergetest` 12,415, `claimtest` 9,699, `gatetest` 5,225, `sessiontest` 4,844; the plan's Facts show it is the tests' own commits, pushes, refs and worktrees and the binary's gate records (`internal/runner`: loose objects 7,337, packs 5,600, worktree admin 2,125), not fixture objects, which AC-3 already borrows.
- The plan's Stage 4 (setup helpers turned into `gitfixture.Built` keys) cannot reach them: `gitfixture.Copy`'s base is one empty commit (`internal/gitfixture/gitfixture.go`, `build`), so a borrowed setup saves only each test's few setup commits, while the item's Scope keeps what the engine does on a real repository and what each test asserts out of reach.
- The plan leaves `tools/bench` 9,281, `tools/judgeeval` 6,428, `tools/replay` 4,997 and `tools/stage` 4,478 alone (whole stamped runs, `make stage`): 25,184 files the ceiling must absorb, leaving the writing packages to lose more than half of theirs.
- Why stopped: the plan's Stage 4 stop rule ("the build ends with a build stop … never raises AC-1's ceiling"), and AC-1 forbids a bound above 86,500 whatever a decision says; the build cannot make `TestAcceptanceT144Bound` green without either.
- Recommended rewrite: AC-1's ceiling becomes the figure stages 1 to 3 reach, measured three times at the defaults (about 142,000 to 149,000, so a bound near 150,000), recorded by a decision superseding D-236 that names what stays; the acceptance test's `t144Ceiling` follows. Reaching a tenth moves to a new item with a per-package target for `internal/runner`, `internal/state` and the six command-test packages, each measured alone.
