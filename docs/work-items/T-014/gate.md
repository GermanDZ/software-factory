---
tool: gate
command: make check
sha: ecbce827d9b500cb9e7e79f80e135cbdd00e2ed7
result: pass
exit: 0
tree: dd3ef682773cacc1547556a8f24f25ae310e03c2
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a7837f73ad46fd7a3b622a6ccfc87de1ff6f9b19eb3295c21df82a2c8ce71836
signed: "no"
smoke_command: make smoke
smoke_sha: ecbce827d9b500cb9e7e79f80e135cbdd00e2ed7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ecbce827d9b500cb9e7e79f80e135cbdd00e2ed7, exit 0. The full output is gate.log, sha256 a7837f73ad46fd7a3b622a6ccfc87de1ff6f9b19eb3295c21df82a2c8ce71836. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	205.961s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.220s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.053s
ok  	github.com/GermanDZ/software-factory/internal/items	0.838s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.213s
ok  	github.com/GermanDZ/software-factory/internal/runner	44.897s
ok  	github.com/GermanDZ/software-factory/internal/state	46.441s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.400s
ok  	github.com/GermanDZ/software-factory/steps	0.329s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.005s
ok  	github.com/GermanDZ/software-factory/tools/process	2.755s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ecbce827d9b500cb9e7e79f80e135cbdd00e2ed7: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
