---
tool: gate
command: make check
sha: 5b1e8bd51e00029ec8533964543d075eb312bcbb
result: pass
exit: 0
tree: 71fe53ce5a75ac6758d54fc52761a7f03397323d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 45a27adf2295f9f7fa592669e59c41c950fca958a186e73dc87c07dcfa641cb9
signed: "no"
smoke_command: make smoke
smoke_sha: 5b1e8bd51e00029ec8533964543d075eb312bcbb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 5b1e8bd51e00029ec8533964543d075eb312bcbb, exit 0. The full output is gate.log, sha256 45a27adf2295f9f7fa592669e59c41c950fca958a186e73dc87c07dcfa641cb9. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	302.585s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.466s
ok  	github.com/GermanDZ/software-factory/internal/brief	21.035s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	34.669s
ok  	github.com/GermanDZ/software-factory/internal/items	1.024s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.358s
ok  	github.com/GermanDZ/software-factory/internal/runner	102.011s
ok  	github.com/GermanDZ/software-factory/internal/state	97.434s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.565s
ok  	github.com/GermanDZ/software-factory/steps	0.154s
ok  	github.com/GermanDZ/software-factory/tools/bench	24.710s
ok  	github.com/GermanDZ/software-factory/tools/process	26.210s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5b1e8bd51e00029ec8533964543d075eb312bcbb: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
