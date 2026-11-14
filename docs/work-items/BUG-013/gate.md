---
tool: gate
command: make check
sha: ac8181f9fd335c86b216677154c86a123850c027
result: pass
exit: 0
tree: 861becb5ea08f5ff3fc3a5a6b52a6728fa9b69c9
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1bb01ba1192523292dfcf0895bf5122de128b9e2ce678eb6cb79edbe5d42e393
signed: "no"
smoke_command: make smoke
smoke_sha: ac8181f9fd335c86b216677154c86a123850c027
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ac8181f9fd335c86b216677154c86a123850c027, exit 0. The full output is gate.log, sha256 1bb01ba1192523292dfcf0895bf5122de128b9e2ce678eb6cb79edbe5d42e393. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	224.101s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.116s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.883s
ok  	github.com/GermanDZ/software-factory/internal/items	1.351s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.113s
ok  	github.com/GermanDZ/software-factory/internal/runner	67.605s
ok  	github.com/GermanDZ/software-factory/internal/state	60.916s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.751s
ok  	github.com/GermanDZ/software-factory/steps	0.150s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.160s
ok  	github.com/GermanDZ/software-factory/tools/process	5.004s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ac8181f9fd335c86b216677154c86a123850c027: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
