---
tool: gate
command: make check
sha: 6e08a033f4a5cf63d088e7fe0e702a70e1dbcb5b
result: pass
exit: 0
tree: b863066d7e68ff3607c6b6fc35b96df9f50cc0fa
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1fb9079aa056274a4cd55167428c28b42e09e348079711e1a8411d3781467ad5
signed: "no"
smoke_command: make smoke
smoke_sha: 6e08a033f4a5cf63d088e7fe0e702a70e1dbcb5b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 6e08a033f4a5cf63d088e7fe0e702a70e1dbcb5b, exit 0. The full output is gate.log, sha256 1fb9079aa056274a4cd55167428c28b42e09e348079711e1a8411d3781467ad5. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	221.325s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.289s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.219s
ok  	github.com/GermanDZ/software-factory/internal/items	0.902s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.249s
ok  	github.com/GermanDZ/software-factory/internal/runner	67.915s
ok  	github.com/GermanDZ/software-factory/internal/state	59.464s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.493s
ok  	github.com/GermanDZ/software-factory/steps	0.142s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.332s
ok  	github.com/GermanDZ/software-factory/tools/process	4.191s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6e08a033f4a5cf63d088e7fe0e702a70e1dbcb5b: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
