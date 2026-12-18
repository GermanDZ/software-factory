---
tool: gate
command: make check
sha: 134ada7dbc9a5720b84251956044da738b5072a6
result: fail
exit: 2
tree: fbc5a1a1b13fe86e3ef23a03a4c134ff13274099
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 087e593022c857fe56a570d09068eb9dff30850b4aa1acc10eebfe80ea1f11ba
signed: "no"
smoke_command: make smoke
smoke_sha: 134ada7dbc9a5720b84251956044da738b5072a6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at 134ada7dbc9a5720b84251956044da738b5072a6, exit 2. The full output is gate.log, sha256 087e593022c857fe56a570d09068eb9dff30850b4aa1acc10eebfe80ea1f11ba. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	45.825s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	63.533s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.060s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.015s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.122s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	20.199s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.209s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.856s
ok  	github.com/GermanDZ/software-factory/internal/items	0.335s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.137s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	131.989s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.037s
ok  	github.com/GermanDZ/software-factory/internal/state	51.589s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.625s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.868s
ok  	github.com/GermanDZ/software-factory/steps	0.145s
ok  	github.com/GermanDZ/software-factory/tools/bench	13.678s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.622s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.416s
ok  	github.com/GermanDZ/software-factory/tools/process	56.007s
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.860s
ok  	github.com/GermanDZ/software-factory/tools/stage	21.336s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.538s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
make: *** [test-race] Terminated: 15
```

## Smoke

`make smoke` at 134ada7dbc9a5720b84251956044da738b5072a6: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
