---
tool: gate
command: make check
sha: 5a709f60d2946e968ecdcedf02288bb42d56c207
result: pass
exit: 0
tree: 687930961350c1984666c2cc943c3b5551d7aa7e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 9526bf1c595bd5756472c7507d681eff0c3359fb9c4a4e726d3dd81ad9069463
signed: "no"
smoke_command: make smoke
smoke_sha: 5a709f60d2946e968ecdcedf02288bb42d56c207
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 5a709f60d2946e968ecdcedf02288bb42d56c207, exit 0. The full output is gate.log, sha256 9526bf1c595bd5756472c7507d681eff0c3359fb9c4a4e726d3dd81ad9069463. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	53.284s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	48.826s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	26.527s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	38.316s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.251s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.220s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.854s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.236s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.456s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.199s
ok  	github.com/GermanDZ/software-factory/internal/items	0.619s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.308s
ok  	github.com/GermanDZ/software-factory/internal/product	0.534s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	114.737s
ok  	github.com/GermanDZ/software-factory/internal/state	40.963s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.804s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.680s
ok  	github.com/GermanDZ/software-factory/steps	0.395s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.985s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	25.644s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.638s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.139s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.119s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.131s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5a709f60d2946e968ecdcedf02288bb42d56c207: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
