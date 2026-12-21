---
tool: gate
command: make check
sha: ef0bec2165d4a1da47741e281ed555ab7af1eee5
result: fail
exit: 2
tree: 79b6148a72c570c6b48a0c15eb22dc83a8663b6a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 75f5857f8806bb42f4107425812fd5e02be5ac9a07756bc2c8a530a966f37dce
signed: "no"
smoke_command: make smoke
smoke_sha: ef0bec2165d4a1da47741e281ed555ab7af1eee5
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at ef0bec2165d4a1da47741e281ed555ab7af1eee5, exit 2. The full output is gate.log, sha256 75f5857f8806bb42f4107425812fd5e02be5ac9a07756bc2c8a530a966f37dce. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.326s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.098s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.560s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	49.304s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
--- FAIL: TestChurn (0.22s)
    testgit_test.go:263: churn counted 1 files, want at least the 3 the test wrote:
        PASS
        churn: 1 files
FAIL
FAIL	github.com/GermanDZ/software-factory/internal/testgit	0.459s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.970s
ok  	github.com/GermanDZ/software-factory/steps	0.140s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.741s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.203s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	21.458s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.269s
ok  	github.com/GermanDZ/software-factory/tools/process	64.108s
ok  	github.com/GermanDZ/software-factory/tools/replay	31.373s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.396s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.108s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.052s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at ef0bec2165d4a1da47741e281ed555ab7af1eee5: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
