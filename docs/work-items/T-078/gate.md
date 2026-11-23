---
tool: gate
command: make check
sha: 533400165825731e282dd9e2c36b3d67882cb576
result: pass
exit: 0
tree: a5ff86a1f3223774a462d81b73e9c124078a0cba
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ace78004ea8f4d23695f6b4634e4f24dab8be090c40b4425cfb6c5dcde842a17
signed: "no"
smoke_command: make smoke
smoke_sha: 533400165825731e282dd9e2c36b3d67882cb576
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 533400165825731e282dd9e2c36b3d67882cb576, exit 0. The full output is gate.log, sha256 ace78004ea8f4d23695f6b4634e4f24dab8be090c40b4425cfb6c5dcde842a17. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	111.840s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	105.127s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	115.643s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	105.378s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	106.945s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.157s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.117s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.471s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	108.887s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.639s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.471s
ok  	github.com/GermanDZ/software-factory/internal/items	2.905s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.200s
ok  	github.com/GermanDZ/software-factory/internal/product	1.571s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	178.774s
ok  	github.com/GermanDZ/software-factory/internal/state	57.042s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.952s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.013s
ok  	github.com/GermanDZ/software-factory/steps	1.048s
ok  	github.com/GermanDZ/software-factory/tools/bench	57.508s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	111.225s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	67.820s
ok  	github.com/GermanDZ/software-factory/tools/smoke	9.958s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 533400165825731e282dd9e2c36b3d67882cb576: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
