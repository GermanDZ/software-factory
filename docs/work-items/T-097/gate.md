---
tool: gate
command: make check
sha: 0f40ac1f9bda5055c81bc9ca814ad057f8dce686
result: pass
exit: 0
tree: 5fd037dcf0c6a00e2bcd33544da032c35d4c3498
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cc9fba22394aad0154d7795952db1643ebdb9cb3ef021894d9eeb1fd6f741e8c
signed: "no"
smoke_command: make smoke
smoke_sha: 0f40ac1f9bda5055c81bc9ca814ad057f8dce686
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0f40ac1f9bda5055c81bc9ca814ad057f8dce686, exit 0. The full output is gate.log, sha256 cc9fba22394aad0154d7795952db1643ebdb9cb3ef021894d9eeb1fd6f741e8c. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	136.036s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	149.063s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	131.521s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	136.367s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.265s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.155s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.792s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	66.070s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	4.483s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	9.879s
ok  	github.com/GermanDZ/software-factory/internal/items	4.636s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.247s
ok  	github.com/GermanDZ/software-factory/internal/product	2.050s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	184.881s
ok  	github.com/GermanDZ/software-factory/internal/state	100.262s
ok  	github.com/GermanDZ/software-factory/internal/testgit	6.201s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.826s
ok  	github.com/GermanDZ/software-factory/steps	2.539s
ok  	github.com/GermanDZ/software-factory/tools/bench	50.853s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	57.234s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	78.428s
ok  	github.com/GermanDZ/software-factory/tools/smoke	16.246s
ok  	github.com/GermanDZ/software-factory/tools/stage	34.836s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	14.769s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0f40ac1f9bda5055c81bc9ca814ad057f8dce686: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
