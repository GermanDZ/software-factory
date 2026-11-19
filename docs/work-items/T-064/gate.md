---
tool: gate
command: make check
sha: d8052bdbfe3872ee02e3045c16d3ddb0b82ce452
result: pass
exit: 0
tree: 11a0968c3bab3222488e4ea22f3259b3a005a442
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: eae7a40ec6744f0387be51795ea3bde3aeb8f0f2975e658e1898a73d5b098ba0
signed: "no"
smoke_command: make smoke
smoke_sha: d8052bdbfe3872ee02e3045c16d3ddb0b82ce452
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at d8052bdbfe3872ee02e3045c16d3ddb0b82ce452, exit 0. The full output is gate.log, sha256 eae7a40ec6744f0387be51795ea3bde3aeb8f0f2975e658e1898a73d5b098ba0. The last 27 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.838s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	70.612s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	83.055s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	76.140s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	71.133s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	70.053s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	35.938s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.306s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.225s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.377s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	75.368s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.423s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.795s
ok  	github.com/GermanDZ/software-factory/internal/items	2.811s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.271s
ok  	github.com/GermanDZ/software-factory/internal/runner	81.020s
ok  	github.com/GermanDZ/software-factory/internal/state	43.047s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.837s
ok  	github.com/GermanDZ/software-factory/steps	0.407s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.666s
ok  	github.com/GermanDZ/software-factory/tools/process	32.595s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d8052bdbfe3872ee02e3045c16d3ddb0b82ce452: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
