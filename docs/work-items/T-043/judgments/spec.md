---
judge: spec
verdict: pass
sha: 017f71c74b54af95f2cb1a2ca89c29df50d2d216
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 reads the brief's section and its sha256 against `benchmarks/README.md`; AC-2 and AC-3 run the holdout against the committed stub `tools/process/testdata/shareshed-stub/` and read its TAP; AC-4 is `make check`'s output; AC-5 reads `report.json`'s `holdout.total` (`tools/bench/report.go:62`) and the output tree. The earlier findings (an ignored prompt file, a throwaway server, six against ten checks) are resolved: the by-hand diff is in Notes, the stub is a fixture, and AC-2 states 1..10 once |
| 2 one session's worth | yes | a brief section, a `sh` holdout, a stub, a conformance test, a bench test and a README; a plan can split brief/stub/holdout from the conformance and bench tests |
| 3 scope in and out | yes | Scope lists in and out: the paid run, `reports/`, `tools/bench` follow-ups, a second benchmark, the ignored run directories |
| 4 no open call | yes | the interface section and the holdout's language are drafted decisions in Notes for the build to record; the check count is fixed at ten across AC-2, AC-3 and AC-5 |
| 5 within the vision | yes | M1 (b) and the holdout measure (`docs/vision.md` Milestones and Measures, D-019 §2–3); the run that spends money stays out |

## Findings

None.
