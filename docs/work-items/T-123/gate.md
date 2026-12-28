---
tool: gate
command: make check
sha: 08009d7b7d0969b730b71dcbb7dc5c13f7201fd7
result: pass
exit: 0
tree: d2c4d98b0f5c48301bc3b491763a7a25fa24db18
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c9e040cb5512377eddc9b7e2ceeec78469721d2ecd9e618440aa2b103c47f7b6
signed: "no"
smoke_command: make smoke
smoke_sha: 08009d7b7d0969b730b71dcbb7dc5c13f7201fd7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 08009d7b7d0969b730b71dcbb7dc5c13f7201fd7, exit 0. The full output is gate.log, sha256 c9e040cb5512377eddc9b7e2ceeec78469721d2ecd9e618440aa2b103c47f7b6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/environ	0.007s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.132s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.034s
ok  	github.com/GermanDZ/software-factory/internal/items	0.224s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.082s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	142.608s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	43.827s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.678s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.654s
ok  	github.com/GermanDZ/software-factory/steps	0.218s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.301s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.210s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.460s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.224s
ok  	github.com/GermanDZ/software-factory/tools/process	64.625s
ok  	github.com/GermanDZ/software-factory/tools/replay	29.587s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.396s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.088s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.048s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	125.294s
ok  	github.com/GermanDZ/software-factory/internal/state	56.667s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 08009d7b7d0969b730b71dcbb7dc5c13f7201fd7: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
