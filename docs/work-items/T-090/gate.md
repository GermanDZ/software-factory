---
tool: gate
command: make check
sha: ec1c2bd0b558d7e58f7618e6c9db483af0b39cc7
result: pass
exit: 0
tree: ccc9469351a42b0823169c735963a438ebb72fbe
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 47ca52eaa35097a2bbe54a6f26a9e319a16d70c1afda9b5ffde64e9192407e8c
signed: "no"
smoke_command: make smoke
smoke_sha: ec1c2bd0b558d7e58f7618e6c9db483af0b39cc7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ec1c2bd0b558d7e58f7618e6c9db483af0b39cc7, exit 0. The full output is gate.log, sha256 47ca52eaa35097a2bbe54a6f26a9e319a16d70c1afda9b5ffde64e9192407e8c. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	137.117s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	152.789s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	91.239s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	119.881s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.078s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.019s
ok  	github.com/GermanDZ/software-factory/internal/brief	21.442s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	48.531s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.101s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	10.176s
ok  	github.com/GermanDZ/software-factory/internal/items	2.439s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.088s
ok  	github.com/GermanDZ/software-factory/internal/product	1.079s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	177.026s
ok  	github.com/GermanDZ/software-factory/internal/state	97.438s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.101s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.090s
ok  	github.com/GermanDZ/software-factory/steps	1.930s
ok  	github.com/GermanDZ/software-factory/tools/bench	55.189s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	67.750s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	79.892s
ok  	github.com/GermanDZ/software-factory/tools/smoke	12.701s
ok  	github.com/GermanDZ/software-factory/tools/stage	23.189s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.666s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ec1c2bd0b558d7e58f7618e6c9db483af0b39cc7: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
