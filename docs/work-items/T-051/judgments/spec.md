---
judge: spec
verdict: pass
sha: 4c31319caa8651081693d1b64844e38f2655c2ce
step_hash: 39a04210de02
release: v0.1.1-0.20261121101733-867947af94f2
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3: a tools/process test reads `benchmarks/judge-eval/reports/v0.2.0.json` (`judge`, `set`, `release`, `cases`, `recall`, `false_flags`, `wrong_reason`, `named_not_failed`, `step_hash`, all fields of `tools/judgeeval/report.go`), `evals/judges/tests/test/` at the tag (check.yml fetches with `fetch-depth: 0`), and `docs/landscape.md`'s "Judge calibration" row |
| 2 one session's worth | yes | one run of `make judge-eval` at the tag, one copy, one row, one test; the cases moved to T-074 |
| 3 scope in and out | yes | Scope: In and Out, with adding cases (T-074), tuning, other judges, `make check` and cutting the tag out |
| 4 no open call | yes | Notes: who runs it and at what budget (D-NNN-a, drafted, the owner judge's under D-054 §2), the tag left to a person (D-015, owner verdict), what a run that cannot start or spends its budget does (a build stop), and a different tag (the item is revised) |
| 5 within the vision | yes | vision.md's M3 names "a judge evaluation report on its test set exists for a tagged release (T-051)"; D-076 §2(c) |

## Findings

None. The previous verdict's findings are answered: AC-1 names the tag, the case set moved to T-074 with its pinning, answer keys and tune/test rule, and the run's owner and budget are drafted as D-NNN-a. The item waits on T-074 and on the owner's `v0.2.0` tag, both recorded.
