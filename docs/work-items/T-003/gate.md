---
tool: gate
command: make check
sha: 0b7425ca0c2f0b694441f558cc531008a642f3b7
result: pass
exit: 0
tree: ea111d9c7c35047694b810029931b975a18f93cc
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1341169a47355a0dad14e025c62585d9f68524240d2158d42eb810b5ff4d3f8a
signed: "no"
smoke_command: make smoke
smoke_sha: 0b7425ca0c2f0b694441f558cc531008a642f3b7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 78ca1aae3e3602922b01d359dc8951edf7d287d0cde6eb25c78a04c95eac93d0
---

# Gate: pass

`make check` at 0b7425ca0c2f0b694441f558cc531008a642f3b7, exit 0. The full output is gate.log, sha256 1341169a47355a0dad14e025c62585d9f68524240d2158d42eb810b5ff4d3f8a. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	186.168s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.286s
ok  	github.com/GermanDZ/software-factory/internal/brief	18.120s
ok  	github.com/GermanDZ/software-factory/internal/items	1.389s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.282s
ok  	github.com/GermanDZ/software-factory/internal/runner	33.081s
ok  	github.com/GermanDZ/software-factory/internal/state	45.237s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.767s
ok  	github.com/GermanDZ/software-factory/steps	0.350s
ok  	github.com/GermanDZ/software-factory/tools/bench	30.096s
ok  	github.com/GermanDZ/software-factory/tools/process	6.508s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0b7425ca0c2f0b694441f558cc531008a642f3b7: pass (exit 0). The full output is smoke.log, sha256 78ca1aae3e3602922b01d359dc8951edf7d287d0cde6eb25c78a04c95eac93d0. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-plan
smoke: factory next is T-1
smoke: factory brief T-1 names sf-plan T-1 A smoke item
smoke: pass
```
