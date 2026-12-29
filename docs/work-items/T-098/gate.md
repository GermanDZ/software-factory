---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 113eb97882aaa04be3d1b55c36dd6ca810a224a9
result: pass
exit: 0
tree: 776bf8c497030ed8185d0888cbe4e0a5b85af89b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 91c8643fc17998c24af7434ef7f94fea96b073dec5d2cfe2c7244b78cacd6ae2
signed: "no"
smoke_command: make smoke
smoke_sha: 113eb97882aaa04be3d1b55c36dd6ca810a224a9
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 113eb97882aaa04be3d1b55c36dd6ca810a224a9, exit 0. The full output is gate.log, sha256 91c8643fc17998c24af7434ef7f94fea96b073dec5d2cfe2c7244b78cacd6ae2. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.152s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.111s
ok  	github.com/GermanDZ/software-factory/internal/items	0.266s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.088s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	149.030s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	47.798s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.319s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.481s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.056s
ok  	github.com/GermanDZ/software-factory/steps	0.156s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.897s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.197s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.373s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.668s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.064s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.125s
ok  	github.com/GermanDZ/software-factory/tools/process	67.822s
ok  	github.com/GermanDZ/software-factory/tools/replay	48.393s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.889s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.015s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.490s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	130.264s
ok  	github.com/GermanDZ/software-factory/internal/state	57.899s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 113eb97882aaa04be3d1b55c36dd6ca810a224a9: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
