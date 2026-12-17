---
kind: spec-mismatch
sha: d7be356f70f5d48f0f6f812638cc41bfd3afa53f
---

# T-116 build stopped: the two v0.3.0 reports a person must run are not on the branch

The item's Notes say that while either report is missing from the branch, the build "stops with that reason, which is the wait for the person above, not a new owner question". This is that stop. The session ran neither paid run and started no nested session.

**Built.** This session built what does not wait on the person, in 72dea8c: the retrospective `docs/retros/2026-12-17.md`; AC-3's test, `TestRetroAfterV030` in `tools/process/retros_test.go`, which fails without the file and passes with it; D-211, the Notes' draft D-NNN-a; and the release-run notes in `benchmarks/README.md`.

**What holds.** `refs/tags/v0.3.0` exists, and `git ls-tree -d --name-only refs/tags/v0.3.0:evals/judges/tests/test/` lists six cases: `t-003-file-takes-help`, `t-014-tools-output-race`, `t-032-wall-clock-reset`, `t-034-control`, `t-053-control` and `t-065-control`.

- `benchmarks/shareshed/reports/v0.3.0.json` is on no ref: `git log --all` names no commit for it, and no `../software-factory-bench/` run directory exists. AC-1 (`docs/work-items/T-116.md:10`) reads that file, so no test can name it and keep `make check` green.
- `benchmarks/judge-eval/reports/v0.3.0.json` is on no ref either. AC-2 (`docs/work-items/T-116.md:11`) reads it, so the same holds.
- Why I stopped: the Notes and D-211 give both runs to a person. Each outlasts a session's 600000 ms command: 5482 s for ShareShed at `v0.1.0`, 27 to 35 minutes for the judge evaluation at `v0.2.0`. A test that passes while the files are missing would prove nothing.
- Recommended: do not rewrite the criteria. A person runs, from `git worktree add --detach ../software-factory-bench/v0.3.0-src v0.3.0`, first `make bench B=shareshed BUDGET=80 O=<outside both checkouts>`, then `make judge-eval J=tests SET=test BUDGET=20 O=<another>`. They copy each `report.json` to the two paths above on `chore/T-116-a-shareshed-report-and-a-judge-evaluatio`, commit, and the build resumes for AC-1 and AC-2 only. Until then, the operator sets `status: parked` on the item, as its Notes offer, so revise and build sessions are not spent on the wait as T-051's eight were.
