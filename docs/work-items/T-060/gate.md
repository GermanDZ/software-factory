---
tool: gate
command: make check
sha: b93ddcf4bb4f14f9f5392eab2912a92556e56bef
result: pass
exit: 0
tree: 41a7cf4efc857174f9975aed82d541f96ff0461d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 46b0a3a38d599e9216bdea25f59a42f4d2804c6329ee05510c5bc2fe1851ee4e
signed: "no"
smoke_command: make smoke
smoke_sha: b93ddcf4bb4f14f9f5392eab2912a92556e56bef
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at b93ddcf4bb4f14f9f5392eab2912a92556e56bef, exit 0. The full output is gate.log, sha256 46b0a3a38d599e9216bdea25f59a42f4d2804c6329ee05510c5bc2fe1851ee4e. The last 16 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	231.729s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.229s
ok  	github.com/GermanDZ/software-factory/internal/brief	18.364s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	96.599s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.960s
ok  	github.com/GermanDZ/software-factory/internal/items	1.633s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.225s
ok  	github.com/GermanDZ/software-factory/internal/runner	127.395s
ok  	github.com/GermanDZ/software-factory/internal/state	78.058s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.844s
ok  	github.com/GermanDZ/software-factory/steps	0.414s
ok  	github.com/GermanDZ/software-factory/tools/bench	74.079s
ok  	github.com/GermanDZ/software-factory/tools/process	71.972s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at b93ddcf4bb4f14f9f5392eab2912a92556e56bef: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
