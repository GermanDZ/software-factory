---
tool: gate
command: make check
sha: efa7676746d03ebf26996146ca40c9f38dd1a1aa
result: pass
exit: 0
tree: b6b08a36f1e0ff623b87408ca0f8213112cecc10
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7522fc622a28b30fb2775a7dee13adf52ea07e7a19242a7cc35ef442aaec467a
signed: "no"
smoke_command: make smoke
smoke_sha: efa7676746d03ebf26996146ca40c9f38dd1a1aa
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at efa7676746d03ebf26996146ca40c9f38dd1a1aa, exit 0. The full output is gate.log, sha256 7522fc622a28b30fb2775a7dee13adf52ea07e7a19242a7cc35ef442aaec467a. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	204.542s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.418s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.090s
ok  	github.com/GermanDZ/software-factory/internal/items	1.059s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.414s
ok  	github.com/GermanDZ/software-factory/internal/runner	57.417s
ok  	github.com/GermanDZ/software-factory/internal/state	50.818s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.677s
ok  	github.com/GermanDZ/software-factory/steps	0.266s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.681s
ok  	github.com/GermanDZ/software-factory/tools/process	3.217s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at efa7676746d03ebf26996146ca40c9f38dd1a1aa: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
