---
tool: gate
command: make check
sha: bb2ef590b8563411a62b825971e2df8779a94b89
result: fail
exit: 2
tree: cd8507951028abd12323d6adca1e5d12c798c223
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c076329325583f16408e0c29b30a7a50205195878b1db004566724305ac2f8ce
signed: "no"
smoke_command: make smoke
smoke_sha: bb2ef590b8563411a62b825971e2df8779a94b89
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at bb2ef590b8563411a62b825971e2df8779a94b89, exit 2. The full output is gate.log, sha256 c076329325583f16408e0c29b30a7a50205195878b1db004566724305ac2f8ce. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.228s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.766s
ok  	github.com/GermanDZ/software-factory/internal/items	0.365s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.115s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	165.582s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.035s
ok  	github.com/GermanDZ/software-factory/internal/state	58.139s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.667s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.559s
ok  	github.com/GermanDZ/software-factory/steps	0.162s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.520s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	37.676s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.059s
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.31s)
    conformance_test.go:73: T-139 is done but no test declaration names "T-139 AC-1"
    conformance_test.go:73: T-139 is done but no test declaration names "T-139 AC-2"
    conformance_test.go:73: T-139 is done but no test declaration names "T-139 AC-3"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	95.252s
ok  	github.com/GermanDZ/software-factory/tools/replay	63.078s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.366s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.087s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.119s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at bb2ef590b8563411a62b825971e2df8779a94b89: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
