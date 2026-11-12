---
tool: gate
command: make check
sha: f21ff6306b762f2782ebad320cb2172788810e75
result: pass
exit: 0
tree: 88b98c654f46b8c7cc88f02b62e8626d3d6fa15d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1f756d7c432f6953525d873fe10c0483730f2fb50854a058ae369346fe267f79
signed: "no"
smoke_command: make smoke
smoke_sha: f21ff6306b762f2782ebad320cb2172788810e75
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at f21ff6306b762f2782ebad320cb2172788810e75, exit 0. The full output is gate.log, sha256 1f756d7c432f6953525d873fe10c0483730f2fb50854a058ae369346fe267f79. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	200.869s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.159s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.596s
ok  	github.com/GermanDZ/software-factory/internal/items	0.933s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.155s
ok  	github.com/GermanDZ/software-factory/internal/runner	27.803s
ok  	github.com/GermanDZ/software-factory/internal/state	42.519s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.502s
ok  	github.com/GermanDZ/software-factory/steps	0.172s
ok  	github.com/GermanDZ/software-factory/tools/bench	19.075s
ok  	github.com/GermanDZ/software-factory/tools/process	3.270s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f21ff6306b762f2782ebad320cb2172788810e75: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
