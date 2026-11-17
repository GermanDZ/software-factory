---
tool: gate
command: make check
sha: d0d03f305340a5a97528408bb26ec974c7274404
result: pass
exit: 0
tree: 1bedb6f173cc3dfa9920b86a829eaed7806c1d53
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 503170af44cf24d0d36920089e532eacb509077ca83d3c89ea9c7e2b384c7378
signed: "no"
smoke_command: make smoke
smoke_sha: d0d03f305340a5a97528408bb26ec974c7274404
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at d0d03f305340a5a97528408bb26ec974c7274404, exit 0. The full output is gate.log, sha256 503170af44cf24d0d36920089e532eacb509077ca83d3c89ea9c7e2b384c7378. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	278.300s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.399s
ok  	github.com/GermanDZ/software-factory/internal/brief	20.009s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.835s
ok  	github.com/GermanDZ/software-factory/internal/items	0.954s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.353s
ok  	github.com/GermanDZ/software-factory/internal/runner	91.645s
ok  	github.com/GermanDZ/software-factory/internal/state	91.494s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.519s
ok  	github.com/GermanDZ/software-factory/steps	0.288s
ok  	github.com/GermanDZ/software-factory/tools/bench	23.541s
ok  	github.com/GermanDZ/software-factory/tools/process	18.719s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d0d03f305340a5a97528408bb26ec974c7274404: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
