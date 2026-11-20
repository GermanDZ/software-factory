---
tool: gate
command: make check
sha: 20f6ba95cf3b9c3e3606f2ab05a90a862da25326
result: pass
exit: 0
tree: 597adb3c3b4fa270427aed80b498a2263f1e8d46
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a98b396b4bdc9ca4f0877ed169e0a003194af32ef280257795a0f33fbfe910d7
signed: "no"
smoke_command: make smoke
smoke_sha: 20f6ba95cf3b9c3e3606f2ab05a90a862da25326
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 20f6ba95cf3b9c3e3606f2ab05a90a862da25326, exit 0. The full output is gate.log, sha256 a98b396b4bdc9ca4f0877ed169e0a003194af32ef280257795a0f33fbfe910d7. The last 23 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	34.450s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	115.417s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	123.980s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	118.901s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	104.171s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	102.556s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	43.273s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.248s
ok  	github.com/GermanDZ/software-factory/internal/brief	31.527s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	103.881s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.452s
ok  	github.com/GermanDZ/software-factory/internal/items	2.271s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.243s
ok  	github.com/GermanDZ/software-factory/internal/runner	116.124s
ok  	github.com/GermanDZ/software-factory/internal/state	79.595s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.960s
ok  	github.com/GermanDZ/software-factory/steps	0.386s
ok  	github.com/GermanDZ/software-factory/tools/bench	38.587s
ok  	github.com/GermanDZ/software-factory/tools/process	34.703s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 20f6ba95cf3b9c3e3606f2ab05a90a862da25326: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
