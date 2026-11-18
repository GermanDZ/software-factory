---
tool: gate
command: make check
sha: a8a7f06629b862bf98625c9fc68db76f3f6d3c8e
result: pass
exit: 0
tree: 410a90836e7e458faf52be393b997114f1e7da0a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 936dbccc21b0620d1aa4414ed33c713b2660219cc64e0195af88eb8bf27d7089
signed: "no"
smoke_command: make smoke
smoke_sha: a8a7f06629b862bf98625c9fc68db76f3f6d3c8e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at a8a7f06629b862bf98625c9fc68db76f3f6d3c8e, exit 0. The full output is gate.log, sha256 936dbccc21b0620d1aa4414ed33c713b2660219cc64e0195af88eb8bf27d7089. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	275.815s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.213s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.874s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.279s
ok  	github.com/GermanDZ/software-factory/internal/items	0.832s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.207s
ok  	github.com/GermanDZ/software-factory/internal/runner	89.909s
ok  	github.com/GermanDZ/software-factory/internal/state	63.890s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.511s
ok  	github.com/GermanDZ/software-factory/steps	0.274s
ok  	github.com/GermanDZ/software-factory/tools/bench	22.715s
ok  	github.com/GermanDZ/software-factory/tools/process	17.269s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a8a7f06629b862bf98625c9fc68db76f3f6d3c8e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
