---
tool: gate
command: make check
sha: 886660be3075efc7a728cac7b29ea28becf2b6be
result: pass
exit: 0
tree: 1c3a447884120c4624eebab01666641efc52f10e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 54ec91058bbba1001f6460e51b6102e4d57aaf2c9c4faaebe2735ff373753c73
signed: "no"
smoke_command: make smoke
smoke_sha: 886660be3075efc7a728cac7b29ea28becf2b6be
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 886660be3075efc7a728cac7b29ea28becf2b6be, exit 0. The full output is gate.log, sha256 54ec91058bbba1001f6460e51b6102e4d57aaf2c9c4faaebe2735ff373753c73. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	125.857s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	135.127s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	108.417s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	110.468s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.138s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.113s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.320s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	119.777s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.893s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.933s
ok  	github.com/GermanDZ/software-factory/internal/items	2.840s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.230s
ok  	github.com/GermanDZ/software-factory/internal/product	1.780s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	197.646s
ok  	github.com/GermanDZ/software-factory/internal/state	61.372s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.263s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.229s
ok  	github.com/GermanDZ/software-factory/steps	1.397s
ok  	github.com/GermanDZ/software-factory/tools/bench	59.462s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	107.343s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	57.003s
ok  	github.com/GermanDZ/software-factory/tools/smoke	9.932s
ok  	github.com/GermanDZ/software-factory/tools/stage	19.108s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 886660be3075efc7a728cac7b29ea28becf2b6be: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
