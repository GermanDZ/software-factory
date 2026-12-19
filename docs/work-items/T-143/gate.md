---
tool: gate
command: make check
sha: 9bf7aa694f33aa5a06dc088d966a58df510725ae
result: fail
exit: 2
tree: a346775d0916471a4a834be8975969fdd03b31d8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 003abfe92e3aadd301a758fe9e5af5edad9fe3d2a9b898107506f7fc02154c8a
signed: "no"
smoke_command: make smoke
smoke_sha: 9bf7aa694f33aa5a06dc088d966a58df510725ae
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at 9bf7aa694f33aa5a06dc088d966a58df510725ae, exit 2. The full output is gate.log, sha256 003abfe92e3aadd301a758fe9e5af5edad9fe3d2a9b898107506f7fc02154c8a. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.173s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.990s
ok  	github.com/GermanDZ/software-factory/internal/items	0.315s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.096s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	131.300s
--- FAIL: TestProfile (0.00s)
    sandbox_test.go:18: Resolve(/Volumes/FactoryScratch/tmp/TestProfile579349418/001) = /Volumes/FactoryScratch/tmp/TestProfile579349418/001, want the /private path
FAIL
FAIL	github.com/GermanDZ/software-factory/internal/sandbox	0.034s
ok  	github.com/GermanDZ/software-factory/internal/state	37.833s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.566s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.440s
ok  	github.com/GermanDZ/software-factory/steps	0.166s
ok  	github.com/GermanDZ/software-factory/tools/bench	11.809s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.009s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.863s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.258s
ok  	github.com/GermanDZ/software-factory/tools/process	87.010s
ok  	github.com/GermanDZ/software-factory/tools/replay	48.829s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.381s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.537s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.029s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 9bf7aa694f33aa5a06dc088d966a58df510725ae: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
