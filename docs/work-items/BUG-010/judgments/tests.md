---
judge: tests
verdict: pass
sha: 48aed9540744b05422c898fd5985de25d734bc66
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/turn_test.go:19` `TestBuildAsksForEveryStage` "BUG-010 AC-1: …" | `--- PASS: TestBuildAsksForEveryStage (0.60s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 2.395s`; on base: red (fails) |
| AC-2 | `cmd/factory/turn_test.go:60` `TestTurnEndsTheSession` "BUG-010 AC-2: …"; `internal/runner/runner_test.go:462` `TestInceptionTurnEndsTheSession` "BUG-010 AC-2: …" | `--- PASS: TestTurnEndsTheSession (1.23s)`; `--- PASS: TestInceptionTurnEndsTheSession (0.44s)`; `ok github.com/GermanDZ/software-factory/internal/runner 0.722s`; on base: red (fails) |

The previous verdict was at ade569b. Since then the branch changed only the wording in `steps/build.md` and `skills/sf-build/SKILL.md`: a named stage is built alone, including in the "Finish every stage before you end the turn" sentence. It also added a blank line in `docs/gotchas.md`. Both criteria are red on the base with failed assertions, not build errors. AC-1's test reads the build step from the real binary's `factory brief`, on a temp clone with a three-stage plan. It checks for the every-stage wording, checks that the old one-stage wording is gone, and checks the step's description. The step text has no state branch, so a `building` item gets the same text. AC-2's tests read every item step's brief head through the binary. They check that `brief --step` refuses a project step, and they read the prompt `runner.Inception` handed a fake `claude`. D-034 is a new proposed decision and no existing decision was edited. It records why the sentence lives in the brief's head (`brief.TurnEnds`) and not in each `steps/*.md`. The architecture views and the `## Running sessions` gotchas are updated. The item's status is `in-progress`, which claims no more than the tests show.

## Findings

- no findings
