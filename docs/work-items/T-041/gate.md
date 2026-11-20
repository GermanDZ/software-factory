---
tool: gate
command: make check
sha: 0b481cd085a073532efb16fe52349c67138fef41
result: pass
exit: 0
tree: 4107105519f0b31b8d4126f12d416732dbfc5aa5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 4a4c5ffaa560de334e64d11548a7982077c1ca9a5cb1fe7303df08fc38e339d1
signed: "no"
smoke_command: make smoke
smoke_sha: 0b481cd085a073532efb16fe52349c67138fef41
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0b481cd085a073532efb16fe52349c67138fef41, exit 0. The full output is gate.log, sha256 4a4c5ffaa560de334e64d11548a7982077c1ca9a5cb1fe7303df08fc38e339d1. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	16.228s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	60.855s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	77.884s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	70.965s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	68.891s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	69.908s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	57.971s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.548s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.234s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.684s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	76.040s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.205s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.850s
ok  	github.com/GermanDZ/software-factory/internal/items	2.458s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.248s
ok  	github.com/GermanDZ/software-factory/internal/runner	110.257s
ok  	github.com/GermanDZ/software-factory/internal/state	32.440s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.844s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.813s
ok  	github.com/GermanDZ/software-factory/steps	0.527s
ok  	github.com/GermanDZ/software-factory/tools/bench	43.782s
ok  	github.com/GermanDZ/software-factory/tools/process	42.773s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0b481cd085a073532efb16fe52349c67138fef41: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
