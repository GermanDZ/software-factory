# T-129: ship notes

Adds `evals/judges/arms/tests-fuller-prompt.md`, a text arm of `judge-tests`: before it refutes, the judge writes down the change's intent, reads the files around the diff and restates each criterion. `steps/judge-tests.md` is unchanged. D-259 records that the comparison is a first look: only 7 of the 16 `test` cases run, so it is no reason to change the step.

AC-2 `[tried]` ships open: a person runs `make judge-eval J=tests SET=test A=tests-fuller-prompt`, which spends money, from a clean worktree at a release tag that holds the arm (D-129).

The tests judge passed this head's code with no findings, and no commit outside `docs/work-items` came after its verdict, so `/code-review` was not run at ship.

Test plan: `go test -count=1 -run 'TestFullerPromptArm|TestJudgeEvalArms' ./tools/judgeeval ./tools/process` passes. The gate and the smoke are the runner's `gate`.
