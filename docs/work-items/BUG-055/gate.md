---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 11648ec487e04cc0e727557d7630c2ad62c6853b
result: fail
exit: 3
tree: 86925f6db4d618c56890c84fc649d052d4634e9a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 9b2ddd020730d2beccf4030a25b42bbdbe565ee572e62ed34b859004aa14adc0
signed: "no"
smoke_command: make smoke
smoke_sha: 11648ec487e04cc0e727557d7630c2ad62c6853b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 11648ec487e04cc0e727557d7630c2ad62c6853b, exit 3. The full output is gate.log, sha256 9b2ddd020730d2beccf4030a25b42bbdbe565ee572e62ed34b859004aa14adc0. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.288s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.089s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	152.491s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	47.121s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.483s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.121s
ok  	github.com/GermanDZ/software-factory/steps	0.149s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.647s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.195s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.353s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	30.343s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.308s
ok  	github.com/GermanDZ/software-factory/tools/process	67.052s
ok  	github.com/GermanDZ/software-factory/tools/replay	50.724s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.963s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.842s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.503s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	136.324s
ok  	github.com/GermanDZ/software-factory/internal/state	60.583s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  go.mod
```

## Smoke

`make smoke` at 11648ec487e04cc0e727557d7630c2ad62c6853b: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
