---
tool: gate
command: make check
sha: 2fe8012b24744013ec34c286acbd54bc904d3628
result: pass
exit: 0
tree: 08c30bd93cff18ebf29c7eee1b6bef86910f409d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 0ea4818dd2a8b74190df0e280cc0ab93632f7e1b80052922e481ca592fa9b50d
signed: "no"
smoke_command: make smoke
smoke_sha: 2fe8012b24744013ec34c286acbd54bc904d3628
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 2fe8012b24744013ec34c286acbd54bc904d3628, exit 0. The full output is gate.log, sha256 0ea4818dd2a8b74190df0e280cc0ab93632f7e1b80052922e481ca592fa9b50d. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/environ	0.008s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.158s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.382s
ok  	github.com/GermanDZ/software-factory/internal/items	0.276s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.091s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	149.991s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	47.993s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.506s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.149s
ok  	github.com/GermanDZ/software-factory/steps	0.147s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.573s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.355s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.591s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.516s
ok  	github.com/GermanDZ/software-factory/tools/process	64.244s
ok  	github.com/GermanDZ/software-factory/tools/replay	26.894s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.405s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.058s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.049s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	125.750s
ok  	github.com/GermanDZ/software-factory/internal/state	57.367s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 2fe8012b24744013ec34c286acbd54bc904d3628: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
