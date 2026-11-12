---
tool: gate
command: make check
sha: 103d504010fa550e3f8d1f789eb06a0118533b77
result: pass
exit: 0
tree: 520398eb993400df83badbe74ffeb09748a85207
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 135bb8c56d900e682e4a136355d8b46f1ca66eac0a6d925f16282733af63724c
signed: "no"
smoke_command: make smoke
smoke_sha: 103d504010fa550e3f8d1f789eb06a0118533b77
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 103d504010fa550e3f8d1f789eb06a0118533b77, exit 0. The full output is gate.log, sha256 135bb8c56d900e682e4a136355d8b46f1ca66eac0a6d925f16282733af63724c. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	163.807s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.131s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.012s
ok  	github.com/GermanDZ/software-factory/internal/items	0.808s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.129s
ok  	github.com/GermanDZ/software-factory/internal/runner	24.704s
ok  	github.com/GermanDZ/software-factory/internal/state	38.758s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.420s
ok  	github.com/GermanDZ/software-factory/steps	0.173s
ok  	github.com/GermanDZ/software-factory/tools/bench	18.124s
ok  	github.com/GermanDZ/software-factory/tools/process	3.217s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 103d504010fa550e3f8d1f789eb06a0118533b77: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
