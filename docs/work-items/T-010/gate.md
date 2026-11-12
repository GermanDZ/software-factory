---
tool: gate
command: make check
sha: 559a1536a731bbd4b0fd9db8377456debab109e2
result: fail
exit: 2
tree: e808cfd8e9f10676a0be39708f9af816e66af94d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d21ee98b88ccac72f28beb6a4d2bc85008175b03188486adc837b5c5ed5bd6fd
signed: "no"
smoke_command: make smoke
smoke_sha: 559a1536a731bbd4b0fd9db8377456debab109e2
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 559a1536a731bbd4b0fd9db8377456debab109e2, exit 2. The full output is gate.log, sha256 d21ee98b88ccac72f28beb6a4d2bc85008175b03188486adc837b5c5ed5bd6fd. The last 30 lines of it:

```
        models_test.go:90: brief --json: step "judge-spec" model "opus" effort "medium", want build "opus" "high"
        models_test.go:90: --effort "medium", want "high" (args ["-p" "--output-format" "json" "--model" "opus" "--permission-mode" "auto" "--effort" "medium" "--plugin-dir" "/var/folders/vl/8c4562kj0c9gxt05d8z109vc0000gn/T/TestModelOverrides463821710/002"])
    --- FAIL: TestModelOverrides/an_override_for_another_step_leaves_build_alone (1.42s)
        models_test.go:93: brief --json: step "judge-spec" model "opus" effort "medium", want build "opus" "medium"
    --- FAIL: TestModelOverrides/no_models:_keeps_the_step's_frontmatter (1.28s)
        models_test.go:96: brief --json: step "judge-spec" model "opus" effort "medium", want build "opus" "medium"
--- FAIL: TestJudgesAreNeverWeaker (4.61s)
    --- FAIL: TestJudgesAreNeverWeaker/a_judge_above_the_work_it_judges_runs (0.99s)
        models_test.go:154: --model "opus", want haiku
FAIL
FAIL	github.com/GermanDZ/software-factory/cmd/factory	337.718s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.271s
ok  	github.com/GermanDZ/software-factory/internal/brief	23.449s
ok  	github.com/GermanDZ/software-factory/internal/items	1.399s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.281s
--- FAIL: TestTheLogRecordsModelAndEffort (9.38s)
    --- FAIL: TestTheLogRecordsModelAndEffort/T-010_AC-3:_every_run_log_entry_records_the_model_and_the_effort_the_session_ran_with (9.38s)
        --- FAIL: TestTheLogRecordsModelAndEffort/T-010_AC-3:_every_run_log_entry_records_the_model_and_the_effort_the_session_ran_with/step,_overridden_by_the_adapter (4.01s)
            models_test.go:73: 4 entries, want two attempts
        --- FAIL: TestTheLogRecordsModelAndEffort/T-010_AC-3:_every_run_log_entry_records_the_model_and_the_effort_the_session_ran_with/step,_the_step's_own (3.42s)
            models_test.go:73: 4 entries, want two attempts
FAIL
FAIL	github.com/GermanDZ/software-factory/internal/runner	56.174s
ok  	github.com/GermanDZ/software-factory/internal/state	81.850s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.785s
ok  	github.com/GermanDZ/software-factory/steps	0.250s
ok  	github.com/GermanDZ/software-factory/tools/bench	36.037s
ok  	github.com/GermanDZ/software-factory/tools/process	6.373s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 559a1536a731bbd4b0fd9db8377456debab109e2: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
