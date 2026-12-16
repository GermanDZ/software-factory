---
tool: gate
command: make check
sha: be2d3c945a45ac9a0fc9a679d785f6bcb3c1ce82
result: pass
exit: 0
tree: 7bcee281bea26b9616cd5bd31318731a644c5b5e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ba5a02486fc25dd3998081cd4cf735ada0bca9c228d67d13cd5792d193c1e953
signed: "no"
smoke_command: make smoke
smoke_sha: be2d3c945a45ac9a0fc9a679d785f6bcb3c1ce82
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at be2d3c945a45ac9a0fc9a679d785f6bcb3c1ce82, exit 0. The full output is gate.log, sha256 ba5a02486fc25dd3998081cd4cf735ada0bca9c228d67d13cd5792d193c1e953. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	68.008s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	61.344s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	40.835s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	73.207s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.043s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.020s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.907s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	29.404s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.013s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.320s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.488s
ok  	github.com/GermanDZ/software-factory/internal/items	0.430s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.019s
ok  	github.com/GermanDZ/software-factory/internal/product	0.405s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	189.453s
ok  	github.com/GermanDZ/software-factory/internal/state	68.356s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.122s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.993s
ok  	github.com/GermanDZ/software-factory/steps	0.266s
ok  	github.com/GermanDZ/software-factory/tools/bench	20.568s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	41.037s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	52.454s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.303s
ok  	github.com/GermanDZ/software-factory/tools/stage	11.417s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.534s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at be2d3c945a45ac9a0fc9a679d785f6bcb3c1ce82: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
