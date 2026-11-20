---
tool: gate
command: make check
sha: c59720491da486eb7fa06b8da98a499502ebc224
result: pass
exit: 0
tree: f263ab7b0da49deb5a94bad5f01ae18109045491
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: aab7f3defb3a3d88bb4795aa21d6c4ed87b0f10aa4f6ebc62f4905da5bfb227d
signed: "no"
smoke_command: make smoke
smoke_sha: c59720491da486eb7fa06b8da98a499502ebc224
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at c59720491da486eb7fa06b8da98a499502ebc224, exit 0. The full output is gate.log, sha256 aab7f3defb3a3d88bb4795aa21d6c4ed87b0f10aa4f6ebc62f4905da5bfb227d. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	8.555s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	67.335s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	79.242s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	70.995s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	67.900s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	66.453s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	41.746s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.160s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.122s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.284s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	70.821s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.043s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.188s
ok  	github.com/GermanDZ/software-factory/internal/items	3.084s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.188s
ok  	github.com/GermanDZ/software-factory/internal/runner	81.094s
ok  	github.com/GermanDZ/software-factory/internal/state	35.777s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.543s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.648s
ok  	github.com/GermanDZ/software-factory/steps	0.196s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.566s
ok  	github.com/GermanDZ/software-factory/tools/process	31.430s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at c59720491da486eb7fa06b8da98a499502ebc224: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
