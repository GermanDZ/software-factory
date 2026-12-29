---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: bf6d073fc1f8d091591397f74f836f43fc936fdb
result: fail
exit: 3
tree: fa3dd341b09d9ec8d21a84f753cda6d3dfce9970
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5ab22504f5920b5594e46090b3371e7e0564c0a8d3086897efe25bb813824861
signed: "no"
smoke_command: make smoke
smoke_sha: bf6d073fc1f8d091591397f74f836f43fc936fdb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at bf6d073fc1f8d091591397f74f836f43fc936fdb, exit 3. The full output is gate.log, sha256 5ab22504f5920b5594e46090b3371e7e0564c0a8d3086897efe25bb813824861. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.083s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	142.993s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	46.548s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.329s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.627s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.705s
ok  	github.com/GermanDZ/software-factory/steps	0.151s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.644s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.204s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.377s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	28.300s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.013s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.184s
ok  	github.com/GermanDZ/software-factory/tools/process	68.600s
ok  	github.com/GermanDZ/software-factory/tools/replay	52.368s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.638s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.509s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.026s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	129.471s
ok  	github.com/GermanDZ/software-factory/internal/state	58.910s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/process/benchreport_test.go
  tools/process/judgeevalreport_test.go
  tools/process/retros_test.go
```

## Smoke

`make smoke` at bf6d073fc1f8d091591397f74f836f43fc936fdb: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
