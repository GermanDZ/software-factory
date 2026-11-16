---
tool: gate
command: make check
sha: 4ac1d044a72eb00b1a8af2dd965524ba01cd9903
result: pass
exit: 0
tree: 7eada2ce3cd0620415d253f7ea97d63be00ba346
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f6bd825ec2de129d9656a5849dac36c0424baa7a5f96bc0ae6cf7efda98af0d1
signed: "no"
smoke_command: make smoke
smoke_sha: 4ac1d044a72eb00b1a8af2dd965524ba01cd9903
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 4ac1d044a72eb00b1a8af2dd965524ba01cd9903, exit 0. The full output is gate.log, sha256 f6bd825ec2de129d9656a5849dac36c0424baa7a5f96bc0ae6cf7efda98af0d1. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	267.741s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.445s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.998s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	24.002s
ok  	github.com/GermanDZ/software-factory/internal/items	1.085s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.420s
ok  	github.com/GermanDZ/software-factory/internal/runner	89.213s
ok  	github.com/GermanDZ/software-factory/internal/state	64.223s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.495s
ok  	github.com/GermanDZ/software-factory/steps	0.257s
ok  	github.com/GermanDZ/software-factory/tools/bench	22.137s
ok  	github.com/GermanDZ/software-factory/tools/process	17.093s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4ac1d044a72eb00b1a8af2dd965524ba01cd9903: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
