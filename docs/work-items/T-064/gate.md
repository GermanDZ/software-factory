---
tool: gate
command: make check
sha: fa17c214dd1152d707fa8f4122847bfec28cfbac
result: pass
exit: 0
tree: ec0712bea14fd1437fd86e457bc1b1f837fb71ed
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ba35d5ea8ec43928b689474bdc50b2d8df88aa54ff832b8bc02a67eae39a0b52
signed: "no"
smoke_command: make smoke
smoke_sha: fa17c214dd1152d707fa8f4122847bfec28cfbac
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at fa17c214dd1152d707fa8f4122847bfec28cfbac, exit 0. The full output is gate.log, sha256 ba35d5ea8ec43928b689474bdc50b2d8df88aa54ff832b8bc02a67eae39a0b52. The last 27 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	12.092s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	71.726s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	88.102s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	77.689s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	75.348s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	71.543s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	42.564s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.237s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.265s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.813s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	81.694s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.304s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.977s
ok  	github.com/GermanDZ/software-factory/internal/items	3.172s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.244s
ok  	github.com/GermanDZ/software-factory/internal/runner	90.348s
ok  	github.com/GermanDZ/software-factory/internal/state	43.861s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.792s
ok  	github.com/GermanDZ/software-factory/steps	0.310s
ok  	github.com/GermanDZ/software-factory/tools/bench	31.841s
ok  	github.com/GermanDZ/software-factory/tools/process	37.697s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at fa17c214dd1152d707fa8f4122847bfec28cfbac: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
