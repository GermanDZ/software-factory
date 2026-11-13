---
tool: gate
command: make check
sha: 9a6d2288448856b514c636a317db0b94f222ead6
result: pass
exit: 0
tree: eacae62d58e0405edd73c3092511ffdd2e88c943
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ea02f946e7b19ac3eb26a5bc6402ce678e5fee66c829caff05e3b3454f087ef5
signed: "no"
smoke_command: make smoke
smoke_sha: 9a6d2288448856b514c636a317db0b94f222ead6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 9a6d2288448856b514c636a317db0b94f222ead6, exit 0. The full output is gate.log, sha256 ea02f946e7b19ac3eb26a5bc6402ce678e5fee66c829caff05e3b3454f087ef5. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	210.102s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.248s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.603s
ok  	github.com/GermanDZ/software-factory/internal/items	0.912s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.238s
ok  	github.com/GermanDZ/software-factory/internal/runner	42.429s
ok  	github.com/GermanDZ/software-factory/internal/state	53.235s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.495s
ok  	github.com/GermanDZ/software-factory/steps	0.344s
ok  	github.com/GermanDZ/software-factory/tools/bench	19.222s
ok  	github.com/GermanDZ/software-factory/tools/process	3.080s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 9a6d2288448856b514c636a317db0b94f222ead6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
