---
kind: spec-mismatch
sha: db57aeddbc8fd68c2dffc0d117316d2ebd1f8ffd
---

# T-051 build stopped (fifth time): the v0.2.0 report a person must put on the branch is still not there

The item's Notes say the build "starts only once that file is on the branch; with it missing, the build stops with that reason". This is that stop. The session ran no evaluation, spent nothing on nested sessions, and commits only this file.

What holds, unchanged since the fourth stop: `refs/tags/v0.2.0` exists in the clone, `v0.2.0:.claude-plugin/plugin.json` reads `0.2.0`, and `git ls-tree -d --name-only refs/tags/v0.2.0:evals/judges/tests/test/` lists T-074's six cases (`t-003-file-takes-help`, `t-014-tools-output-race`, `t-032-wall-clock-reset`, `t-034-control`, `t-053-control`, `t-065-control`). The revise of 01e79e0 changed only the item's Notes (its answer to the fourth stop) and brought no report; the local branch and `origin/feat/T-051-a-test-set-report-from-make-judge-eval-j` are at the same commit.

- `benchmarks/judge-eval/reports/v0.2.0.json` is on neither the local `feat/T-051-a-test-set-report-from-make-judge-eval-j` nor its origin copy (`git ls-tree -r --name-only origin/feat/T-051-a-test-set-report-from-make-judge-eval-j benchmarks/judge-eval` names nothing), and no `../software-factory-judge-eval/` run directory exists. AC-1, AC-2 and AC-3 (`docs/work-items/T-051.md:10-12`) all read that file, so no test can name them and keep `make check` green.
- Why I stopped: the item's Notes give the run to a person and tell the build to stop while the file is missing; a session cannot make the run (about 27 to 35 minutes in one command against the 600000 ms foreground limit, the Notes' fourth bullet).
- Recommended rewrite: none to the criteria. The loop (build, stop, revise, build) has now run five times and ends only outside a session: the operator sets `status: parked` on `origin/main` by hand, or a person runs `git worktree add --detach ../software-factory-judge-eval/v0.2.0-src v0.2.0`, then from there `make judge-eval J=tests SET=test BUDGET=20 O=<a directory outside both checkouts>`, and commits its `report.json` as `benchmarks/judge-eval/reports/v0.2.0.json` on this branch. Until one of those happens, the runner should not pick T-051 again.
