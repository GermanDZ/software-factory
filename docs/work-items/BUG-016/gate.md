---
tool: gate
command: make check
sha: b6fb20559d37058d7cc0f3a936f67d6980185265
result: pass
exit: 0
tree: e4ac49ede34611abd33179479008027e7d302723
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 06792d0df3f6a7751c90949093245fce19e3857a81a8537e453fc5b04dbce1c8
signed: "no"
smoke_command: make smoke
smoke_sha: b6fb20559d37058d7cc0f3a936f67d6980185265
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at b6fb20559d37058d7cc0f3a936f67d6980185265, exit 0. The full output is gate.log, sha256 06792d0df3f6a7751c90949093245fce19e3857a81a8537e453fc5b04dbce1c8. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.319s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	70.990s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	91.353s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	77.922s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	76.967s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	67.757s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	65.380s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.258s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.228s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.121s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	82.496s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.415s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.230s
ok  	github.com/GermanDZ/software-factory/internal/items	3.171s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.242s
ok  	github.com/GermanDZ/software-factory/internal/runner	99.590s
ok  	github.com/GermanDZ/software-factory/internal/state	42.151s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.096s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.850s
ok  	github.com/GermanDZ/software-factory/steps	0.327s
ok  	github.com/GermanDZ/software-factory/tools/bench	40.825s
ok  	github.com/GermanDZ/software-factory/tools/process	55.226s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at b6fb20559d37058d7cc0f3a936f67d6980185265: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
