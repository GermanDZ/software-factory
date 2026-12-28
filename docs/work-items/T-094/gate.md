---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 8d57ccfe05e653e881f15d779ab59d3c43174af0
result: fail
exit: 3
tree: 46db8c2ca45eeccc1f156578a14956dc7543ad13
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 95329956e5d32047932f601effd17bf118e8628f29a5316a6d27c6d3e7032d80
signed: "no"
smoke_command: make smoke
smoke_sha: 8d57ccfe05e653e881f15d779ab59d3c43174af0
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 8d57ccfe05e653e881f15d779ab59d3c43174af0, exit 3. The full output is gate.log, sha256 95329956e5d32047932f601effd17bf118e8628f29a5316a6d27c6d3e7032d80. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.082s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	175.394s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	55.912s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.011s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.621s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.461s
ok  	github.com/GermanDZ/software-factory/steps	0.179s
ok  	github.com/GermanDZ/software-factory/tools/bench	31.535s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.231s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.864s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	32.143s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.020s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.547s
ok  	github.com/GermanDZ/software-factory/tools/process	80.966s
ok  	github.com/GermanDZ/software-factory/tools/replay	57.518s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.600s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.620s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.568s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	149.413s
ok  	github.com/GermanDZ/software-factory/internal/state	69.815s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/stage/plugin_test.go
  tools/stage/stage.sh
  tools/stage/stage_test.go
```

## Smoke

`make smoke` at 8d57ccfe05e653e881f15d779ab59d3c43174af0: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
