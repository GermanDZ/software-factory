---
judge: tests
verdict: pass
sha: 3108a91045eb9611c247628404d66d630475d10b
---

## Criteria

Every row is from `factory evidence T-041` at 3108a91 (`go test -count=1 {packages}`). Every one is red on the base at 34cfd5f. Most of those reds read `does not build`, because the test calls code the branch adds (`credentialVars`, `tools.Reply`, `steps.Ctx.Runner`). Each assertion checks behaviour the base lacks, so it would fail there too: the base passes `--allowedTools Bash(gh…)`, the session's own push succeeds, and the base has no `push`, `open-pr`, `replies` or `merge` tool. The base's inbox case is a failed assertion: "the session's own push exited 0".

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/locked_test.go:82`, `:96` | pass; On base red (does not build) |
| AC-2 | `internal/runner/locked_test.go:105` | pass; On base red (does not build) |
| AC-3 | `cmd/factory/sessiontest/inbox_test.go:159`, `internal/runner/credentials_test.go:126`, `internal/runner/file_test.go:96`, `internal/runner/retro_test.go:114` | pass; On base red (fails) |
| AC-8 | `internal/runner/credentials_test.go:233` | pass; On base red (does not build) |
| AC-9 | `internal/runner/credentials_test.go:171`, `:251` | pass; On base red (does not build) |
| AC-4 | `steps/locked_test.go:11` | pass; On base red (does not build) |
| AC-5 | `internal/runner/ship_tools_test.go:80` | pass; On base red (does not build) |
| AC-6 | `internal/runner/ship_tools_test.go:97`, `:108` | pass; On base red (does not build). `:108` is new and fails when `internal/tools/merge.go` is reverted to 4227da7^ (`pr merge 7 --merge` in the fake forge's log). The fake answers non-draft, `MERGEABLE` and `factory/gate` `success`, so the only reason it declines is the `status: done` read |
| AC-7 | `internal/runner/credentials_test.go:315`, `:341`, `:354`, `:368`, `:378`, `:388` | pass; On base red (does not build) |
| smoke | `make smoke` | `smoke: pass` (also gate.md's `## Smoke` at aca967b: pass) |

`go test -count=1 ./internal/runner ./internal/tools ./steps`: ok, ok, ok.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| internal/tools/replies.go:83: replies posts to any thread id, untested partial failure and symlink (4ebabd3) | fixed before round 2 (passed at 5744777) |
| docs/gotchas.md:148: `--allow-cmd gh` wording (4ebabd3) | fixed before round 2; gotchas now say the flag passes `gh` only to adopt's session |
| internal/tools/merge.go:117: merge merges an in-progress item under `forge: github` (28b8ebb) | fixed in 4227da7: `pushedDone` is read before `gh pr view` (`merge.go:66-71`), D-107 (accepted), test `ship_tools_test.go:108` |
| Not checked: three tests keep a pre-T-041 name (ship-notes) | left |
| Not checked: BUG-019's `forge: none` ship rule gone from the runner brief | left |
| Not checked: branchblob goldens regenerated with branch code | left |
| Not checked: AC-6's decision merge has no end-to-end test | left (merge.go changed in 4227da7, but only in the item path, behind `!decision`; the decision path is as it was) |
| Not checked: AC-1 to AC-7 tested through runner functions, not the binary | left |
| Not checked: AC-3's plan, revise-item, questions and owner judge cases checked by `after:` lists; AC-8's owner judge pull request untested end to end | left |
| Not checked: AC-7's build is not run on a `commented` item | left |
| Not checked: `replies` fails under `--offline` with `forge: github` | left |
| Not checked: known limits in D-096 | left |
| Not checked: `forge: none` merge trusts `gate.md` by substring | left (4227da7 moved the done read into `pushedDone` and did not change the gate read) |
| Not checked: no by-hand run with a real `claude` | left |
| Not checked: `merge` step's session does nothing | left |
| Not checked: replies.go:99 `seen` untested | left (file unchanged since) |
| Not checked: D-097 §3/§4 say the same thing twice | left (file unchanged since) |

## Findings

- Nit: docs/decisions/D-095.md:24: D-107 supersedes D-095 §3 in part, but D-095 has no "Superseded in part by: D-107" line, which D-082 and D-065 carry for their partial supersedes; append that line.
