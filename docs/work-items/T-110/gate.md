---
tool: gate
command: make check
sha: 67d0a30c48af99978e37e1fd370dba676830c03f
result: pass
exit: 0
tree: a896653bc762ae5911314b0646759b49d4329333
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 2b1fcb5e2ec3aa7879785e90811276acefa2a6c43b9f3d05da96aa6858488bb3
signed: "no"
smoke_command: make smoke
smoke_sha: 67d0a30c48af99978e37e1fd370dba676830c03f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 67d0a30c48af99978e37e1fd370dba676830c03f, exit 0. The full output is gate.log, sha256 2b1fcb5e2ec3aa7879785e90811276acefa2a6c43b9f3d05da96aa6858488bb3. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	31.440s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	35.241s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	27.911s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	28.353s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.121s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.223s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.851s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	9.252s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.256s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.769s
ok  	github.com/GermanDZ/software-factory/internal/items	0.334s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.109s
ok  	github.com/GermanDZ/software-factory/internal/product	0.191s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	89.383s
ok  	github.com/GermanDZ/software-factory/internal/state	37.256s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.572s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.694s
ok  	github.com/GermanDZ/software-factory/steps	0.290s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.343s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.939s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	29.451s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.861s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.079s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.435s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 67d0a30c48af99978e37e1fd370dba676830c03f: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
