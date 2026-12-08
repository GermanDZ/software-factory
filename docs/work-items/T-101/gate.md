---
tool: gate
command: make check
sha: 7f90630e5bfca5feef51df029d912dc97e2f620e
result: pass
exit: 0
tree: 883b7e0668a8c7c8821f51526f911b96b6dd03cb
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d15eb410a41bde73109d0e188282ca753ff8d6df4a5072631aca499aa805fb96
signed: "no"
smoke_command: make smoke
smoke_sha: 7f90630e5bfca5feef51df029d912dc97e2f620e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 7f90630e5bfca5feef51df029d912dc97e2f620e, exit 0. The full output is gate.log, sha256 d15eb410a41bde73109d0e188282ca753ff8d6df4a5072631aca499aa805fb96. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	117.243s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	111.874s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	95.047s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	112.391s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.197s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.134s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.691s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	47.620s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.500s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	9.001s
ok  	github.com/GermanDZ/software-factory/internal/items	2.703s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.197s
ok  	github.com/GermanDZ/software-factory/internal/product	0.980s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	138.619s
ok  	github.com/GermanDZ/software-factory/internal/state	85.066s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.280s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.849s
ok  	github.com/GermanDZ/software-factory/steps	1.757s
ok  	github.com/GermanDZ/software-factory/tools/bench	47.840s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	51.390s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	57.420s
ok  	github.com/GermanDZ/software-factory/tools/smoke	11.361s
ok  	github.com/GermanDZ/software-factory/tools/stage	23.154s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.343s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7f90630e5bfca5feef51df029d912dc97e2f620e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
