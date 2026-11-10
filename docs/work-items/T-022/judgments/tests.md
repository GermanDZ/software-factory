---
judge: tests
verdict: fail
sha: 19447e9a2a5de7b1a697801ba724c72611996078
---

## Criteria

`factory evidence T-022` at 19447e9 printed no `On base` column, only the result at the head. Read against the base's code instead: every assertion below checks something the base does not produce: no `gate.log`, no `tree`/`host`/`log_sha256`/`signed` fields, no `gh api` status call, and `check.yml` triggers on `push` and `pull_request`. So each test would fail on the base, and none passes without the change.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:609` `TestPR/T-022 AC-1: …` (real binary, fake gh; asserts statuses/<origin's head>, success/failure/pending with reason, sha7, target_url at the head, second run on the new head) | `ok  github.com/GermanDZ/software-factory/cmd/factory 29.714s` (all four subtests PASS) |
| AC-2 | `cmd/factory/ship_test.go:153` `TestGate/T-022 AC-2: …` (sha256 of `git show` bytes vs `log_sha256`, tree vs `git rev-parse <sha>^{tree}`, host vs the test's own `uname -srm`) | `ok  github.com/GermanDZ/software-factory/cmd/factory 29.714s` (PASS) |
| AC-3 | `cmd/factory/ship_test.go:211` `TestGate/T-022 AC-3: with SSH signing configured …` (throwaway ed25519 key, `git verify-commit` with allowed_signers, `signed: yes`); `cmd/factory/ship_test.go:247` `TestGate/T-022 AC-3: without signing …` (`signed: no`, no `gpgsig`, gate ran) | `ok  github.com/GermanDZ/software-factory/cmd/factory 29.714s` (both PASS, neither skipped) |
| AC-4 | `tools/process/process_test.go:43` `TestProcessDoc/T-022 AC-4: …` (yaml-parses `on:` of the real check.yml; §5 and §9 of the real process.md) | `ok  github.com/GermanDZ/software-factory/tools/process 0.129s` (PASS) |

## Findings

- docs/decisions/D-004.md:14: the accepted D-004 §2 still says "CI runs `make check` on every push and pull request", but this branch makes check.yml run only on `workflow_dispatch`, and D-022 (docs/decisions/D-022.md:32) says "Supersedes: nothing". An accepted decision is changed without one superseding it. Smallest fix: have D-022's Supersedes line name D-004 §2's CI sentence, replaced by D-022 §1. D-004 itself stays unedited.
