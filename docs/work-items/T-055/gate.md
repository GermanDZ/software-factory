---
tool: gate
command: make check
sha: fa337fd827d309dab37ed9b2b915fbc8586c7adf
result: pass
exit: 0
tree: 7d813c76d95de010e32859eee42a8ed1117b30c0
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a94f35e472b78a36c2046201beb611399a6f9098693a2826ae19f61b525f3ca7
signed: "no"
smoke_command: make smoke
smoke_sha: fa337fd827d309dab37ed9b2b915fbc8586c7adf
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at fa337fd827d309dab37ed9b2b915fbc8586c7adf, exit 0. The full output is gate.log, sha256 a94f35e472b78a36c2046201beb611399a6f9098693a2826ae19f61b525f3ca7. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	286.455s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.325s
ok  	github.com/GermanDZ/software-factory/internal/brief	13.741s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.793s
ok  	github.com/GermanDZ/software-factory/internal/items	0.984s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.322s
ok  	github.com/GermanDZ/software-factory/internal/runner	102.166s
ok  	github.com/GermanDZ/software-factory/internal/state	98.453s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.508s
ok  	github.com/GermanDZ/software-factory/steps	0.244s
ok  	github.com/GermanDZ/software-factory/tools/bench	23.075s
ok  	github.com/GermanDZ/software-factory/tools/process	18.225s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at fa337fd827d309dab37ed9b2b915fbc8586c7adf: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
