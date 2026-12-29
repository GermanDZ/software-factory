---
tool: gate
command: make check
sha: 21cc1038b131c8477f16c7d6d51861a7d6db7d30
result: pass
exit: 0
tree: abc3bd32cb3ebd6f547d19c55e87228cf4c98791
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5776f58392777f96b922528aed128dff4ad80e34068241c89112c99d6c0288ff
signed: "no"
smoke_command: make smoke
smoke_sha: 21cc1038b131c8477f16c7d6d51861a7d6db7d30
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 21cc1038b131c8477f16c7d6d51861a7d6db7d30, exit 0. The full output is gate.log, sha256 5776f58392777f96b922528aed128dff4ad80e34068241c89112c99d6c0288ff. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	13.074s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.008s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.142s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.807s
ok  	github.com/GermanDZ/software-factory/internal/items	0.229s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.082s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	153.257s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	45.506s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.567s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.286s
ok  	github.com/GermanDZ/software-factory/steps	0.160s
ok  	github.com/GermanDZ/software-factory/tools/bench	11.014s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.008s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.160s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.822s
ok  	github.com/GermanDZ/software-factory/tools/process	71.537s
ok  	github.com/GermanDZ/software-factory/tools/replay	24.254s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.342s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.019s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	6.969s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	126.679s
ok  	github.com/GermanDZ/software-factory/internal/state	55.571s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 21cc1038b131c8477f16c7d6d51861a7d6db7d30: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
