---
tool: gate
command: make check
sha: f8e38f0bec0642ee8b74205c9a1b79735effa580
result: pass
exit: 0
tree: 142ade9c2e77cb5368521e8a242d30e0688b5438
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cdad0d7d42277dceeeededee87c59bbe781fabff8af776e6a13c731b9e4d478c
signed: "no"
smoke_command: make smoke
smoke_sha: f8e38f0bec0642ee8b74205c9a1b79735effa580
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at f8e38f0bec0642ee8b74205c9a1b79735effa580, exit 0. The full output is gate.log, sha256 cdad0d7d42277dceeeededee87c59bbe781fabff8af776e6a13c731b9e4d478c. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	263.319s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.389s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.713s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	22.695s
ok  	github.com/GermanDZ/software-factory/internal/items	0.962s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.335s
ok  	github.com/GermanDZ/software-factory/internal/runner	87.910s
ok  	github.com/GermanDZ/software-factory/internal/state	63.103s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.505s
ok  	github.com/GermanDZ/software-factory/steps	0.273s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.838s
ok  	github.com/GermanDZ/software-factory/tools/process	6.984s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f8e38f0bec0642ee8b74205c9a1b79735effa580: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
