---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: c1c99055afa6c6311604e43813dd1c70357cc174
result: fail
exit: 1
tree: 631b70060a1e86b839ac0a97aa03d179fa8095d1
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 87330e698bd1873c75db285d7ca994da08f3672d238ef7ef117f614837d3857e
signed: "no"
smoke_command: make smoke
smoke_sha: c1c99055afa6c6311604e43813dd1c70357cc174
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at c1c99055afa6c6311604e43813dd1c70357cc174, exit 1. The full output is gate.log, sha256 87330e698bd1873c75db285d7ca994da08f3672d238ef7ef117f614837d3857e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.224s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.082s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	142.849s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	46.237s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.962s
ok  	github.com/GermanDZ/software-factory/internal/tools	4.446s
ok  	github.com/GermanDZ/software-factory/steps	0.185s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.052s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.205s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.327s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.803s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.012s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.183s
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.20s)
    conformance_test.go:73: T-094 is done but no test declaration names "T-094 AC-2"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	64.433s
ok  	github.com/GermanDZ/software-factory/tools/replay	46.747s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.724s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.014s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.496s
FAIL
make: *** [test] Error 1
gate: make check failed
```

## Smoke

`make smoke` at c1c99055afa6c6311604e43813dd1c70357cc174: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
