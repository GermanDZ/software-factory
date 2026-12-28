---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 74fef890108f0cabacdbd6a0f90eefd4d8df2370
result: pass
exit: 0
tree: 9e1b3ff894c80bbb92a537ebf896fd64dd2d9c33
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f982d24ba9d9b0220913351d2c8d3d97afb4f76d7bbc1d8690fbecfaa9a2851e
signed: "no"
smoke_command: make smoke
smoke_sha: 74fef890108f0cabacdbd6a0f90eefd4d8df2370
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 74fef890108f0cabacdbd6a0f90eefd4d8df2370, exit 0. The full output is gate.log, sha256 f982d24ba9d9b0220913351d2c8d3d97afb4f76d7bbc1d8690fbecfaa9a2851e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.156s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.164s
ok  	github.com/GermanDZ/software-factory/internal/items	0.239s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.104s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	139.314s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	47.543s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.482s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.079s
ok  	github.com/GermanDZ/software-factory/steps	0.153s
ok  	github.com/GermanDZ/software-factory/tools/bench	29.661s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.201s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.319s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.025s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.152s
ok  	github.com/GermanDZ/software-factory/tools/process	66.679s
ok  	github.com/GermanDZ/software-factory/tools/replay	51.345s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.714s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.190s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.054s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	124.580s
ok  	github.com/GermanDZ/software-factory/internal/state	53.990s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 74fef890108f0cabacdbd6a0f90eefd4d8df2370: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
