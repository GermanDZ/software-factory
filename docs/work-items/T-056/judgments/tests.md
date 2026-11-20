---
judge: tests
verdict: pass
sha: a9a00995d6aa82794ad53a55862fe1cbcf3a01c0
step_hash: bcf6f8f2e3e5
release: v0.1.1-0.20261120130339-b010bda2ad09
model: opus
effort: medium
---

## Criteria

Every criterion's On base reads `red (does not build)`: the packages `tools/judgeeval` and `tools/judgeeval/evalcase` and the seed under `evals/judges/` are new, so no base behaviour is described. Each assertion would fail on the base anyway, since it reads output the new code produces: the report's counts, a `grade.md` file per case, `Problems` naming directories, or seed cases read from the real tree.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/judgeevals_test.go:31` `TestJudgeEvalsAreWellFormed/T-056 AC-1: …`, run on the real `evals/judges/` and on a fixture tree with one case per problem (missing repository, bad commit, no item, bad kind, missing or extra answer key, unknown judge, unknown set, no `case.md`, one name in both sets), each matched to its directory | `--- PASS` / `ok github.com/GermanDZ/software-factory/tools/process 0.327s` |
| AC-2 | `tools/judgeeval/judgeeval_test.go:299` `TestJudgeEvalReport/T-056 AC-2: …`. Six cases go through the real `factory brief` and `factory step` with a stand-in `claude`. The test checks recall 1/4, false flags 1/2, wrong reason 1 and named-not-failed 1. It checks that `step_hash` equals `steps.Get("judge-tests").Hash`, against a verdict that says `forged`, and that `release` matches the stamped binary. It also checks each case's verdict, findings and answer key, and the cost | `--- PASS (4.60s)` / `ok github.com/GermanDZ/software-factory/tools/judgeeval 19.907s` |
| AC-3 | `tools/judgeeval/judgeeval_test.go:177` `TestJudgeEvalSets/T-056 AC-3: …`. The other set is made unreadable (`chmod 0`) and holds a broken case. The report names its set and lists only its own case. `-set ''`, `holdout` and `TUNE`, and `make judge-eval` with no `SET`, a bad `SET` or a bad `J`, each exit non-zero with a `usage:` line, make no output directory and start no session | `--- PASS (2.26s)` / `ok … tools/judgeeval` |
| AC-4 | `tools/judgeeval/judgeeval_test.go:344` `TestJudgeEvalGrading/T-056 AC-4: …`. `cases/<case>/grade.md` holds the grader's `named:`, or the tool's `named: no` for an incident with no findings. A `fail` that is not named reads `flagged, wrong reason`, outside recall. A control `fail` is a false flag. Exactly three grader sessions run | `--- PASS (6.74s)` / `ok … tools/judgeeval` |
| AC-5 | `tools/process/judgeevals_test.go:96` `TestJudgeEvalSeed/T-056 AC-5: …`, over the real seed (T-038 and T-031 in `tune`, T-032 and T-034 in `test`). Each case's commit is an ancestor of HEAD. Each incident's item is named by a `BUG-` item, and each control is `done` and named by none. By hand: each seed commit is the `sha:` of that item's passing tests verdict on `origin/main` (`c532c83`, `a523779`, `df8aa37`, `1428e49`) | `--- PASS (0.19s)` / `ok … tools/process` |
| smoke | `make smoke` (`tools/smoke/smoke.sh`) | `smoke: pass`. It was run without this judge session's `GIT_CONFIG_*` override that points `remote.origin.pushurl` at `.git/factory/no-push/nowhere.git`. With that override the script's push to its own temporary origin fails (`fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`). The session's sandbox causes this, not the branch. No `gate.md` is at the head yet. |

Also run: `go test -count=1 ./tools/judgeeval/... ./tools/process/ ./tools/bench/ ./tools/internal/...` all `ok`, including `TestJudgeEvalRefuses`, `TestJudgeEvalBudget`, `TestJudgeEvalMergedCase` and `TestJudgeEvalBudgetBeforeGrading`. `make lint` is clean.

Diff checks:
- D-113, D-114 and D-115 are new files, and their owner verdicts are new files. No accepted decision is edited.
- These docs are updated: the development view (layout, package map, Tooling), the physical view (two rows), scenario `T-056.md`, `docs/gotchas.md`, `docs/landscape.md:187`, and T-051 and T-071 as D-115 says.
- The item reads `status: in-progress`, which claims no more than the tests show.

## Earlier findings

No earlier tests verdict is on this branch. The Not checked lines in `ship-notes.md` were written at `764f70a`, after the last fix commit (`f59ca54`), and no commit since has changed a file they name.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: no real `make judge-eval J=tests SET=tune` or `SET=test` was run; it spends money (764f70a) | left |
| Nit: the grader's judgement (`tools/judgeeval/grade.md`) is untested against a real model (764f70a) | left |
| Nit: `docs/landscape.md`'s "Judge calibration" row stays `behind` until a real report exists (764f70a) | left |
| Nit: `TestJudgeEvalMergedCase` covers a `--no-ff` merge only; a fast-forwarded item's base is its own commit unless `base:` is set (764f70a) | left |
| Nit: the questions and owner judges' flagging verdicts (D-113 §4) are reached by no real case (764f70a) | left |
| Nit: the code review ran at low effort; its one finding (uncapped grader once the budget was spent) is fixed with a test (764f70a) | left; the fix is `f59ca54`, and `TestJudgeEvalBudgetBeforeGrading` passes |

## Findings

- Nit: tools/judgeeval/judgeeval_test.go:299: AC-2 names `make judge-eval J=<judge> SET=<set>`, but its test calls `judgeEval` in-process. The Makefile target is reached only on its refusals (AC-3's test), so a mistake in the flags it forwards (`-evals`, `-out`, `-budget`, `-factory`) would go unseen. The smallest fix is one `make -C <root> judge-eval J=tests SET=tune O=<tmp>` run against a fixture: point `-evals` at the fixture through a variable, or check the command line with `make -n`.
