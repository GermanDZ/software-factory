---
tool: gate
command: make check
sha: a8035f900bd057f9dc2b4bfe25d695fff6ace31c
result: pass
exit: 0
tree: 42f6d11c720798c3cbf21c1a2a64bd9a044e1ff3
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: dae497c8d562d703fbd60474ae0b8d098729a8d2a0888d9e84061fc7c3bdcbc3
signed: "no"
smoke_command: make smoke
smoke_sha: a8035f900bd057f9dc2b4bfe25d695fff6ace31c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at a8035f900bd057f9dc2b4bfe25d695fff6ace31c, exit 0. The full output is gate.log, sha256 dae497c8d562d703fbd60474ae0b8d098729a8d2a0888d9e84061fc7c3bdcbc3. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	190.003s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.348s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.087s
ok  	github.com/GermanDZ/software-factory/internal/items	0.956s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.335s
ok  	github.com/GermanDZ/software-factory/internal/runner	37.888s
ok  	github.com/GermanDZ/software-factory/internal/state	47.298s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.642s
ok  	github.com/GermanDZ/software-factory/steps	0.284s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.217s
ok  	github.com/GermanDZ/software-factory/tools/process	3.008s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a8035f900bd057f9dc2b4bfe25d695fff6ace31c: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
