---
judge: tests
verdict: pass
sha: ade569bb4375cde9e04ca3b2ccc6e2e7ebe48154
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/turn_test.go:19` `TestBuildAsksForEveryStage` "BUG-010 AC-1: …" | `--- PASS: TestBuildAsksForEveryStage (0.53s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 2.169s`; on base: red (failed assertion: "the build step lacks \"every stage the plan has left\"") |
| AC-2 | `cmd/factory/turn_test.go:60` `TestTurnEndsTheSession` "BUG-010 AC-2: …"; `internal/runner/runner_test.go:462` `TestInceptionTurnEndsTheSession` "BUG-010 AC-2: …" | `--- PASS: TestTurnEndsTheSession (1.29s)`; `--- PASS: TestInceptionTurnEndsTheSession (0.44s)`; `ok github.com/GermanDZ/software-factory/internal/runner 0.590s`; on base: both red (failed assertions on the brief's head and the inception prompt) |

Both criteria are red on the base with failed assertions, not build errors. AC-1's test reads the build step from the real binary's `factory brief` on a temp clone with a three-stage plan, so it asserts on text the code rendered, and also checks the stale one-stage wording is gone. AC-2's tests read every item step's brief head the same way, check that a project step is refused, and read the prompt `runner.Inception` handed a fake `claude`. The item's scope asked for the sentence "in every step (`steps/*.md`)". The build put it in the brief's head (`brief.TurnEnds`) and recorded that as proposed decision D-034 §2, which AC-2's "every step's brief" allows. D-034 is a new file, and no existing decision was edited. The architecture views, the scenarios and `docs/gotchas.md` `## Running sessions` were all updated. The item's status is `in-progress`, which claims no more than the tests show.

## Findings

- no findings
