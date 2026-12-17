---
tool: gate
command: make check
sha: bb9af16c96a313d4c58f5b2e182aad29f493ae59
result: fail
exit: 2
tree: c30614b88a2daf43e2d70dc613d697e5d1d61f9e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1ee81e138edf00f95557f6ad806e597d4806f797af15e70fd9edffea2e800d6a
signed: "no"
smoke_command: make smoke
smoke_sha: bb9af16c96a313d4c58f5b2e182aad29f493ae59
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at bb9af16c96a313d4c58f5b2e182aad29f493ae59, exit 2. The full output is gate.log, sha256 1ee81e138edf00f95557f6ad806e597d4806f797af15e70fd9edffea2e800d6a. The last 30 lines of it:

```
FAIL	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	27.273s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	45.244s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.027s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.012s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.293s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.735s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.197s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.625s
ok  	github.com/GermanDZ/software-factory/internal/items	0.231s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.095s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	131.002s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	47.225s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.832s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.423s
ok  	github.com/GermanDZ/software-factory/steps	0.183s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.155s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	32.474s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.653s
ok  	github.com/GermanDZ/software-factory/tools/process	49.364s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.222s
ok  	github.com/GermanDZ/software-factory/tools/stage	17.590s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.195s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at bb9af16c96a313d4c58f5b2e182aad29f493ae59: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
