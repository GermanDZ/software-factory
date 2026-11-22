---
kind: spec-mismatch
sha: 24f902724cc336868dc0409c1a9aaab0587d1cfd
---

# T-051 build stopped: the v0.2.0 report a person must put on the branch is not there

The item's Notes say the build "starts only once that file is on the branch; with it missing, the build stops with that reason." This is that stop. The session ran nothing, spent nothing on nested sessions, and commits only this file.

What holds: `refs/tags/v0.2.0` is 6d64f97, its `.claude-plugin/plugin.json` reads `0.2.0`, and `git ls-tree -d --name-only refs/tags/v0.2.0:evals/judges/tests/test/` lists T-074's six cases (`t-003-file-takes-help`, `t-014-tools-output-race`, `t-032-wall-clock-reset`, `t-034-control`, `t-053-control`, `t-065-control`).

- `benchmarks/judge-eval/reports/v0.2.0.json` is on neither `feat/T-051-a-test-set-report-from-make-judge-eval-j` nor its `origin` copy (`git ls-tree -r origin/feat/T-051-… benchmarks` names no `judge-eval` path), and no scratch run directory `../software-factory-judge-eval/` exists. AC-1, AC-2 and AC-3 all read that file, so no test can name them and keep `make check` green.
- Why I stopped: the item's Notes give the run to a person (D-054 §2), and a session cannot hold it (about 27 to 35 minutes against one command's 600000 ms, as the earlier stop found). Two attempts of this session ended with no commit, and the runner sent each back; this record is the stop the item asks for.
- Recommended rewrite: none to the criteria. Park the item (`status: parked`) until the person has run `git worktree add --detach ../software-factory-judge-eval/v0.2.0-src v0.2.0`, then from there `make judge-eval J=tests SET=test BUDGET=20 O=<outside both checkouts>`, and committed its `report.json` as `benchmarks/judge-eval/reports/v0.2.0.json` on the item's branch; then unpark it and the build writes stage 1.
