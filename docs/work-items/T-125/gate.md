---
tool: gate
command: make check
sha: dbc25d8287138a9572a6c13dfbcbf9bc4d2524e4
result: pass
exit: 0
tree: b4dd698141b117eca5979bc928664aebb153bd3f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 3a31f120070b21f6974bf4d755199d5b52372b8d107244e06c3f43991f5b7aed
signed: "no"
smoke_command: make smoke
smoke_sha: dbc25d8287138a9572a6c13dfbcbf9bc4d2524e4
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at dbc25d8287138a9572a6c13dfbcbf9bc4d2524e4, exit 0. The full output is gate.log, sha256 3a31f120070b21f6974bf4d755199d5b52372b8d107244e06c3f43991f5b7aed. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	58.920s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.040s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.016s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.699s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	25.135s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.017s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.391s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.443s
ok  	github.com/GermanDZ/software-factory/internal/items	0.594s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.273s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	136.108s
ok  	github.com/GermanDZ/software-factory/internal/state	53.725s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.649s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.129s
ok  	github.com/GermanDZ/software-factory/steps	0.175s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.066s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	29.964s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.259s
ok  	github.com/GermanDZ/software-factory/tools/process	48.144s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.077s
ok  	github.com/GermanDZ/software-factory/tools/stage	15.275s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.073s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	138.525s
ok  	github.com/GermanDZ/software-factory/internal/state	67.796s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at dbc25d8287138a9572a6c13dfbcbf9bc4d2524e4: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
