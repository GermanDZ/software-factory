---
tool: gate
command: make check
sha: 1cdda33e72fedb34c4ff748f7f8d7904308dfee3
result: pass
exit: 0
tree: a1e95703d233656b875bf3ad3098a4528eae5b2e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: be3634a6df2e7da8813813861094c300bf648082b57b7bb00ab32d638bb7f801
signed: "no"
smoke_command: make smoke
smoke_sha: 1cdda33e72fedb34c4ff748f7f8d7904308dfee3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 1cdda33e72fedb34c4ff748f7f8d7904308dfee3, exit 0. The full output is gate.log, sha256 be3634a6df2e7da8813813861094c300bf648082b57b7bb00ab32d638bb7f801. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	22.630s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	86.253s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	113.262s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	100.341s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	93.959s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	101.415s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	78.715s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.289s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.236s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.372s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	109.706s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.900s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.099s
ok  	github.com/GermanDZ/software-factory/internal/items	3.025s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.270s
ok  	github.com/GermanDZ/software-factory/internal/runner	163.641s
ok  	github.com/GermanDZ/software-factory/internal/state	53.114s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.340s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.966s
ok  	github.com/GermanDZ/software-factory/steps	0.856s
ok  	github.com/GermanDZ/software-factory/tools/bench	68.704s
ok  	github.com/GermanDZ/software-factory/tools/process	69.089s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 1cdda33e72fedb34c4ff748f7f8d7904308dfee3: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
