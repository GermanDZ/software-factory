---
tool: gate
command: make check
sha: 1b2f342eb71061f598dff8c5b86ac157d8c28b89
result: pass
exit: 0
tree: af099029e4bafd692a01d8fb9f11ccb7178a5531
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: dce2783a826b0d7d04737c63b535647ae5e4561640377a707f77ad798723bab6
signed: "no"
smoke_command: make smoke
smoke_sha: 1b2f342eb71061f598dff8c5b86ac157d8c28b89
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 1b2f342eb71061f598dff8c5b86ac157d8c28b89, exit 0. The full output is gate.log, sha256 dce2783a826b0d7d04737c63b535647ae5e4561640377a707f77ad798723bab6. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	14.943s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	66.030s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	82.835s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	72.847s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	68.052s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	70.773s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	63.550s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.222s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.174s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.960s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	78.621s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.532s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.450s
ok  	github.com/GermanDZ/software-factory/internal/items	2.716s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.289s
ok  	github.com/GermanDZ/software-factory/internal/runner	113.027s
ok  	github.com/GermanDZ/software-factory/internal/state	29.438s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.703s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.936s
ok  	github.com/GermanDZ/software-factory/steps	0.581s
ok  	github.com/GermanDZ/software-factory/tools/bench	42.064s
ok  	github.com/GermanDZ/software-factory/tools/process	40.066s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 1b2f342eb71061f598dff8c5b86ac157d8c28b89: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
