---
kind: spec-mismatch
sha: 6f92daa02e6b5f0322a47859f885282e4bdc9aca
---

# T-116 build stopped a third time: the two v0.3.0 reports a person must run are still not on the branch

This is the third stop on unchanged criteria. The revise of 2026-12-17 (5d4813e, cf3fbbae) kept the criteria again and added the second stop's answer to the Notes. A person still has not made the paid runs and copied their reports onto this branch. This build had nothing new to build. It ran no paid run, since each takes longer than a session's 600000 ms foreground limit (D-211), and it started no nested session.

**Already built** (72dea8c, unchanged): the retrospective `docs/retros/2026-12-17.md`; AC-3's test `TestRetroAfterV030` in `tools/process/retros_test.go`; D-211; and the release-run notes in `benchmarks/README.md`.

**What holds.** `refs/tags/v0.3.0` (46fc786) exists. It has six case directories under `evals/judges/tests/test/`: t-003-file-takes-help, t-014-tools-output-race, t-032-wall-clock-reset, t-034-control, t-053-control and t-065-control.

- `benchmarks/shareshed/reports/v0.3.0.json` is still on no ref: `git log --all` names no commit for it, and no `../software-factory-bench*` run directory exists. AC-1 (`docs/work-items/T-116.md:10`) reads that file, so no passing test can name it.
- `benchmarks/judge-eval/reports/v0.3.0.json` is still on no ref either, and no `../software-factory-judge-eval*` directory exists. AC-2 (`docs/work-items/T-116.md:11`) reads that file, so the same holds.
- Why I stopped: the item's Notes (`docs/work-items/T-116.md:29`) say the build stops while either report is missing. That is the wait for a person's paid runs, which D-054 §2 keeps for a person, not a defect in the criteria. A test that passed with the files missing would prove nothing.
- Recommended: do not rewrite the criteria. Under D-138 this third stop on unchanged criteria goes to the owner judge. It should pass the paid runs to a person (D-054 §2, paying), or park the item (`status: parked`) until they are done. The person runs, from `git worktree add --detach ../software-factory-bench/v0.3.0-src v0.3.0`, `make bench B=shareshed BUDGET=80 O=<outside both checkouts>` and `make judge-eval J=tests SET=test BUDGET=20 O=<another>`. They copy each `report.json` to the two paths above on this branch, commit, and set `status: in-progress` if the item was parked. The build then resumes for AC-1 and AC-2 only.
