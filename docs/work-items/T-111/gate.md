---
tool: gate
command: make check
sha: f5a6abdf1863beb8e332d8461474ce999001a9c2
result: pass
exit: 0
tree: 81a81d801fde6e1a425e236ec3286bdb0fbdcd4b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 798186f9a9d1d3487a647cc851626617d657bc966006ba948f2033c3a1c8d599
signed: "no"
smoke_command: make smoke
smoke_sha: f5a6abdf1863beb8e332d8461474ce999001a9c2
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at f5a6abdf1863beb8e332d8461474ce999001a9c2, exit 0. The full output is gate.log, sha256 798186f9a9d1d3487a647cc851626617d657bc966006ba948f2033c3a1c8d599. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.126s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.051s
ok  	github.com/GermanDZ/software-factory/internal/items	0.223s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.089s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	135.731s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	44.706s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.011s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.588s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.082s
ok  	github.com/GermanDZ/software-factory/steps	0.145s
ok  	github.com/GermanDZ/software-factory/tools/bench	25.387s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.196s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.273s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.916s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.231s
ok  	github.com/GermanDZ/software-factory/tools/process	58.696s
ok  	github.com/GermanDZ/software-factory/tools/replay	31.169s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.385s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.068s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.059s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	121.346s
ok  	github.com/GermanDZ/software-factory/internal/state	56.048s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f5a6abdf1863beb8e332d8461474ce999001a9c2: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
