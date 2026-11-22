---
kind: spec-mismatch
sha: 9df7d8608b92b433ddf5aae8d9978d3e442275f7
---

# T-051 build stopped (fourth time): the v0.2.0 report a person must put on the branch is still not there

The item's Notes say the build "starts only once that file is on the branch; with it missing, the build stops with that reason". This is that stop. The session ran no evaluation, spent nothing on nested sessions, and commits only this file.

What holds, unchanged since the third stop: `refs/tags/v0.2.0` exists in the clone and `git ls-tree -d --name-only refs/tags/v0.2.0:evals/judges/tests/test/` lists T-074's six cases (`t-003-file-takes-help`, `t-014-tools-output-race`, `t-032-wall-clock-reset`, `t-034-control`, `t-053-control`, `t-065-control`). The revise of 73f4edc changed only the item's Notes (its answer to the third stop), not the criteria, and brought no report.

- `benchmarks/judge-eval/reports/v0.2.0.json` is on neither the local `feat/T-051-a-test-set-report-from-make-judge-eval-j` nor `origin/feat/T-051-a-test-set-report-from-make-judge-eval-j` (`git ls-tree -r --name-only` on either names no `reports/v0.2.0` path), and no `../software-factory-judge-eval/` run directory exists. AC-1, AC-2 and AC-3 (`docs/work-items/T-051.md:10-12`) all read that file, so no test can name them and keep `make check` green.
- Why I stopped: the item's Notes (`docs/work-items/T-051.md`, the third and eighth Notes bullets) give the run to a person and tell the build to stop while the file is missing; the run cannot be made by a session (the fourth Notes bullet: about 27 to 35 minutes in one command against a 600000 ms foreground limit).
- Recommended rewrite: none to the criteria. The loop (build, stop, revise, build) ends only outside a session: the operator sets `status: parked` on `origin/main` by hand, as the item's last Notes bullet asks, or a person runs `git worktree add --detach ../software-factory-judge-eval/v0.2.0-src v0.2.0`, then from there `make judge-eval J=tests SET=test BUDGET=20 O=<a directory outside both checkouts>`, and commits its `report.json` as `benchmarks/judge-eval/reports/v0.2.0.json` on this branch. The revise needs only to keep the item live and record this stop.
