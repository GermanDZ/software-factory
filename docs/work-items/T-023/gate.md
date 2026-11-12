---
tool: gate
command: make check
sha: fcbf0aa9aed39240ca5c20131dfb92dec1e74928
result: pass
exit: 0
tree: 4b6bf5516d9d40f7f89db590ff26425415ce79a1
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d34c28f4b7ddcdfb22ee21441b357162125d3751fc5d6f168e7b6fd97c95889d
signed: "no"
smoke_command: make smoke
smoke_sha: fcbf0aa9aed39240ca5c20131dfb92dec1e74928
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at fcbf0aa9aed39240ca5c20131dfb92dec1e74928, exit 0. The full output is gate.log, sha256 d34c28f4b7ddcdfb22ee21441b357162125d3751fc5d6f168e7b6fd97c95889d. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	170.281s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.270s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.883s
ok  	github.com/GermanDZ/software-factory/internal/items	1.063s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.259s
ok  	github.com/GermanDZ/software-factory/internal/runner	34.299s
ok  	github.com/GermanDZ/software-factory/internal/state	43.350s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.540s
ok  	github.com/GermanDZ/software-factory/steps	0.157s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.791s
ok  	github.com/GermanDZ/software-factory/tools/process	3.154s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at fcbf0aa9aed39240ca5c20131dfb92dec1e74928: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
