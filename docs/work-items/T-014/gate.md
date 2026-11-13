---
tool: gate
command: make check
sha: 186b819f3ce43a13ab13d17edfa3c8a329aa21da
result: pass
exit: 0
tree: 7e08fca83821f54b077621c8274aaef480f68b92
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 463fcd2dec96ee2f5d49c17970ed7fc50e3ed7c08a659e4777abcdf67dc88172
signed: "no"
smoke_command: make smoke
smoke_sha: 186b819f3ce43a13ab13d17edfa3c8a329aa21da
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 186b819f3ce43a13ab13d17edfa3c8a329aa21da, exit 0. The full output is gate.log, sha256 463fcd2dec96ee2f5d49c17970ed7fc50e3ed7c08a659e4777abcdf67dc88172. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	203.177s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.139s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.219s
ok  	github.com/GermanDZ/software-factory/internal/items	0.762s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.133s
ok  	github.com/GermanDZ/software-factory/internal/runner	48.433s
ok  	github.com/GermanDZ/software-factory/internal/state	49.611s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.548s
ok  	github.com/GermanDZ/software-factory/steps	0.296s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.102s
ok  	github.com/GermanDZ/software-factory/tools/process	3.186s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 186b819f3ce43a13ab13d17edfa3c8a329aa21da: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
