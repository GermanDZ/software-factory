---
kind: spec-mismatch
sha: 44b7d5e6f2f3735a10eac3ff50ffbe53f922ce7c
---

# T-051 build stopped (third time): the v0.2.0 report a person must put on the branch is still not there

The item's Notes say that until a person has run the evaluation and committed `report.json` on this branch, "a build stops again with that reason". This is that stop. The session ran no evaluation, spent nothing on nested sessions, and commits only this file.

What holds, unchanged since the last stop: `refs/tags/v0.2.0` is 6d64f97, its `.claude-plugin/plugin.json` reads `0.2.0`, and `git ls-tree -d --name-only refs/tags/v0.2.0:evals/judges/tests/test/` lists T-074's six cases (`t-003-file-takes-help`, `t-014-tools-output-race`, `t-032-wall-clock-reset`, `t-034-control`, `t-053-control`, `t-065-control`).

- `benchmarks/judge-eval/reports/v0.2.0.json` is on neither the local `feat/T-051-a-test-set-report-from-make-judge-eval-j` nor `origin/feat/T-051-a-test-set-report-from-make-judge-eval-j` (`git ls-tree -r --name-only origin/feat/T-051-… benchmarks` names no `judge-eval` path), and no `../software-factory-judge-eval/` run directory exists beside the worktrees. AC-1, AC-2 and AC-3 all read that file, so no test can name them and keep `make check` green.
- Why I stopped: the item's Notes (`docs/work-items/T-051.md`, the fourth and eighth Notes bullets) give the run to a person and tell the build to stop while the file is missing; the last revise (bc0f9e7) set `status: in-progress` again without the file arriving, so the item went build, stop, revise, build with nothing changed in between.
- Recommended rewrite: none to the criteria. Keep the item out of the runner's pick until the file exists, so it stops spending build and revise sessions on the same stop: set `status: parked` again (the revise of bc0f9e7 dropped it so the engine reads a live state, but the live state only loops), and have the person who commits `benchmarks/judge-eval/reports/v0.2.0.json` set `status: in-progress` in the same push. The run itself is unchanged: `git worktree add --detach ../software-factory-judge-eval/v0.2.0-src v0.2.0`, then from there `make judge-eval J=tests SET=test BUDGET=20 O=<a directory outside both checkouts>`, then copy its `report.json` to the item's branch.
