---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: e849feb451c20a1bb612a66e3fa271a4816efa6b
result: pass
exit: 0
tree: 95aa8fdc4c5bd0deca20e580380e186c9e0fb16b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7fe3aade02d8402c9534f1010c29c97211ac5f9636b71045b8a99447d1f1cf04
signed: "no"
smoke_command: make smoke
smoke_sha: e849feb451c20a1bb612a66e3fa271a4816efa6b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at e849feb451c20a1bb612a66e3fa271a4816efa6b, exit 0. The full output is gate.log, sha256 7fe3aade02d8402c9534f1010c29c97211ac5f9636b71045b8a99447d1f1cf04. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.156s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.035s
ok  	github.com/GermanDZ/software-factory/internal/items	0.268s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.090s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	136.294s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	45.065s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.468s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.482s
ok  	github.com/GermanDZ/software-factory/steps	0.213s
ok  	github.com/GermanDZ/software-factory/tools/bench	25.938s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.197s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.302s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.855s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.120s
ok  	github.com/GermanDZ/software-factory/tools/process	62.360s
ok  	github.com/GermanDZ/software-factory/tools/replay	31.475s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.408s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.083s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.045s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	123.012s
ok  	github.com/GermanDZ/software-factory/internal/state	53.917s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e849feb451c20a1bb612a66e3fa271a4816efa6b: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
