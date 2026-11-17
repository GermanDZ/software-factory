---
judge: tests
verdict: pass
sha: 4df02f6143e382fdc3b35586160a8f74346bcab7
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/stale_test.go:31`, `internal/state/stale_test.go:41` | `--- PASS` both; `ok github.com/GermanDZ/software-factory/cmd/factory 3.533s`, `ok github.com/GermanDZ/software-factory/internal/state 12.023s`; on base red (the state test fails: `building`, next `sf-build`, branch `feat/T-7-old`) |
| AC-2 | `internal/state/stale_test.go:52` | `--- PASS`; on base red (`stale branch, base parked: State:building`) |
| AC-3 | `internal/state/stale_test.go:64` | `--- PASS`; the evidence shows the file red on base because of the other tests in it, and this test's failure is not among those listed. The criterion describes the base's behaviour ("reads as today"): a reopen branch, or a branch an open pull request carries, reads from the branch |
| AC-4 | `cmd/factory/stale_test.go:76`, `internal/state/stale_test.go:85` | `--- PASS` both; on base red (`forge none, stale branch: State:building`) |
| AC-5 | `internal/state/stale_test.go:95` | `--- PASS`; on base red (`offline: State:building`) |
| AC-6 | `internal/state/stale_test.go:118` | `--- PASS`; the file is red on base because of the other tests in it. The criterion describes the base's behaviour ("reads the same state and next as before"), and the test pins that the change keeps it: pending on the base reads from the branch, and a branch cut after the close has no stale note |
| smoke | `make smoke` | `smoke: pass` |

Every test reaches the system. The state tests use real temp git repositories with a pushed origin, and they read `Engine.Of`, `Engine.NextReady` and `Engine.Ref`. The binary tests run `factory status`, `status --json`, `next` and `run --max 1` with a fake `gh` that is asked `pr list` and a fake `claude` that records no session. Each assertion reads the state, the next step and the notes that the engine derives from the fixture's git history, not values the test handed in. On the base, AC-1, AC-2, AC-4 and AC-5 fail with the reported bug (`building`, next `sf-build`).

The diff: D-077 is a new, appended file that the owner judge accepted (`docs/decisions/judgments/D-077.md`), and no accepted decision was edited. `docs/design.md` and `docs/architecture/logical-view.md` (the `status` field, the `done` and `parked` rows, the claiming branch) describe `Engine.stale` and `staleNotes` in the same change. The item reads `in-progress`, which claims no more than the tests show. The ship notes name what was not run: `factory claim` through the binary on a closed item, and the cost of the extra `gh pr list` on kaze.

## Findings

- no findings
