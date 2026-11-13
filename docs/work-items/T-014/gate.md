---
tool: gate
command: make check
sha: 597f5dbc28370a47157709d04fd27e2a470e2f58
result: fail
exit: 2
tree: 893f1023943ad1c195309760a4fdb036487f449e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 2cce3d4ea427b4378d0aee98265c0c18b17b6aeffe0e6703bb53ec9c5a162c17
signed: "no"
smoke_command: make smoke
smoke_sha: 597f5dbc28370a47157709d04fd27e2a470e2f58
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 597f5dbc28370a47157709d04fd27e2a470e2f58, exit 2. The full output is gate.log, sha256 2cce3d4ea427b4378d0aee98265c0c18b17b6aeffe0e6703bb53ec9c5a162c17. The last 19 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	198.637s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.547s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.609s
ok  	github.com/GermanDZ/software-factory/internal/items	0.896s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.538s
ok  	github.com/GermanDZ/software-factory/internal/runner	47.161s
ok  	github.com/GermanDZ/software-factory/internal/state	46.674s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.804s
--- FAIL: TestStepToolsAreKnown (0.00s)
    --- FAIL: TestStepToolsAreKnown/T-014_AC-7:_a_step_listing_a_tool_the_registry_does_not_know_in_before:_or_after:_fails,_naming_the_step_and_the_tool (0.00s)
        steps_test.go:415: error "steps/odd.md: before: nope: no such tool\nsteps/odd.md: after: gate: takes <ID> | --base, not an item id\nsteps/odd.md: after: next-id: takes <PREFIX>, not an item id" names gate, a known item tool
FAIL
FAIL	github.com/GermanDZ/software-factory/steps	0.279s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.160s
ok  	github.com/GermanDZ/software-factory/tools/process	3.043s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 597f5dbc28370a47157709d04fd27e2a470e2f58: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
