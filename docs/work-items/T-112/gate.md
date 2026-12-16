---
tool: gate
command: make check
sha: a6b741d378338022df291e71789167ade910abee
result: fail
exit: 2
tree: 387e5e009effaf1abd4f4cb22b4b55754e501e14
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 3d547184fc3e8f1b53d91d5271a646dd66b482f2cdd132e5c8b0d59828f57880
signed: "no"
smoke_command: make smoke
smoke_sha: a6b741d378338022df291e71789167ade910abee
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at a6b741d378338022df291e71789167ade910abee, exit 2. The full output is gate.log, sha256 3d547184fc3e8f1b53d91d5271a646dd66b482f2cdd132e5c8b0d59828f57880. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	39.207s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.035s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.011s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.774s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.370s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.009s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.141s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.693s
ok  	github.com/GermanDZ/software-factory/internal/items	0.255s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.101s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	112.107s
ok  	github.com/GermanDZ/software-factory/internal/state	41.632s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.536s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.567s
ok  	github.com/GermanDZ/software-factory/steps	0.175s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.084s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.355s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.17s)
    conformance_test.go:74: T-112 is done but no test declaration names "T-112 AC-3"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	34.232s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.464s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.014s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.664s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at a6b741d378338022df291e71789167ade910abee: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
