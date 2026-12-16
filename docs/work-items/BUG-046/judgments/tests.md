---
judge: tests
verdict: pass
sha: a700b7971290561958fa2e64addde73294db70c5
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/state/blockedclaim_test.go:40` `TestBlockedClaim` "BUG-046 AC-1: …" | `ok github.com/GermanDZ/software-factory/internal/state 68.263s`; subtest PASS; On base red (fails) |
| AC-2 | `internal/state/blockedclaim_test.go:54` "BUG-046 AC-2: …" | PASS; On base red (fails) |
| AC-3 | `internal/state/blockedclaim_test.go:98` "BUG-046 AC-3: …" | PASS; On base red (the file, whose other subtests fail there; the criterion describes behaviour the base already had: building or built with `Waiting` filled, which the base also computed) |
| AC-4 | `internal/state/blockedclaim_test.go:125` "BUG-046 AC-4: …" | PASS; On base red (fails at its first `blockedOn`, the filed item reading claimed) |
| smoke | `make smoke` | `smoke: pass` |

Each test builds a real temp git repository with a bare origin and a pushed branch (the filing branch `docs/T-2-file`) and reads the state through the engine (`r.parsed`, `r.state`, `e.NextReady`, `e.Queue`). The asserted states come from `Engine.Of`; with the new `case !work && !open && len(s.Waiting) > 0` (`internal/state/state.go:1289`) removed, AC-1, AC-2 and AC-4 read `claimed`/`planned` and fail, as the On base column shows. AC-2 also checks the same branch reads `planned` once T-1 is done on the base, and an extra subtest covers D-206 §3 (a build stop waits behind the dependency, then reads `unready`, `sf-revise-item`). AC-2's "`factory next` does not offer B" is checked through `Engine.NextReady` and `Engine.Queue`, which `factory next` calls, not through the binary; acceptable for this state rule.

Also run: `go test -count=1 ./internal/state ./steps ./internal/environ ./tools/process ./cmd/factory/statustest`, all `ok` (`steps` green, so the step `to:` edits leave no skill drift; the three `ac2-brief-T-2x.golden` updates match `steps/plan.md`'s new `to:` list).

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged; the new case only reads `work`, `open` and `s.Waiting` |
| R-2 | held: `steps/plan.md`, `steps/revise-item.md` and `steps/judge-owner.md` change only their `to:` lists, no `skills/` file is edited by hand, and `go test ./steps` passes with no drift |
| R-6 | held: `steps/judge-owner.md` changes only its `to:` line; no verdict template or list is touched |

## Checks changed

`steps/judge-owner.md` (+1 −1, the `to:` list gains `blocked`) is named by D-206 §6, which gives the reason (an owner judge that adds an unfinished dependency must be able to end in `blocked`), and the owner judge accepted D-206 (`docs/decisions/judgments/D-206.md`). Judged on those reasons, it holds.

## Earlier findings

No earlier tests verdict on this branch. The lines in `ship-notes.md` under `## Not checked`:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `runner.PassPath` prices a `blocked` claimed item from `judge-spec` on (ship-notes) | left: no commit since changed `internal/runner/estimate.go`; recorded in D-206 Consequences |
| Nit: an owner verdict `person` on such an item reads `blocked` and leaves the person's queue (ship-notes) | left: chosen in D-206 §5, which the owner judge accepted |
| Pre-existing: `TestLocked` flaky on a nil env (ship-notes) | fixed in df43500d (`internal/environ/locked_test.go` builds the expected list from `Of(in.env)`); `go test ./internal/environ` ok |

## Findings

- Nit: docs/architecture/scenarios/1.md:12: the guarantee "Done, parked, blocked and unready are told apart before any branch is read" no longer holds for `blocked`, which a claiming branch with no work can now read too (D-206); add "for an unclaimed item" or name BUG-046's case beside it.
