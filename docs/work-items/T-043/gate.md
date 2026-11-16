---
tool: gate
command: make check
sha: acb13999d6394f2c8376b74fcc8e10f8cb88b10e
result: pass
exit: 0
tree: 70ae4d7c9e14f7d73abff0a7e9d79c07c4df7fbd
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e90df309b4e75f5d808de987340c8b792620923c6730979cb035b486e845ec17
signed: "no"
smoke_command: make smoke
smoke_sha: acb13999d6394f2c8376b74fcc8e10f8cb88b10e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at acb13999d6394f2c8376b74fcc8e10f8cb88b10e, exit 0. The full output is gate.log, sha256 e90df309b4e75f5d808de987340c8b792620923c6730979cb035b486e845ec17. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	266.642s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.332s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.999s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.302s
ok  	github.com/GermanDZ/software-factory/internal/items	1.001s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.325s
ok  	github.com/GermanDZ/software-factory/internal/runner	89.822s
ok  	github.com/GermanDZ/software-factory/internal/state	64.320s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.529s
ok  	github.com/GermanDZ/software-factory/steps	0.267s
ok  	github.com/GermanDZ/software-factory/tools/bench	22.526s
ok  	github.com/GermanDZ/software-factory/tools/process	17.244s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at acb13999d6394f2c8376b74fcc8e10f8cb88b10e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
