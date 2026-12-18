---
tool: gate
command: make check
sha: 335e5b4f205ab53e07210cc6d04375dd40afe55c
result: pass
exit: 0
tree: 7839f4fec0b9d0d20bf2684a1652056135680f7a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e713a75847f3e5684f0ab1a8c205bab64b200806e1c489c271398acfa91f5f92
signed: "no"
smoke_command: make smoke
smoke_sha: 335e5b4f205ab53e07210cc6d04375dd40afe55c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 335e5b4f205ab53e07210cc6d04375dd40afe55c, exit 0. The full output is gate.log, sha256 e713a75847f3e5684f0ab1a8c205bab64b200806e1c489c271398acfa91f5f92. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	7.302s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	21.321s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.014s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.297s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.789s
ok  	github.com/GermanDZ/software-factory/internal/items	0.342s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.110s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	173.772s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.035s
ok  	github.com/GermanDZ/software-factory/internal/state	54.055s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.749s
ok  	github.com/GermanDZ/software-factory/internal/tools	4.141s
ok  	github.com/GermanDZ/software-factory/steps	0.166s
ok  	github.com/GermanDZ/software-factory/tools/bench	22.957s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	32.577s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.648s
ok  	github.com/GermanDZ/software-factory/tools/process	97.653s
ok  	github.com/GermanDZ/software-factory/tools/replay	58.181s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.788s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.827s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.298s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	145.501s
ok  	github.com/GermanDZ/software-factory/internal/state	60.256s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 335e5b4f205ab53e07210cc6d04375dd40afe55c: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
