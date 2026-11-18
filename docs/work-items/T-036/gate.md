---
tool: gate
command: make check
sha: 1bafdd494688bd57b8c69dd90e359cfa8fd2fbde
result: pass
exit: 0
tree: 28a7361eb3e1178ff4555cfd992b98e935f5403e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 86f02ea895855a7ee392d36ff998b2176821353637ab4f02e32b7b69edbd4b83
signed: "no"
smoke_command: make smoke
smoke_sha: 1bafdd494688bd57b8c69dd90e359cfa8fd2fbde
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 1bafdd494688bd57b8c69dd90e359cfa8fd2fbde, exit 0. The full output is gate.log, sha256 86f02ea895855a7ee392d36ff998b2176821353637ab4f02e32b7b69edbd4b83. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	286.946s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.254s
ok  	github.com/GermanDZ/software-factory/internal/brief	20.395s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	25.697s
ok  	github.com/GermanDZ/software-factory/internal/items	1.018s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.319s
ok  	github.com/GermanDZ/software-factory/internal/runner	102.538s
ok  	github.com/GermanDZ/software-factory/internal/state	93.938s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.504s
ok  	github.com/GermanDZ/software-factory/steps	0.247s
ok  	github.com/GermanDZ/software-factory/tools/bench	24.055s
ok  	github.com/GermanDZ/software-factory/tools/process	18.328s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 1bafdd494688bd57b8c69dd90e359cfa8fd2fbde: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
