---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 46ec5a776e30b45c666f7ca2aefb7d70792cef42
result: fail
exit: 1
tree: fa0ceace95ef68f6af6ec386c4e74f0fca13a409
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 4b542e2d817208f58d6daf82d9a00ed7dcfbe66551b39512d16f22fcf3c2d4ab
signed: "no"
smoke_command: make smoke
smoke_sha: 46ec5a776e30b45c666f7ca2aefb7d70792cef42
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 46ec5a776e30b45c666f7ca2aefb7d70792cef42, exit 1. The full output is gate.log, sha256 4b542e2d817208f58d6daf82d9a00ed7dcfbe66551b39512d16f22fcf3c2d4ab. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.006s
ok  	github.com/GermanDZ/software-factory/internal/state	30.593s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.364s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.255s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.205s
ok  	github.com/GermanDZ/software-factory/steps	0.480s
ok  	github.com/GermanDZ/software-factory/tools/bench	84.372s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.297s
ok  	github.com/GermanDZ/software-factory/tools/gate	0.646s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.429s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.026s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.531s
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.80s)
    conformance_test.go:73: T-152 is done but no test declaration names "T-152 AC-1"
    conformance_test.go:73: T-152 is done but no test declaration names "T-152 AC-3"
    conformance_test.go:73: T-152 is done but no test declaration names "T-152 AC-4"
    conformance_test.go:73: T-152 is done but no test declaration names "T-152 AC-5"
    conformance_test.go:73: T-152 is done but no test declaration names "T-152 AC-6"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	302.474s
ok  	github.com/GermanDZ/software-factory/tools/replay	172.482s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	153.605s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.626s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.951s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.991s
FAIL
make: *** [Makefile:39: test] Error 1
gate: make check failed
```

## Smoke

`make smoke` at 46ec5a776e30b45c666f7ca2aefb7d70792cef42: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
