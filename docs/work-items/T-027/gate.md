---
tool: gate
command: make check
sha: 656f743a9d6ae9306d9521c06ddd7d2126c8109a
result: pass
exit: 0
tree: 9a9c1a6a736db353951b4a08092a38edf434b20e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ba7de32df8a2fc8a6b10418a9dcad88708bb7d575b5639d64fe705139b2cfd7a
signed: "no"
smoke_command: make smoke
smoke_sha: 656f743a9d6ae9306d9521c06ddd7d2126c8109a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 656f743a9d6ae9306d9521c06ddd7d2126c8109a, exit 0. The full output is gate.log, sha256 ba7de32df8a2fc8a6b10418a9dcad88708bb7d575b5639d64fe705139b2cfd7a. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	196.103s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.135s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.459s
ok  	github.com/GermanDZ/software-factory/internal/items	0.793s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.122s
ok  	github.com/GermanDZ/software-factory/internal/runner	36.362s
ok  	github.com/GermanDZ/software-factory/internal/state	47.076s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.416s
ok  	github.com/GermanDZ/software-factory/steps	0.141s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.412s
ok  	github.com/GermanDZ/software-factory/tools/process	2.901s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 656f743a9d6ae9306d9521c06ddd7d2126c8109a: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
