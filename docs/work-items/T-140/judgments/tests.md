---
judge: tests
verdict: pass
sha: bca04eda0718da9095c10f30fb9cdab88c76f211
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/itembase_test.go:15` (TestClaimItemBase, "T-140 AC-1: …") | `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 4.032s`; evidence: pass, on base red (fails) |
| AC-2 | `cmd/factory/gatetest/itembase_test.go:11`, `cmd/factory/prtest/itembase_test.go:12` | `ok …/cmd/factory/gatetest 3.454s`, `ok …/cmd/factory/prtest 3.405s`; evidence: pass, on base red (does not build): on the base no group branch is made, so the fixture's switch to `origin/integration/billing-export` fails, and the gate would merge `origin/main` and `pr` pass `--base main`, so the assertions would fail too |
| AC-3 | `cmd/factory/statustest/itembase_test.go:158` | `ok …/cmd/factory/statustest 4.014s`; evidence: pass, on base red (fails: T-1 reads built, T-2 building against main) |
| AC-4 | `cmd/factory/statustest/itembase_test.go:123` | `ok …/cmd/factory/statustest 4.014s`; evidence: pass, on base red (fails: every item reads ready) |
| AC-5 | `cmd/factory/statustest/itembase_test.go:178` | `ok …/cmd/factory/statustest 4.014s`; evidence: pass, on base red (fails: T-1 reads built offline) |
| smoke | `make smoke` | `smoke: pass` |

Every test runs the real command (`factory claim`, `gate`, `pr`, `status --json`) on a bare origin and a clone. It asserts what git or the command produced: the remote's refs, the item branch's ancestry, the fake `gh`'s logged arguments and the state rows. The one commit since round 1 (bca04ed) adds the commented `item_base` line to both examples and to `steps/inception.md`, with the skill regenerated, and renames the test helpers. `go test ./steps ./tools/process ./internal/adapter ./internal/state ./internal/tools` passes on the head.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: `item_base` has no commented line in `examples/*.yml` and `steps/inception.md` (R-5) (5ae60a6) | fixed in bca04ed: one line in `examples/kaze.factory.yml`, `examples/studiolo.factory.yml` and `steps/inception.md`; `skills/sf-inception/SKILL.md` matches `go test ./steps` |
| Nit: item-base test helpers not named with the file's prefix (R-3) (5ae60a6) | fixed in bca04ed: every helper is `itemBase…` (statustest) or `itemBaseClaimItem` (claimtest) |
| Important: an item edited on the default branch after its group's branch was cut is read from the group branch's older copy (ship-notes, Not checked) | left: no commit since touches `internal/state` or `internal/tools/claim.go` |
| Important: an adapter's `claim` override gets the default base as `{base}` for a group item (ship-notes, Not checked) | left: `internal/tools/registry.go` unchanged since |
| Nit: claim fetches `create_from` as an exact refspec (ship-notes, Not checked) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and verdict currency unchanged; the sub-engine reads the same pathspec against its own base |
| R-2 | held: `steps/inception.md` and its skill change together, and `go test ./steps` passes |
| R-3 | held: the tests sit in claimtest, gatetest, prtest and statustest; helpers are prefixed; each top-level test calls `t.Parallel()` |
| R-4 | held: no new `os.Stdout`, `os.Getenv` or bare `exec.Command` under cli, runner or tools |
| R-5 | held: a row in the logical view's adapter table, a commented line in both examples and inception, no default (off when absent), and `checkItemBase` refuses bad values |
| R-7 | held: the brief takes `Engine.For` and still reads through the engine at a ref; no new part |

D-207 is a new file; no decision was edited.

## Findings

- no findings
