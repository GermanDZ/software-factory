---
judge: tests
verdict: pass
sha: d35e9fc67ab8c317212cc904270cb43d42fa9d17
---

## Criteria

`factory evidence T-022` at d35e9fc printed no `On base` column, only the result at the head. Read against the base's code instead, every assertion checks something the base does not produce: no `gate.log`, no `tree`/`host`/`log`/`log_sha256`/`signed` fields, no `gh api` status call, and `check.yml` triggering on `push` and `pull_request`. So each test fails on the base, and none passes without the change. Each runs the real binary (AC-1 to AC-3, with a fake `gh` first on `PATH` and a throwaway ed25519 key) or reads the real check.yml and process.md (AC-4). `cmd/factory`'s `TestMain` isolates the global git config, so the unsigned case cannot read `yes` on a machine that signs.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:609` `TestPR/T-022 AC-1: …` (statuses/<origin's head>; success, failure, pending with "no gate record" and "stale"; command and sha7 in the description; target_url to gate.md at the head; a second run posts success on the new head) | `ok  	github.com/GermanDZ/software-factory/cmd/factory	137.845s` |
| AC-2 | `cmd/factory/ship_test.go:153` `TestGate/T-022 AC-2: …` (full 40 lines in gate.log at the branch; sha256 of `git show` bytes equals `log_sha256`; tree equals `git rev-parse <sha>^{tree}`; host equals the test's own `uname -srm`) | `ok  	github.com/GermanDZ/software-factory/cmd/factory	137.845s` |
| AC-3 | `cmd/factory/ship_test.go:211` `TestGate/T-022 AC-3: with SSH signing configured …` (`git verify-commit` with allowed_signers exits 0, `signed: yes`); `cmd/factory/ship_test.go:247` `TestGate/T-022 AC-3: without signing …` (gate ran, recorded, `signed: no`, no `gpgsig`) | `ok  	github.com/GermanDZ/software-factory/cmd/factory	137.845s` |
| AC-4 | `tools/process/process_test.go:43` `TestProcessDoc/T-022 AC-4: …` (yaml-parses `on:` of the real check.yml to only `workflow_dispatch`; §5 and §9 of the real process.md name `factory/gate`, `factory pr`, `factory gate`) | `ok  	github.com/GermanDZ/software-factory/tools/process	1.975s` |

The previous verdict's finding (D-004 §2's CI sentence changed without a superseding decision) is answered: D-022's Supersedes line now names it, and D-004 is unedited. D-022 is appended to (points 5 to 9), still proposed. process.md §5 and §9, gotchas, and the architecture views are updated; no doc outside the decisions still says CI runs on every push and pull request. The item's status is `in-progress`, no more than the tests show.

## Findings

- no findings
