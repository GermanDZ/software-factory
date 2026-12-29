---
tool: gate
command: make check
sha: 88487bd95c8562da8cb7eba35e45378f79e400db
result: pass
exit: 0
tree: 65415cadb4a4826d4977a40f4cf69dfeb5219896
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 9e0dfbbf2e6f85a2bb6ace722c134a3f9ba6a86658744a18501c70eb016ae106
signed: "no"
smoke_command: make smoke
smoke_sha: 88487bd95c8562da8cb7eba35e45378f79e400db
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 88487bd95c8562da8cb7eba35e45378f79e400db, exit 0. The full output is gate.log, sha256 9e0dfbbf2e6f85a2bb6ace722c134a3f9ba6a86658744a18501c70eb016ae106. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	8.100s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	18.166s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.165s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.704s
ok  	github.com/GermanDZ/software-factory/internal/items	0.360s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.120s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	168.768s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.033s
ok  	github.com/GermanDZ/software-factory/internal/state	51.548s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.636s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.312s
ok  	github.com/GermanDZ/software-factory/steps	0.161s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.259s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	34.797s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.603s
ok  	github.com/GermanDZ/software-factory/tools/process	105.540s
ok  	github.com/GermanDZ/software-factory/tools/replay	61.796s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.024s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.808s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.096s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	139.734s
ok  	github.com/GermanDZ/software-factory/internal/state	57.847s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 88487bd95c8562da8cb7eba35e45378f79e400db: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
