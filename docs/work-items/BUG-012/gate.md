---
tool: gate
command: make check
sha: ca3cdf991605051aa04c373db63782e1e08d4d4e
result: pass
exit: 0
tree: 7c255936d08861f18adcc52698adc32c95f89743
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cadeccaefafb0eb36acdeedbea51c176537bc93db038c22f0d31f90422c2a90c
signed: "no"
smoke_command: make smoke
smoke_sha: ca3cdf991605051aa04c373db63782e1e08d4d4e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ca3cdf991605051aa04c373db63782e1e08d4d4e, exit 0. The full output is gate.log, sha256 cadeccaefafb0eb36acdeedbea51c176537bc93db038c22f0d31f90422c2a90c. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	204.371s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.227s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.173s
ok  	github.com/GermanDZ/software-factory/internal/items	0.775s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.222s
ok  	github.com/GermanDZ/software-factory/internal/runner	52.741s
ok  	github.com/GermanDZ/software-factory/internal/state	52.250s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.573s
ok  	github.com/GermanDZ/software-factory/steps	0.343s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.372s
ok  	github.com/GermanDZ/software-factory/tools/process	2.908s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ca3cdf991605051aa04c373db63782e1e08d4d4e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
