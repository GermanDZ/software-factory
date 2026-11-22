---
judge: tests
verdict: pass
sha: cee67b319ecbfb8f3daed3c0e58895d9c70ca6b3
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/judgeevals_test.go:191` (`TestJudgeEvalArms`, "T-071 AC-1: …") | `ok  github.com/GermanDZ/software-factory/tools/process 24.029s`; On base: red (does not build: `evalcase.ArmProblems`, `LoadArms`, `Arm.Apply` do not exist there) |
| AC-2 | `tools/process/judgeevals_test.go:275` (`TestJudgeEvalBuildCases`, "T-071 AC-2: …") | `ok  github.com/GermanDZ/software-factory/tools/process 24.029s`; On base: red (does not build: `LoadBuildSet` absent) |
| AC-3 | `tools/judgeeval/arms_test.go:57`, `:164`, `:197`, `:218` (`TestJudgeEvalArms`, four "T-071 AC-3: …" subtests) | `ok  github.com/GermanDZ/software-factory/tools/judgeeval 45.734s`; On base: red (does not build: `ArmReport`, `Report.Arms`, `MeanCostUSD`, `CaseResult.Baseline` absent) |
| AC-4 | `tools/judgeeval/regression_test.go:38` (`TestJudgeEvalRegression`, "T-071 AC-4: …") | `ok  github.com/GermanDZ/software-factory/tools/judgeeval 45.734s`; On base: red (does not build) |
| smoke | `make smoke` | `smoke: pass` |

Each test reaches the system. AC-1 and AC-2 run `evalcase.ArmProblems` and `Problems` over the repository's own `evals/judges/` and over fixture trees, reading the real embedded `steps/build.md`. The good fixtures are not problems, and each bad one is named by its file and the word for what is wrong. AC-2 also checks that each set holds a decline case, and that the head of every `self` case is in this history. I checked by hand that the two decline cases' `points_at` names (`Engine.CleanMerge` at 95504a1, `Adapter.Defaults` at ae99470) exist at their heads, and that both heads predate 0fa7a98.

AC-3 and AC-4 run the real tool and the real factory binary, with a stand-in `claude`. The text arm builds its own binary, and its step hash differs from the baseline's. Recall, false flags, graded right, cost, mean cost, model, effort and each case's result beside the baseline's are all read from the `report.json` the tool wrote. The model and the overlay each session got are read from the stand-in's log of its real `--model` argument and prompt, not from values the test passed in. The budget subtests check that later cases read `skipped: budget` for every arm, that a failed case reads `error`, and that no grader runs uncapped. `make judge-eval` refuses `A=` with `J=spec` and an arm whose step does not match. AC-4's eight decline diffs all write the same `## Not checked` reason, so the diff alone tells them apart. Its regressions name what they removed, it logs no `grade-build` session, and it reads `regressions 6` beside `graded right 2/8`.

Diff checks:

- Decisions D-130 to D-135 and their judgments are new files only, so no decision log was edited.
- The views are updated: the development view's package map, its tooling row and the `evalcase` row; the physical view's eval-run row; the new scenario `T-071.md`; `evals/judges/README.md`; and the gotchas.
- `status` is `in-progress`.

## Checks changed

- `Makefile`: only the `judge-eval` target changes. It now takes `J=build` and `A=`, and passes `-arms` and `-module`. `check`, `test` and `lint` are untouched. D-131 (the binary `make judge-eval` builds, the text arm's build) and D-133 (`make judge-eval J=build`) name the change, and their reasons hold.
- `tools/process/judgeevals_test.go`: adds lines only (+193 −0): `TestJudgeEvalArms` and `TestJudgeEvalBuildCases`, which D-130 and D-135 name. It loosens no existing check.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: tools/judgeeval/report.go: an `error` case counts in an arm's `mean_cost_usd` denominator but not in `graded_right.of` … (ship-notes, 0cb5465) | left: no commit since 0cb5465 changes report.go |
| Nit: tools/judgeeval/regression.go: a `points_at` name declared only in a `_test.go` file, or a `var` with no declared type, is not checked for narrowing … (ship-notes, 0cb5465) | left: no commit since 0cb5465 changes regression.go |
| Nit: a real `make judge-eval J=build` or with `A=` was not run: it spends money … (ship-notes, 0cb5465) | left: a real run is out of the item's scope (D-129) |

## Findings

- Nit: tools/judgeeval/regression_test.go:38: AC-4's "answers the finding with a reason (under `## Not checked` or a proposed decision)" is reached only through `## Not checked`; no test reaches `declined`'s proposed-decision branch (`tools/judgeeval/buildcase.go:211-222`), though reading it shows it is right; add a decline case whose stand-in build adds a `docs/decisions/D-…md` reading `**status**: proposed` and expect `declined`.
