---
tool: gate
command: make check
sha: e1c1da16f726945d8312c6a0c571653089dc2702
result: pass
exit: 0
tree: 76916eac5e2b7ace6c7ec237c3d62688eed8aa57
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5100fba09ac39906b8f684ec7f9a319787335428be4aec6db33abc93a7ec0aee
signed: "no"
smoke_command: make smoke
smoke_sha: e1c1da16f726945d8312c6a0c571653089dc2702
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e1c1da16f726945d8312c6a0c571653089dc2702, exit 0. The full output is gate.log, sha256 5100fba09ac39906b8f684ec7f9a319787335428be4aec6db33abc93a7ec0aee. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	320.968s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.298s
ok  	github.com/GermanDZ/software-factory/internal/brief	16.214s
ok  	github.com/GermanDZ/software-factory/internal/items	1.230s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.291s
ok  	github.com/GermanDZ/software-factory/internal/runner	91.622s
ok  	github.com/GermanDZ/software-factory/internal/state	102.867s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.710s
ok  	github.com/GermanDZ/software-factory/steps	0.272s
ok  	github.com/GermanDZ/software-factory/tools/bench	25.981s
ok  	github.com/GermanDZ/software-factory/tools/process	5.282s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e1c1da16f726945d8312c6a0c571653089dc2702: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
