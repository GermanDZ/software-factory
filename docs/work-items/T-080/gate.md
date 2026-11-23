---
tool: gate
command: make check
sha: 12fd217475fcda7c47dadb8a085f95c924040bed
result: pass
exit: 0
tree: 8493c61c12bf8b8495791347af0715e3c3e838d7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 19cd98a92816ebac15d08fa2dcac6c553d26a3c0cf42d7892512967ce3487384
signed: "no"
smoke_command: make smoke
smoke_sha: 12fd217475fcda7c47dadb8a085f95c924040bed
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 12fd217475fcda7c47dadb8a085f95c924040bed, exit 0. The full output is gate.log, sha256 19cd98a92816ebac15d08fa2dcac6c553d26a3c0cf42d7892512967ce3487384. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	126.160s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	124.051s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	136.752s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	113.729s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	119.721s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.274s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.235s
ok  	github.com/GermanDZ/software-factory/internal/brief	15.093s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	121.579s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	5.463s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.720s
ok  	github.com/GermanDZ/software-factory/internal/items	3.638s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.274s
ok  	github.com/GermanDZ/software-factory/internal/product	1.127s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	229.784s
ok  	github.com/GermanDZ/software-factory/internal/state	57.177s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.091s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.249s
ok  	github.com/GermanDZ/software-factory/steps	1.516s
ok  	github.com/GermanDZ/software-factory/tools/bench	73.103s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	137.705s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	96.192s
ok  	github.com/GermanDZ/software-factory/tools/smoke	11.278s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 12fd217475fcda7c47dadb8a085f95c924040bed: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
