---
judge: tests
verdict: fail
sha: 5ae60a62d8321efa503b0c6a6bc4d1cb31ff410c
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/claimtest/itembase_test.go:16` (TestClaimItemBase, "T-140 AC-1: …") | `ok github.com/GermanDZ/software-factory/cmd/factory/claimtest 5.224s`; evidence: pass, on base red (fails) |
| AC-2 | `cmd/factory/gatetest/itembase_test.go:11`, `cmd/factory/prtest/itembase_test.go:12` | `ok …/cmd/factory/gatetest 4.085s`, `ok …/cmd/factory/prtest 3.847s`; evidence: pass, on base red (does not build): on the base no group branch is made, so `GroupCommit`'s switch to `origin/integration/billing-export` fails, and the gate would merge `origin/main` (onMain an ancestor); the assertions would fail too |
| AC-3 | `cmd/factory/statustest/itembase_test.go:158` | `ok …/cmd/factory/statustest 5.223s`; evidence: pass, on base red (fails: T-1 reads built, T-2 building against main) |
| AC-4 | `cmd/factory/statustest/itembase_test.go:123` | `ok …/cmd/factory/statustest 5.223s`; evidence: pass, on base red (fails: every item reads ready) |
| AC-5 | `cmd/factory/statustest/itembase_test.go:178` | `ok …/cmd/factory/statustest 5.223s`; evidence: pass, on base red (fails: T-1 reads built offline) |
| smoke | `make smoke` | `smoke: pass` |

Each test runs the real command (`factory claim`, `gate`, `pr`, `status --json`) on a bare origin and a clone, and asserts what git or the command produced: the remote's refs by `ls-remote`, the item branch's ancestry, the fake `gh`'s logged arguments, the state rows. AC-3's T-2 row proves work is counted against the group's branch (search's own code would be work against main); AC-3's no-field row is compared byte for byte with the same repository under a `--config` with no `item_base`. `go test ./tools/process ./steps ./internal/...` passes on the head.

## Earlier findings

No earlier tests verdict on this branch. The lines `ship-notes.md` left under Not checked (written in ad1231c, the code review's fix; the one commit since, 5ae60a6, touches only `docs/decisions/`):

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: an item edited on the default branch after its group's branch was cut is read from the group branch's older copy (ad1231c) | left |
| Important: an adapter that overrides `claim` in `tools:` gets the default base as `{base}` for a group item (ad1231c) | left |
| Nit: claim fetches `item_base.create_from` as an exact refspec, so a `create_from` the remote lacks fails the claim's fetch (ad1231c) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged; a sub-engine counts work with the same diff against its own base |
| R-3 | not held: helpers named outside the file's prefix (finding below) |
| R-4 | held: `claim.go` prints on `env.Stdout` and runs git through `git()`; `registry.go` and `runner.go` add no process-wide read |
| R-5 | not held: no commented `item_base` line in `examples/*.yml` nor `steps/inception.md` (finding below); the logical view's row and the nil-is-off reason are there |
| R-7 | held: `brief.Build` reads the item at `a.Home` through `e.Show`, from git; no new part |

## Findings

- Important: examples/kaze.factory.yml, examples/studiolo.factory.yml, steps/inception.md: review rule R-5 asks every new `adapter.Adapter` field for a commented line in `examples/*.yml` and `steps/inception.md`, and `item_base` has none (the plan left them untouched because neither repository groups items, but the line is commented precisely so an opt-in field is discoverable; an inception never tells a new repository the key exists); add a commented `# item_base: {field: group, ref: "origin/integration/{value}", pattern: '^[a-z0-9-]+$', create_from: origin/main}` line with a short note to both examples and to `steps/inception.md`, then `go test ./steps -update`.
- Nit: cmd/factory/statustest/itembase_test.go:31: helpers `baseRow`, `statusRows`, `plainConfig`, `rowsOf`, `groupItem`, `groupRepo` (and `groupClaimItem` in `cmd/factory/claimtest/itembase_test.go:9`) are not named with the file's prefix, as R-3 asks so files from parallel branches compile together; rename them with an `itemBase`/`ib` prefix.
