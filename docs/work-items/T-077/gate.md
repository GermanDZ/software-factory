---
tool: gate
command: make check
sha: ec69a47e69e37e1bcc80a1ec3ebc3d58da951758
result: pass
exit: 0
tree: 6d6f3696182ed871b24fdd0bc99d328e4ab33d14
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8201f6b86fef55414517d182ba99b0d6796025864ef835f3aa99b0793ebd5e6c
signed: "no"
smoke_command: make smoke
smoke_sha: ec69a47e69e37e1bcc80a1ec3ebc3d58da951758
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ec69a47e69e37e1bcc80a1ec3ebc3d58da951758, exit 0. The full output is gate.log, sha256 8201f6b86fef55414517d182ba99b0d6796025864ef835f3aa99b0793ebd5e6c. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	120.434s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	113.380s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	124.629s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	109.477s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	112.633s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.195s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.131s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.381s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	118.090s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.956s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.013s
ok  	github.com/GermanDZ/software-factory/internal/items	3.733s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.277s
ok  	github.com/GermanDZ/software-factory/internal/product	1.088s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	186.026s
ok  	github.com/GermanDZ/software-factory/internal/state	57.452s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.039s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.162s
ok  	github.com/GermanDZ/software-factory/steps	1.231s
ok  	github.com/GermanDZ/software-factory/tools/bench	58.787s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	119.738s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	66.605s
ok  	github.com/GermanDZ/software-factory/tools/smoke	10.835s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ec69a47e69e37e1bcc80a1ec3ebc3d58da951758: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
