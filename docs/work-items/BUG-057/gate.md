---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 874051c5ff32c3af2c1792ab722e5fe1b6612ec6
result: fail
exit: 1
tree: fc70083d60a60aae24ad73c2f387875f064c2859
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7718ec7309f40964be530cf8e1022b114ae7bb7134696346f1a99aeb7508a91d
signed: "no"
smoke_command: make smoke
smoke_sha: 874051c5ff32c3af2c1792ab722e5fe1b6612ec6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 874051c5ff32c3af2c1792ab722e5fe1b6612ec6, exit 1. The full output is gate.log, sha256 7718ec7309f40964be530cf8e1022b114ae7bb7134696346f1a99aeb7508a91d. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.704s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.011s
ok  	github.com/GermanDZ/software-factory/internal/product	0.247s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	259.378s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.090s
ok  	github.com/GermanDZ/software-factory/internal/state	63.695s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.332s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.957s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.527s
ok  	github.com/GermanDZ/software-factory/steps	0.318s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.726s
ok  	github.com/GermanDZ/software-factory/tools/churn	1.119s
ok  	github.com/GermanDZ/software-factory/tools/gate	11.498s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	39.312s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.021s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.524s
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.22s)
    conformance_test.go:73: BUG-057 is done but no test declaration names "BUG-057 AC-2"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	113.106s
ok  	github.com/GermanDZ/software-factory/tools/replay	124.904s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.425s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.434s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.512s
FAIL
make: *** [test] Error 1
gate: make check failed
```

## Smoke

`make smoke` at 874051c5ff32c3af2c1792ab722e5fe1b6612ec6: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
