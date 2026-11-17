---
tool: gate
command: make check
sha: 3aa2b009172111be4820f7e55fb502203483b255
result: pass
exit: 0
tree: c3b64d19d260aea1c2e3971aa89b04756307efcb
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 03c34fd606a09ab679522ff6366abcdb0b36d89b2ca2280e1decffed69273d1c
signed: "no"
smoke_command: make smoke
smoke_sha: 3aa2b009172111be4820f7e55fb502203483b255
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 3aa2b009172111be4820f7e55fb502203483b255, exit 0. The full output is gate.log, sha256 03c34fd606a09ab679522ff6366abcdb0b36d89b2ca2280e1decffed69273d1c. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	282.187s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.220s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.092s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.728s
ok  	github.com/GermanDZ/software-factory/internal/items	0.923s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.301s
ok  	github.com/GermanDZ/software-factory/internal/runner	90.195s
ok  	github.com/GermanDZ/software-factory/internal/state	74.078s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.579s
ok  	github.com/GermanDZ/software-factory/steps	0.269s
ok  	github.com/GermanDZ/software-factory/tools/bench	23.386s
ok  	github.com/GermanDZ/software-factory/tools/process	18.445s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3aa2b009172111be4820f7e55fb502203483b255: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
