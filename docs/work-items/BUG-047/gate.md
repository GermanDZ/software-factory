---
tool: gate
command: make check
sha: 10c8f53c88869efdb70cd5251cc0e088b44bc4e0
result: fail
exit: 2
tree: 34bdd7715b50fb78c695095bd8cc01d8fc285145
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 29a77be70644fd0764eada7089c22bf9e6990a68f442a721d11f2b71c0258f94
signed: "no"
smoke_command: make smoke
smoke_sha: 10c8f53c88869efdb70cd5251cc0e088b44bc4e0
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at 10c8f53c88869efdb70cd5251cc0e088b44bc4e0, exit 2. The full output is gate.log, sha256 29a77be70644fd0764eada7089c22bf9e6990a68f442a721d11f2b71c0258f94. The last 30 lines of it:

```
        arms_test.go:110: no arms/tmark/cases/tc/repo: stat /var/folders/vl/8c4562kj0c9gxt05d8z109vc0000gn/T/TestJudgeEvalArmsT-071_AC-3_judge-eval_runs_each_case_with_the3058760293/006/out/arms/tmark/cases/tc/repo: no such file or directory
        arms_test.go:110: no arms/tmark/bin/factory: stat /var/folders/vl/8c4562kj0c9gxt05d8z109vc0000gn/T/TestJudgeEvalArmsT-071_AC-3_judge-eval_runs_each_case_with_the3058760293/006/out/arms/tmark/bin/factory: no such file or directory
        arms_test.go:116: the fake's log lacks "ti arm=baseline model=opus overlay=no":
        arms_test.go:116: the fake's log lacks "ti arm=thigh model=opus overlay=no":
        arms_test.go:116: the fake's log lacks "ti arm=tmark model=opus overlay=yes":
        arms_test.go:128: open /var/folders/vl/8c4562kj0c9gxt05d8z109vc0000gn/T/TestJudgeEvalArmsT-071_AC-3_judge-eval_runs_each_case_with_the3058760293/001/bfix.gradebuild: no space left on device
    --- FAIL: TestJudgeEvalArms/T-071_AC-3:_arms_with_a_judge_other_than_tests_or_build,_an_unknown_arm,_or_an_arm_of_the_other_step_are_refused_with_the_usage_line_before_anything_runs (2.87s)
        arms_test.go:246: make judge-eval [J=tests SET=tune A=build-sonnet]: err exit status 2, output "# github.com/GermanDZ/software-factory/cmd/factory\n/opt/homebrew/Cellar/go/1.26.7/libexec/pkg/tool/darwin_arm64/link: mapping output file failed: no space left on device\nmake[1]: *** [judge-eval] Error 1\n"; want the usage line and a non-zero exit
    --- FAIL: TestJudgeEvalArms/T-071_AC-3:_an_arm_that_starts_a_case_after_the_baseline_spent_the_budget_runs_no_grader_uncapped (13.79s)
        arms_test.go:211: writing the report: open /var/folders/vl/8c4562kj0c9gxt05d8z109vc0000gn/T/TestJudgeEvalArmsT-071_AC-3_an_arm_that_starts_a_case_after_th4131233759/006/out/report.json: no space left on device
            judge-eval: case i: incident T-1 at 21876e0c90ca
            judge-eval: case i: arm thigh
    --- FAIL: TestJudgeEvalArms/T-071_AC-3:_once_the_budget_is_spent_every_later_case_is_skipped_for_the_budget_for_the_baseline_and_every_arm,_and_a_case_that_failed_reads_error (13.18s)
        arms_test.go:181: writing the report: open /var/folders/vl/8c4562kj0c9gxt05d8z109vc0000gn/T/TestJudgeEvalArmsT-071_AC-3_once_the_budget_is_spent_every_lat1056931651/006/out/report.json: no space left on device
            judge-eval: case a: control T-1 at fae28aa62955
            judge-eval: case a: arm thigh
            judge-eval: case b: control T-1 at fae28aa62955
            judge-eval: case b: arm thigh
            judge-eval: case c: control T-1 at fae28aa62955
            judge-eval: case c: arm thigh
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/judgeeval	27.892s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
FAIL	github.com/GermanDZ/software-factory/tools/mutants [build failed]
FAIL	github.com/GermanDZ/software-factory/tools/process [build failed]
FAIL	github.com/GermanDZ/software-factory/tools/smoke [build failed]
FAIL	github.com/GermanDZ/software-factory/tools/stage [build failed]
FAIL	github.com/GermanDZ/software-factory/tools/testtimes [build failed]
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 10c8f53c88869efdb70cd5251cc0e088b44bc4e0: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
