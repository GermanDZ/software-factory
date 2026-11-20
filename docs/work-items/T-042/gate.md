---
tool: gate
command: make check
sha: 44b75665cb62bdc46ae46e17f4d9663483e8940a
result: pass
exit: 0
tree: c712e27e8a72f047a27f8e6bd9ff4086fd41d93f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 46ef9d29cb2b77aba28aa506e172db65a50b3a9e65bd08da47fe7e212e6a1112
signed: "no"
smoke_command: make smoke
smoke_sha: 44b75665cb62bdc46ae46e17f4d9663483e8940a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 44b75665cb62bdc46ae46e17f4d9663483e8940a, exit 0. The full output is gate.log, sha256 46ef9d29cb2b77aba28aa506e172db65a50b3a9e65bd08da47fe7e212e6a1112. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	15.390s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	63.447s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	78.181s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	63.521s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	67.499s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	69.479s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	66.833s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.246s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.299s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.338s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	75.341s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.458s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.830s
ok  	github.com/GermanDZ/software-factory/internal/items	2.288s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.277s
ok  	github.com/GermanDZ/software-factory/internal/runner	101.829s
ok  	github.com/GermanDZ/software-factory/internal/state	24.274s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.769s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.619s
ok  	github.com/GermanDZ/software-factory/steps	0.743s
ok  	github.com/GermanDZ/software-factory/tools/bench	38.082s
ok  	github.com/GermanDZ/software-factory/tools/process	37.884s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 44b75665cb62bdc46ae46e17f4d9663483e8940a: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
