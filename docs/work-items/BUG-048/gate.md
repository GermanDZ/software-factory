---
tool: gate
command: make check
sha: 9f87c633917fdb83529f9f31d7bc385f70a9b612
result: pass
exit: 0
tree: f830bb5c175248eff24411883d84c2bd3b085b2d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: bdda71adde2580b383290ec95e355aa735c33ce3a62f1cdcc4af804ced15c29e
signed: "no"
smoke_command: make smoke
smoke_sha: 9f87c633917fdb83529f9f31d7bc385f70a9b612
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 9f87c633917fdb83529f9f31d7bc385f70a9b612, exit 0. The full output is gate.log, sha256 bdda71adde2580b383290ec95e355aa735c33ce3a62f1cdcc4af804ced15c29e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	14.714s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.015s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.194s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.038s
ok  	github.com/GermanDZ/software-factory/internal/items	0.337s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.108s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	131.899s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.035s
ok  	github.com/GermanDZ/software-factory/internal/state	42.390s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.579s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.450s
ok  	github.com/GermanDZ/software-factory/steps	0.172s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.042s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.011s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.301s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.869s
ok  	github.com/GermanDZ/software-factory/tools/process	74.529s
ok  	github.com/GermanDZ/software-factory/tools/replay	41.082s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.477s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.258s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.048s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	98.729s
ok  	github.com/GermanDZ/software-factory/internal/state	40.184s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 9f87c633917fdb83529f9f31d7bc385f70a9b612: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
