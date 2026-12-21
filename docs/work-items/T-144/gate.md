---
tool: gate
command: make check
sha: ecdc9112e4fc52f6faa7929a9841a430e4ea4e28
result: fail
exit: 2
tree: 3b217285c1329726524e003a77ca7ffd54a0eb08
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d17b70ced3f763dd641761f2d4c344ac52f3ab7cc152e5c5e1ed4bdf7e32a8b6
signed: "no"
smoke_command: make smoke
smoke_sha: ecdc9112e4fc52f6faa7929a9841a430e4ea4e28
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at ecdc9112e4fc52f6faa7929a9841a430e4ea4e28, exit 2. The full output is gate.log, sha256 d17b70ced3f763dd641761f2d4c344ac52f3ab7cc152e5c5e1ed4bdf7e32a8b6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.092s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	105.517s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	45.562s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.010s
--- FAIL: TestChurn (60.02s)
    testgit_test.go:269: child (counter true): exit status 1
        --- FAIL: TestChurnChild (60.01s)
            testgit_test.go:235: the counter saw 0 of the 3 files under /Volumes/FactoryScratch/tmp/factory-locked-2074146765/tmp/TestChurnChild2824999878/001 in a minute
        FAIL
        churn: 1 files
FAIL
FAIL	github.com/GermanDZ/software-factory/internal/testgit	60.036s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.541s
ok  	github.com/GermanDZ/software-factory/steps	0.150s
ok  	github.com/GermanDZ/software-factory/tools/bench	25.763s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.167s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.017s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	1.703s
ok  	github.com/GermanDZ/software-factory/tools/process	51.878s
ok  	github.com/GermanDZ/software-factory/tools/replay	25.650s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.038s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.588s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.056s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at ecdc9112e4fc52f6faa7929a9841a430e4ea4e28: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
