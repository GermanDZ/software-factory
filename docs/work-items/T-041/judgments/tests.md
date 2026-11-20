---
judge: tests
verdict: fail
sha: 28b8ebb7d0027cf2e08b40506614638182c15814
---

## Criteria

`factory evidence T-041` at 28b8ebb: every row `pass` on the head; `On base` (34cfd5f) is red for every row, `does not build` for all but AC-3, whose inbox test fails by its assertion on the base ("the session's own push exited \"0\", want non-zero").

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/locked_test.go:82`, `:96` (`TestASessionHoldsNoCredentials`) | `--- PASS` both; `ok internal/runner 103.603s`; base: does not build |
| AC-2 | `internal/runner/locked_test.go:105` | `--- PASS`; base: does not build |
| AC-3 | `internal/runner/credentials_test.go:126`, `internal/runner/file_test.go:96`, `internal/runner/retro_test.go:114`, `cmd/factory/sessiontest/inbox_test.go:159` | `--- PASS` all; `ok cmd/factory/sessiontest 32.765s`; base: fails (inbox's session push exits 0) |
| AC-4 | `steps/locked_test.go:11` | `--- PASS`; `ok steps 0.222s`; base: does not build |
| AC-5 | `internal/runner/ship_tools_test.go:72` | `--- PASS`; base: does not build |
| AC-6 | `internal/runner/ship_tools_test.go:89` | `--- PASS`; base: does not build |
| AC-7 | `internal/runner/credentials_test.go:315`, `:341`, `:354`, `:368`, `:378`, `:388` | `--- PASS` all six; base: does not build |
| AC-8 | `internal/runner/credentials_test.go:233` | `--- PASS`; base: does not build |
| AC-9 | `internal/runner/credentials_test.go:171`, `:251` | `--- PASS`; base: does not build |
| smoke | `make smoke` | `smoke: pass` (gate.md at the head is from aca967b, before the merge with origin/main; the ship's gate runs it again) |

The only fix commits since 5744777 are the merge with origin/main (ff4b843, its conflict resolutions in the runner, its tests, `steps/ship.md`, the views and gotchas) and c923eab (`docs/architecture/development-view.md`). The runner tests now inject the operator's credentials through `Runner.Environ` instead of `t.Setenv` and run in parallel; the session's environment is still built from `Runner.Environ` (`lockedEnv`, `internal/runner/runner.go:1272`), which `cli.Run` sets to the process's environment (`cmd/factory/internal/cli/cli.go:134`), so AC-1's test still reaches what the binary does. No accepted decision is edited; D-092 to D-097 are added.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| `internal/tools/replies.go:83`: replies posts to any thread id (4ebabd3) | fixed in e8a421a (thread outside the item's own threads refused, tested at `credentials_test.go:341`) |
| `docs/gotchas.md:148`: `--allow-cmd gh` wording (4ebabd3) | fixed in e8a421a |
| Nit: AC-7's test not on a `commented` item (4ebabd3) | left (Not checked, with its reason) |
| Nit: inbox `fileIssue` filing has no test (4ebabd3) | fixed in e8a421a (`cmd/factory/sessiontest/inbox_test.go:159`) |
| Nit: `replies.go:99` `seen` skip has no test (5744777) | left |
| Nit: D-097 §3/§4 say the same thing twice (5744777) | left |
| Not checked: three tests keep a pre-T-041 name | left |
| Not checked: BUG-019's `forge: none` rule gone from the runner brief | left (but see the finding below on the runner's merge) |
| Not checked: branchblob goldens regenerated with this branch's code | left |
| Not checked: AC-6's decision merge has no end-to-end test | left |
| Not checked: AC-1 to AC-7 through `runner.*`, not the binary | left |
| Not checked: AC-3's plan/revise/questions/owner cases by `after:` lists; AC-8's owner-judge PR untested | left |
| Not checked: AC-7 on a claimed bug, not a `commented` item | left |
| Not checked: `replies` under `--offline` with `forge: github` | left |
| Not checked: D-096's known limits (`.git/config`, hooks, files on disk, gate as operator) | left |
| Not checked: `forge: none` merge trusts gate.md by substring | left |
| Not checked: no by-hand run with a real `claude` | left |
| Not checked: `merge` step's session does nothing (D-095) | left |

## Findings

- Important: internal/tools/merge.go:117: under `merge: self` with `forge: github` the runner's `merge` tool merges a green, non-draft, `shipped` item's pull request without reading the item's file, so an item still `status: in-progress` is merged, which is BUG-019's failure (a merged in-progress item reads `ready` on the base and a second ship runs); the merge with origin/main brought BUG-019's rule into the runner's ship brief (`steps/ship.md:101-115`: "don't run factory done … the runner's `pr` still opens the pull request, unmerged"), but `pr` does not draft for it (`internal/tools/pr.go:109`) and only `mergeNoForge` (`merge.go:146`) checks `status: done`, so the brief promises what the tool does not do. Smallest fix: before `gh pr merge`, read `<items_dir>/<ID>.md` at the pushed branch (as `mergeNoForge` does) and say "not done; not merged" unless it reads `status: done`; add a case to `TestTheShipFinishesThroughAfterTools` with a green pull request on an in-progress item and assert no `pr merge` in the fake forge's log; say it in D-095 §3 (a new proposed decision if D-095 is judged).
