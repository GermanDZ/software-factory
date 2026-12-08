---
tool: gate
command: make check
sha: aa8aa3d58636fefc6b90c284b87e46550e7be5fb
result: pass
exit: 0
tree: 2b482f3cae5033dd1fb51f0e4b1ab81ebebac612
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: dc65b79a42e44abce8b6c19e8cfc316ad0985745a48a21cf88bb1d187fec43e1
signed: "no"
smoke_command: make smoke
smoke_sha: aa8aa3d58636fefc6b90c284b87e46550e7be5fb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at aa8aa3d58636fefc6b90c284b87e46550e7be5fb, exit 0. The full output is gate.log, sha256 dc65b79a42e44abce8b6c19e8cfc316ad0985745a48a21cf88bb1d187fec43e1. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	44.136s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	57.277s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	44.765s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	49.019s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.129s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.152s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.715s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	26.768s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.693s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.108s
ok  	github.com/GermanDZ/software-factory/internal/items	0.492s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.114s
ok  	github.com/GermanDZ/software-factory/internal/product	0.252s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	99.343s
ok  	github.com/GermanDZ/software-factory/internal/state	45.894s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.297s
ok  	github.com/GermanDZ/software-factory/internal/tools	5.313s
ok  	github.com/GermanDZ/software-factory/steps	0.482s
ok  	github.com/GermanDZ/software-factory/tools/bench	22.437s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	25.435s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	27.905s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.191s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.930s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.402s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at aa8aa3d58636fefc6b90c284b87e46550e7be5fb: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
