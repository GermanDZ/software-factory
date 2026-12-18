---
tool: gate
command: make check
sha: 42d10258567116c774f5e95c34b6498e9f057454
result: pass
exit: 0
tree: 1b7d79c56476c5a0b7b3409c093f28698acb54a8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5eda74dbd6c96b7114ab023bea58a2cb1600e41517236322c49abc2b733b2c9e
signed: "no"
smoke_command: make smoke
smoke_sha: 42d10258567116c774f5e95c34b6498e9f057454
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 42d10258567116c774f5e95c34b6498e9f057454, exit 0. The full output is gate.log, sha256 5eda74dbd6c96b7114ab023bea58a2cb1600e41517236322c49abc2b733b2c9e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	20.250s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	32.648s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.013s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.236s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.394s
ok  	github.com/GermanDZ/software-factory/internal/items	1.370s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.053s
ok  	github.com/GermanDZ/software-factory/internal/product	0.608s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	282.173s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.075s
ok  	github.com/GermanDZ/software-factory/internal/state	81.294s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.991s
ok  	github.com/GermanDZ/software-factory/internal/tools	9.024s
ok  	github.com/GermanDZ/software-factory/steps	0.292s
ok  	github.com/GermanDZ/software-factory/tools/bench	28.199s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	67.317s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	5.560s
ok  	github.com/GermanDZ/software-factory/tools/process	134.587s
ok  	github.com/GermanDZ/software-factory/tools/replay	88.656s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.246s
ok  	github.com/GermanDZ/software-factory/tools/stage	16.888s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.056s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	246.765s
ok  	github.com/GermanDZ/software-factory/internal/state	90.744s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 42d10258567116c774f5e95c34b6498e9f057454: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
