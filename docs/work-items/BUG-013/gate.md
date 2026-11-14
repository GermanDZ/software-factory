---
tool: gate
command: make check
sha: 6190a66126af0096a8b7138076d10a3cb5034a4e
result: pass
exit: 0
tree: 134f0525c87262c4be3f607294c303b7c629705a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 04e652c773436b6732744f4ab49fdb4c8e810f0ee76ab46d8dcf11ce47e13ebd
signed: "no"
smoke_command: make smoke
smoke_sha: 6190a66126af0096a8b7138076d10a3cb5034a4e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 6190a66126af0096a8b7138076d10a3cb5034a4e, exit 0. The full output is gate.log, sha256 04e652c773436b6732744f4ab49fdb4c8e810f0ee76ab46d8dcf11ce47e13ebd. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	218.486s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.249s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.896s
ok  	github.com/GermanDZ/software-factory/internal/items	0.953s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.236s
ok  	github.com/GermanDZ/software-factory/internal/runner	68.724s
ok  	github.com/GermanDZ/software-factory/internal/state	60.731s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.549s
ok  	github.com/GermanDZ/software-factory/steps	0.335s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.039s
ok  	github.com/GermanDZ/software-factory/tools/process	3.897s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6190a66126af0096a8b7138076d10a3cb5034a4e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
