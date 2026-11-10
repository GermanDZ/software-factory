---
judge: tests
verdict: pass
sha: ac46c54130eb4e2d4484e03c0a19be8fa0012e6d
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:348` `TestEvidence` "T-017 AC-1: …" (real binary, real repo; the base holds `c/three_test.go` as `exit 1`, the branch's `exit 0` reads green, so the overlay is proved; `test -f feature` reads `red (fails)`, the helper outside `test_globs` reads `red (does not build)`, and with no `test_build` both read `red (fails or does not build)`) | `--- PASS: TestEvidence/T-017_AC-1:…` ; `ok github.com/GermanDZ/software-factory/cmd/factory 5.870s` |
| AC-2 | `cmd/factory/ship_test.go:389` `TestEvidence` "T-017 AC-2: …" (exact `Passing without the change (green on <merge-base sha7>): AC-1.` line; exit 0 with every head row passing and `AC-1, AC-3` listed) | `--- PASS: TestEvidence/T-017_AC-2:…` |
| AC-3 | `cmd/factory/ship_test.go:424` `TestEvidence` "T-017 AC-3: …" (worktree list, refs, item HEAD, symbolic-ref, index, status equal before and after; `TMPDIR` empty; on a failing run, with an untracked file written in the scratch tree) | `--- PASS: TestEvidence/T-017_AC-3:…` |
| AC-4 | `internal/brief/brief_test.go:470` `TestTestsJudgeBrief` "T-017 AC-4: …" (renders the real step library; `` `factory evidence T-7` ``, `On base` before `Find the test whose declaration names`, the finding rule; `factory evidence $0` in the generated skill) | `--- PASS: TestTestsJudgeBrief/T-017_AC-4:…` ; `ok github.com/GermanDZ/software-factory/internal/brief 0.619s` |

`factory evidence T-017` built from this head, run in this worktree: every row `pass`, every `On base` cell `red (fails or does not build)` at merge base 864ebc9 (the adapter is read from origin/main, which has no `test_build` yet), exit 0; `git worktree list` unchanged, no `factory-base-*` left in `$TMPDIR`, worktree clean. `go test -count=1 ./...` and `go vet ./...` green; `TestTheTestsJudgeCarriesTheReviewersRubric` and `TestSkillsInSync` pass.

Diff checks: D-023 is a new proposed decision, no decision edited; the development, logical and scenario views, design.md and gotchas.md name the column, `test_build` and the scratch tree; the planned T-017 row is removed; the item's `status` is `in-progress`, no more than the tests show; the plan puts every AC-n in a stage, cites file:line, and has `None.` for owner questions.

## Findings

- no findings
