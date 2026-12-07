---
tool: gate
command: make check
sha: 2b3382811c5fd34526172bd87823ec97fb038ecb
result: pass
exit: 0
tree: b310a8d9fbfbee2ad820d924888b6c5579fcd405
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 685d792f1bd0ad0e02ef30a6c97e30325831d45b42b56f840606fef02993af7a
signed: "no"
smoke_command: make smoke
smoke_sha: 2b3382811c5fd34526172bd87823ec97fb038ecb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 2b3382811c5fd34526172bd87823ec97fb038ecb, exit 0. The full output is gate.log, sha256 685d792f1bd0ad0e02ef30a6c97e30325831d45b42b56f840606fef02993af7a. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	115.096s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	125.343s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	87.871s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	98.866s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.034s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.011s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.932s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	46.873s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.133s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.655s
ok  	github.com/GermanDZ/software-factory/internal/items	2.634s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.101s
ok  	github.com/GermanDZ/software-factory/internal/product	0.905s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	152.606s
ok  	github.com/GermanDZ/software-factory/internal/state	96.465s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.345s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.568s
ok  	github.com/GermanDZ/software-factory/steps	1.280s
ok  	github.com/GermanDZ/software-factory/tools/bench	50.339s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	56.830s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	64.438s
ok  	github.com/GermanDZ/software-factory/tools/smoke	13.433s
ok  	github.com/GermanDZ/software-factory/tools/stage	23.356s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.112s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 2b3382811c5fd34526172bd87823ec97fb038ecb: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
