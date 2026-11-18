---
tool: gate
command: make check
sha: 5f94ce6f386866790677e517cd95767f9ad4cd61
result: pass
exit: 0
tree: c36fade32e2760a1c1aa2ed683b29704599982e2
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 093a2fa6e700bfda107146a58d9c12aa943d26ac1eac8dd6d8e629ecaa6322a7
signed: "no"
smoke_command: make smoke
smoke_sha: 5f94ce6f386866790677e517cd95767f9ad4cd61
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 5f94ce6f386866790677e517cd95767f9ad4cd61, exit 0. The full output is gate.log, sha256 093a2fa6e700bfda107146a58d9c12aa943d26ac1eac8dd6d8e629ecaa6322a7. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	131.305s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.227s
ok  	github.com/GermanDZ/software-factory/internal/brief	16.349s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	76.866s
ok  	github.com/GermanDZ/software-factory/internal/items	1.567s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.224s
ok  	github.com/GermanDZ/software-factory/internal/runner	131.766s
ok  	github.com/GermanDZ/software-factory/internal/state	65.449s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.089s
ok  	github.com/GermanDZ/software-factory/steps	0.263s
ok  	github.com/GermanDZ/software-factory/tools/bench	62.486s
ok  	github.com/GermanDZ/software-factory/tools/process	60.325s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5f94ce6f386866790677e517cd95767f9ad4cd61: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
