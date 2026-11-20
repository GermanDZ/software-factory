---
tool: gate
command: make check
sha: cc071688a341192de17fa83fa07ab7f12dbb4de5
result: pass
exit: 0
tree: 4211d150c096ea41efb8cb0dfa1bb222969f9051
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ff4ab15204b0bdb71de5c5aa50e5a901c109305b94f010bdfebd33a79acd2686
signed: "no"
smoke_command: make smoke
smoke_sha: cc071688a341192de17fa83fa07ab7f12dbb4de5
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at cc071688a341192de17fa83fa07ab7f12dbb4de5, exit 0. The full output is gate.log, sha256 ff4ab15204b0bdb71de5c5aa50e5a901c109305b94f010bdfebd33a79acd2686. The last 25 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	28.959s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	68.363s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	81.034s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	71.760s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	67.378s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	66.371s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	29.551s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.139s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.232s
ok  	github.com/GermanDZ/software-factory/internal/brief	21.858s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	64.692s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.903s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.897s
ok  	github.com/GermanDZ/software-factory/internal/items	2.192s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.249s
ok  	github.com/GermanDZ/software-factory/internal/runner	68.691s
ok  	github.com/GermanDZ/software-factory/internal/state	42.911s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.837s
ok  	github.com/GermanDZ/software-factory/steps	0.372s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.575s
ok  	github.com/GermanDZ/software-factory/tools/process	26.757s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at cc071688a341192de17fa83fa07ab7f12dbb4de5: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
