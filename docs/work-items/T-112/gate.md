---
tool: gate
command: make check
sha: e6a62054b1ab687e1fbe7303adef661fec09ac56
result: pass
exit: 0
tree: f1941906ab0a91a413f0bd7929916ac4ee727c07
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 3cca3f3df67e6b795596768a7af433154217e0a0f51923f5d3f441e930bbae03
signed: "no"
smoke_command: make smoke
smoke_sha: e6a62054b1ab687e1fbe7303adef661fec09ac56
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at e6a62054b1ab687e1fbe7303adef661fec09ac56, exit 0. The full output is gate.log, sha256 3cca3f3df67e6b795596768a7af433154217e0a0f51923f5d3f441e930bbae03. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	38.078s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	39.590s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	24.292s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	38.871s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.033s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.015s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.628s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.892s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.194s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.070s
ok  	github.com/GermanDZ/software-factory/internal/items	0.352s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.116s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	126.853s
ok  	github.com/GermanDZ/software-factory/internal/state	45.642s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.602s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.586s
ok  	github.com/GermanDZ/software-factory/steps	0.162s
ok  	github.com/GermanDZ/software-factory/tools/bench	13.317s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.385s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.048s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.133s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.106s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.242s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e6a62054b1ab687e1fbe7303adef661fec09ac56: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
