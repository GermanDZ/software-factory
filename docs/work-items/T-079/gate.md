---
tool: gate
command: make check
sha: e56a045ee8bf7370321c6c325128ed76bb3da012
result: pass
exit: 0
tree: 5c2876072ba9ac2bf03f5a2d8ca54317e10bd513
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 455df1a0abd2a7c0b347517dad3f420256a93500de7c206900b4d67ae038bd64
signed: "no"
smoke_command: make smoke
smoke_sha: e56a045ee8bf7370321c6c325128ed76bb3da012
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e56a045ee8bf7370321c6c325128ed76bb3da012, exit 0. The full output is gate.log, sha256 455df1a0abd2a7c0b347517dad3f420256a93500de7c206900b4d67ae038bd64. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	105.669s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	101.119s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	112.485s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	106.198s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	98.471s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.135s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.112s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.040s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	104.464s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	4.088s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.600s
ok  	github.com/GermanDZ/software-factory/internal/items	3.011s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.236s
ok  	github.com/GermanDZ/software-factory/internal/product	1.118s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	218.262s
ok  	github.com/GermanDZ/software-factory/internal/state	62.959s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.701s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.008s
ok  	github.com/GermanDZ/software-factory/steps	1.073s
ok  	github.com/GermanDZ/software-factory/tools/bench	68.627s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	140.365s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	76.251s
ok  	github.com/GermanDZ/software-factory/tools/smoke	9.559s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e56a045ee8bf7370321c6c325128ed76bb3da012: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
