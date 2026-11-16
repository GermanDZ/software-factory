---
tool: gate
command: make check
sha: eb72b28f8698d0c3c397abb644579f74b13b8fb6
result: pass
exit: 0
tree: fc69151d2a47d93b3f8be4055c8f9062316bc9be
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 591dd9049b54688029aeb24b0913a8075088d762e64b21fd82e55ed9a8f44058
signed: "no"
smoke_command: make smoke
smoke_sha: eb72b28f8698d0c3c397abb644579f74b13b8fb6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at eb72b28f8698d0c3c397abb644579f74b13b8fb6, exit 0. The full output is gate.log, sha256 591dd9049b54688029aeb24b0913a8075088d762e64b21fd82e55ed9a8f44058. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	274.427s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.370s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.194s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	25.638s
ok  	github.com/GermanDZ/software-factory/internal/items	1.072s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.370s
ok  	github.com/GermanDZ/software-factory/internal/runner	94.953s
ok  	github.com/GermanDZ/software-factory/internal/state	67.972s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.487s
ok  	github.com/GermanDZ/software-factory/steps	0.278s
ok  	github.com/GermanDZ/software-factory/tools/bench	20.468s
ok  	github.com/GermanDZ/software-factory/tools/process	7.728s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at eb72b28f8698d0c3c397abb644579f74b13b8fb6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
