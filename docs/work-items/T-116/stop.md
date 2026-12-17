---
kind: spec-mismatch
sha: 1f2b0892c6b5f089dfe955ae0f48106c247e5c11
---

# T-116 build stopped again: the two v0.3.0 reports a person must run are still not on the branch

This is the second stop. The revise of 2026-12-17 (3a9e76e) kept the criteria and answered the first stop with the wait: a person runs both paid runs and copies the reports onto this branch, and until then the operator sets `status: parked`. Neither has happened yet, so this build had nothing new to build. It ran no paid run and started no nested session.

**Already built** (72dea8c, unchanged): the retrospective `docs/retros/2026-12-17.md`; AC-3's test `TestRetroAfterV030` in `tools/process/retros_test.go`, which passes; D-211; and the release-run notes in `benchmarks/README.md`.

**What holds.** `refs/tags/v0.3.0` exists, with six case directories under `evals/judges/tests/test/`.

- `benchmarks/shareshed/reports/v0.3.0.json` is still on no ref (`git log --all` names no commit for it), and no `../software-factory-bench*` run directory exists. AC-1 (`docs/work-items/T-116.md:10`) reads that file, so no passing test can name it.
- `benchmarks/judge-eval/reports/v0.3.0.json` is still on no ref either, and no `../software-factory-judge-eval*` directory exists. AC-2 (`docs/work-items/T-116.md:11`) reads it, so the same holds.
- Why I stopped: the item's Notes say the build "stops with that reason" while either report is missing; it is the person's wait, not a defect in the criteria, and a test that passed with the files missing would prove nothing.
- Recommended: do not rewrite the criteria again. Set `status: parked` on `docs/work-items/T-116.md` now, as the Notes already ask, so no more revise or build sessions are spent on the wait (one more stop on unchanged criteria routes the item to the owner, D-138). A person then runs, from `git worktree add --detach ../software-factory-bench/v0.3.0-src v0.3.0`, `make bench B=shareshed BUDGET=80 O=<outside both checkouts>` and `make judge-eval J=tests SET=test BUDGET=20 O=<another>`, copies each `report.json` to the two paths above on this branch, commits, sets the status back to `in-progress`, and the build resumes for AC-1 and AC-2 only.
