---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 7349de395ddd32544613f4ba7cb16e0c5eb55629
result: pass
exit: 0
tree: c15e67424a5c32d713805c5a4bb6e36189a420c8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a4294917992a90a1e48ec5a52facbffa09087fad608862c01041dc6fd38ff93a
signed: "no"
smoke_command: make smoke
smoke_sha: 7349de395ddd32544613f4ba7cb16e0c5eb55629
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 7349de395ddd32544613f4ba7cb16e0c5eb55629, exit 0. The full output is gate.log, sha256 a4294917992a90a1e48ec5a52facbffa09087fad608862c01041dc6fd38ff93a. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.159s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.186s
ok  	github.com/GermanDZ/software-factory/internal/items	0.290s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.094s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	136.530s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	47.511s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.007s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.466s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.988s
ok  	github.com/GermanDZ/software-factory/steps	0.145s
ok  	github.com/GermanDZ/software-factory/tools/bench	25.585s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.194s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.335s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.476s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.164s
ok  	github.com/GermanDZ/software-factory/tools/process	65.539s
ok  	github.com/GermanDZ/software-factory/tools/replay	35.291s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.356s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.113s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.122s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	122.432s
ok  	github.com/GermanDZ/software-factory/internal/state	54.333s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7349de395ddd32544613f4ba7cb16e0c5eb55629: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
