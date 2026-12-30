---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 73126f60c984c76fd5c687a4e0eb39ba112905b7
result: fail
exit: 1
tree: 5b6a2c76e19adee0b1118c581fc0dd5435871bee
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 095e9d6eda3a6b97fd3941c4f817c0c75aa6118de95a3bc0c180e4505e05554e
signed: "no"
smoke_command: make smoke
smoke_sha: 73126f60c984c76fd5c687a4e0eb39ba112905b7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 73126f60c984c76fd5c687a4e0eb39ba112905b7, exit 1. The full output is gate.log, sha256 095e9d6eda3a6b97fd3941c4f817c0c75aa6118de95a3bc0c180e4505e05554e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.112s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.003s
ok  	github.com/GermanDZ/software-factory/internal/product	0.026s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	101.342s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.006s
ok  	github.com/GermanDZ/software-factory/internal/state	29.817s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.380s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.251s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.138s
ok  	github.com/GermanDZ/software-factory/steps	0.461s
ok  	github.com/GermanDZ/software-factory/tools/bench	83.383s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.476s
ok  	github.com/GermanDZ/software-factory/tools/gate	0.687s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.834s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.029s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.383s
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.75s)
    conformance_test.go:73: BUG-058 is done but no test declaration names "BUG-058 AC-1"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	175.885s
ok  	github.com/GermanDZ/software-factory/tools/replay	113.129s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.614s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.251s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.571s
FAIL
make: *** [Makefile:39: test] Error 1
gate: make check failed
```

## Smoke

`make smoke` at 73126f60c984c76fd5c687a4e0eb39ba112905b7: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
