---
tool: gate
command: make check
sha: f78e97f3d628f0f2b45b29b106db6a4bd5747e89
result: pass
exit: 0
tree: 2343829b5d2a9d4d5bc9d54e72fe5f740c15f656
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 18c1e88f2af03faaa0b7237b8b47ac217cd63da6764f7c7f2b11d6e3e2d6b5a1
signed: "no"
smoke_command: make smoke
smoke_sha: f78e97f3d628f0f2b45b29b106db6a4bd5747e89
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at f78e97f3d628f0f2b45b29b106db6a4bd5747e89, exit 0. The full output is gate.log, sha256 18c1e88f2af03faaa0b7237b8b47ac217cd63da6764f7c7f2b11d6e3e2d6b5a1. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	13.565s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.007s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.134s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.952s
ok  	github.com/GermanDZ/software-factory/internal/items	0.281s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.090s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	140.779s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.033s
ok  	github.com/GermanDZ/software-factory/internal/state	40.991s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.581s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.518s
ok  	github.com/GermanDZ/software-factory/steps	0.151s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.223s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.009s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.300s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.212s
ok  	github.com/GermanDZ/software-factory/tools/process	89.461s
ok  	github.com/GermanDZ/software-factory/tools/replay	44.025s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.045s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.578s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.107s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	134.738s
ok  	github.com/GermanDZ/software-factory/internal/state	55.175s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f78e97f3d628f0f2b45b29b106db6a4bd5747e89: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
