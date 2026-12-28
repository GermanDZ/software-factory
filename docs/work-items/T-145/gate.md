---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: ef53f8e4b7a21fc650eadcbda2dcbcac1b310c7a
result: pass
exit: 0
tree: 798862e7915c94d75443b64ce2a635768ac1569c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e5d309219c0d862139462111c7958ad0759869debf6581ffd5f04698e34b0c58
signed: "no"
smoke_command: make smoke
smoke_sha: ef53f8e4b7a21fc650eadcbda2dcbcac1b310c7a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at ef53f8e4b7a21fc650eadcbda2dcbcac1b310c7a, exit 0. The full output is gate.log, sha256 e5d309219c0d862139462111c7958ad0759869debf6581ffd5f04698e34b0c58. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.153s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.037s
ok  	github.com/GermanDZ/software-factory/internal/items	0.224s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.083s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	142.648s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	43.569s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.568s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.265s
ok  	github.com/GermanDZ/software-factory/steps	0.223s
ok  	github.com/GermanDZ/software-factory/tools/bench	30.228s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.190s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.278s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.775s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.013s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.131s
ok  	github.com/GermanDZ/software-factory/tools/process	60.271s
ok  	github.com/GermanDZ/software-factory/tools/replay	42.235s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.763s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.899s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.626s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	123.485s
ok  	github.com/GermanDZ/software-factory/internal/state	55.084s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ef53f8e4b7a21fc650eadcbda2dcbcac1b310c7a: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
