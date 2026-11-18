---
tool: gate
command: make check
sha: 5ac36c907601838164fe6083792722a93866a3e2
result: pass
exit: 0
tree: 12794600d61556f952e6bad91938894e901898e8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7dbba6363ae3a9d05f24c955a33ecc82be21d626a61b7f3293f0dfd6e9abcac6
signed: "no"
smoke_command: make smoke
smoke_sha: 5ac36c907601838164fe6083792722a93866a3e2
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 5ac36c907601838164fe6083792722a93866a3e2, exit 0. The full output is gate.log, sha256 7dbba6363ae3a9d05f24c955a33ecc82be21d626a61b7f3293f0dfd6e9abcac6. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	299.815s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.350s
ok  	github.com/GermanDZ/software-factory/internal/brief	20.213s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	34.001s
ok  	github.com/GermanDZ/software-factory/internal/items	1.042s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.325s
ok  	github.com/GermanDZ/software-factory/internal/runner	103.995s
ok  	github.com/GermanDZ/software-factory/internal/state	97.451s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.533s
ok  	github.com/GermanDZ/software-factory/steps	0.320s
ok  	github.com/GermanDZ/software-factory/tools/bench	24.480s
ok  	github.com/GermanDZ/software-factory/tools/process	24.864s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5ac36c907601838164fe6083792722a93866a3e2: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
