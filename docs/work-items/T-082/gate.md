---
tool: gate
command: make check
sha: be3fda72928dfa49f1df9b1407a879f2ebd9c188
result: pass
exit: 0
tree: 17bdd0bd7b0f647766d2f6a784e28753341cfaed
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8542717b0adb0ec4f54decc9214bc3b7ac237ef455394bb514632e446ead8fe0
signed: "no"
smoke_command: make smoke
smoke_sha: be3fda72928dfa49f1df9b1407a879f2ebd9c188
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at be3fda72928dfa49f1df9b1407a879f2ebd9c188, exit 0. The full output is gate.log, sha256 8542717b0adb0ec4f54decc9214bc3b7ac237ef455394bb514632e446ead8fe0. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	132.518s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	154.257s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	119.063s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	121.314s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.220s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.108s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.913s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	147.808s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.300s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.630s
ok  	github.com/GermanDZ/software-factory/internal/items	3.268s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.211s
ok  	github.com/GermanDZ/software-factory/internal/product	2.672s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	290.678s
ok  	github.com/GermanDZ/software-factory/internal/state	85.386s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.690s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.621s
ok  	github.com/GermanDZ/software-factory/steps	1.691s
ok  	github.com/GermanDZ/software-factory/tools/bench	96.190s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	184.103s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	93.615s
ok  	github.com/GermanDZ/software-factory/tools/smoke	28.828s
ok  	github.com/GermanDZ/software-factory/tools/stage	27.671s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at be3fda72928dfa49f1df9b1407a879f2ebd9c188: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
