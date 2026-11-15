---
tool: gate
command: make check
sha: 51a9aada9b3f5640ba2323c7ce6de1b304e58c71
result: pass
exit: 0
tree: 0652e9fe53b0da53f33e58ad5ee37ebc589411b6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 6cdce58732fc9eb35198dd859b40a98766cfdb792d84dcfb078b9e9ebb411976
signed: "no"
smoke_command: make smoke
smoke_sha: 51a9aada9b3f5640ba2323c7ce6de1b304e58c71
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 51a9aada9b3f5640ba2323c7ce6de1b304e58c71, exit 0. The full output is gate.log, sha256 6cdce58732fc9eb35198dd859b40a98766cfdb792d84dcfb078b9e9ebb411976. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	239.359s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.453s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.424s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	22.996s
ok  	github.com/GermanDZ/software-factory/internal/items	1.104s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.410s
ok  	github.com/GermanDZ/software-factory/internal/runner	89.968s
ok  	github.com/GermanDZ/software-factory/internal/state	68.293s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.534s
ok  	github.com/GermanDZ/software-factory/steps	0.310s
ok  	github.com/GermanDZ/software-factory/tools/bench	20.754s
ok  	github.com/GermanDZ/software-factory/tools/process	4.609s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 51a9aada9b3f5640ba2323c7ce6de1b304e58c71: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
