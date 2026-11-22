---
tool: gate
command: make check
sha: 44ce3513c147805e6ab3d1da9dbb5ef24399ceb2
result: fail
exit: 2
tree: bfd87ea5728bfd632c3158c252472a97edfe8a4e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8b5934f1793d7b465e9ce32f0405e84eab3f1c9fc4e9ad2f98552cc267fb8a37
signed: "no"
smoke_command: make smoke
smoke_sha: 44ce3513c147805e6ab3d1da9dbb5ef24399ceb2
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: fail

`make check` at 44ce3513c147805e6ab3d1da9dbb5ef24399ceb2, exit 2. The full output is gate.log, sha256 8b5934f1793d7b465e9ce32f0405e84eab3f1c9fc4e9ad2f98552cc267fb8a37. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	89.283s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	87.518s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	80.169s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.122s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.120s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.505s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	89.206s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.216s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.411s
ok  	github.com/GermanDZ/software-factory/internal/items	2.959s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.124s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	129.522s
ok  	github.com/GermanDZ/software-factory/internal/state	36.953s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.007s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.108s
ok  	github.com/GermanDZ/software-factory/steps	0.923s
ok  	github.com/GermanDZ/software-factory/tools/bench	46.405s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	37.000s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
--- FAIL: TestDoneItemsCriteriaAreNamedByTests (0.15s)
    conformance_test.go:74: T-073 is done but no test declaration names "T-073 AC-1"
    conformance_test.go:74: T-073 is done but no test declaration names "T-073 AC-2"
FAIL
FAIL	github.com/GermanDZ/software-factory/tools/process	43.783s
ok  	github.com/GermanDZ/software-factory/tools/smoke	7.615s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 44ce3513c147805e6ab3d1da9dbb5ef24399ceb2: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
