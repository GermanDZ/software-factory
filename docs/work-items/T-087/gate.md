---
tool: gate
command: make check
sha: 45c78c5b923c0cda3e98e7bdbe45525bc698e3a7
result: pass
exit: 0
tree: f5c9dc21baff9b94ece30f68e2b3e00164b8eb3e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1679b98bd3146de4ac4a9919a64c2d9736b87258fd76d8e3e18b9fa0f2514204
signed: "no"
smoke_command: make smoke
smoke_sha: 45c78c5b923c0cda3e98e7bdbe45525bc698e3a7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 45c78c5b923c0cda3e98e7bdbe45525bc698e3a7, exit 0. The full output is gate.log, sha256 1679b98bd3146de4ac4a9919a64c2d9736b87258fd76d8e3e18b9fa0f2514204. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	156.427s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	182.331s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	124.298s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	134.376s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.263s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.141s
ok  	github.com/GermanDZ/software-factory/internal/brief	13.029s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	54.943s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.380s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.548s
ok  	github.com/GermanDZ/software-factory/internal/items	2.630s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.331s
ok  	github.com/GermanDZ/software-factory/internal/product	1.506s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	201.066s
ok  	github.com/GermanDZ/software-factory/internal/state	110.448s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.443s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.067s
ok  	github.com/GermanDZ/software-factory/steps	2.310s
ok  	github.com/GermanDZ/software-factory/tools/bench	66.790s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	73.125s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	85.869s
ok  	github.com/GermanDZ/software-factory/tools/smoke	16.485s
ok  	github.com/GermanDZ/software-factory/tools/stage	28.524s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	13.814s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 45c78c5b923c0cda3e98e7bdbe45525bc698e3a7: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
