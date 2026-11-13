---
tool: gate
command: make check
sha: d220197f1766a019faffea07d5dcecbf385770d6
result: pass
exit: 0
tree: 59f27f31ff7b4f9e387afdb495aa4ad279a47b87
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 96b84114a6b091f2243d3812d2b2535ac6b6470067e2b2e5e8b6571c962cdac0
signed: "no"
smoke_command: make smoke
smoke_sha: d220197f1766a019faffea07d5dcecbf385770d6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at d220197f1766a019faffea07d5dcecbf385770d6, exit 0. The full output is gate.log, sha256 96b84114a6b091f2243d3812d2b2535ac6b6470067e2b2e5e8b6571c962cdac0. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	279.563s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.193s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.178s
ok  	github.com/GermanDZ/software-factory/internal/items	0.826s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.187s
ok  	github.com/GermanDZ/software-factory/internal/runner	63.400s
ok  	github.com/GermanDZ/software-factory/internal/state	56.230s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.483s
ok  	github.com/GermanDZ/software-factory/steps	0.146s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.580s
ok  	github.com/GermanDZ/software-factory/tools/process	2.638s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d220197f1766a019faffea07d5dcecbf385770d6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
