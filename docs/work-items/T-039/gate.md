---
tool: gate
command: make check
sha: 70de27c0e2c26ae457d81bcf946efc0f4835ea2e
result: pass
exit: 0
tree: 2177cc59f287c0b159c0330cb8030901b89a7af1
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cb197612b0f9fc98727ac9532dd8aa0c1262ae9dc80a526e4f9b2af4c59fdfe3
signed: "no"
smoke_command: make smoke
smoke_sha: 70de27c0e2c26ae457d81bcf946efc0f4835ea2e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 70de27c0e2c26ae457d81bcf946efc0f4835ea2e, exit 0. The full output is gate.log, sha256 cb197612b0f9fc98727ac9532dd8aa0c1262ae9dc80a526e4f9b2af4c59fdfe3. The last 29 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	9.854s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	59.472s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	75.147s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	67.772s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	62.295s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	71.750s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	63.108s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.147s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.226s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.079s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	75.319s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.016s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.672s
ok  	github.com/GermanDZ/software-factory/internal/items	2.630s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.252s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	105.252s
ok  	github.com/GermanDZ/software-factory/internal/state	31.135s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.544s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.833s
ok  	github.com/GermanDZ/software-factory/steps	0.653s
ok  	github.com/GermanDZ/software-factory/tools/bench	39.243s
ok  	github.com/GermanDZ/software-factory/tools/process	39.966s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 70de27c0e2c26ae457d81bcf946efc0f4835ea2e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
