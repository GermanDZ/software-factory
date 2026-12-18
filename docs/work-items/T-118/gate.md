---
tool: gate
command: make check
sha: 3b220ae7c42b2f37d9552a0a3fbb3b7138d7b0af
result: pass
exit: 0
tree: f82ee3638e090dd60ef264a8d9f673d54b2a4de8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 98972063f96b1b95a07426feeb7b478c5961c34d60e62700053b03529cc1fb28
signed: "no"
smoke_command: make smoke
smoke_sha: 3b220ae7c42b2f37d9552a0a3fbb3b7138d7b0af
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 3b220ae7c42b2f37d9552a0a3fbb3b7138d7b0af, exit 0. The full output is gate.log, sha256 98972063f96b1b95a07426feeb7b478c5961c34d60e62700053b03529cc1fb28. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	9.908s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	25.106s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.020s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.268s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.249s
ok  	github.com/GermanDZ/software-factory/internal/items	0.618s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.009s
ok  	github.com/GermanDZ/software-factory/internal/product	0.167s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	201.648s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.051s
ok  	github.com/GermanDZ/software-factory/internal/state	62.650s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.862s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.990s
ok  	github.com/GermanDZ/software-factory/steps	0.214s
ok  	github.com/GermanDZ/software-factory/tools/bench	18.232s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	45.150s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	5.859s
ok  	github.com/GermanDZ/software-factory/tools/process	126.965s
ok  	github.com/GermanDZ/software-factory/tools/replay	80.997s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.398s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.762s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.374s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	186.837s
ok  	github.com/GermanDZ/software-factory/internal/state	83.265s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3b220ae7c42b2f37d9552a0a3fbb3b7138d7b0af: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
