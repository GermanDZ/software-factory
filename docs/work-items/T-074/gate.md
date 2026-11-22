---
tool: gate
command: make check
sha: 507e69c38117398217dfacdad4c22b03de9ab7ab
result: pass
exit: 0
tree: d2a136a76f7bc6094f90d24ff47a434b5f1b8ad6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 3d7415d3b8414cd34dd6a1c3102e05a2919b229f94d14c1265df7b59d206a4ab
signed: "no"
smoke_command: make smoke
smoke_sha: 507e69c38117398217dfacdad4c22b03de9ab7ab
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 507e69c38117398217dfacdad4c22b03de9ab7ab, exit 0. The full output is gate.log, sha256 3d7415d3b8414cd34dd6a1c3102e05a2919b229f94d14c1265df7b59d206a4ab. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	16.574s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	69.908s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	90.435s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	86.890s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	97.071s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	78.469s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	80.114s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.238s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.223s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.489s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	86.233s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.384s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.495s
ok  	github.com/GermanDZ/software-factory/internal/items	2.627s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.280s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	132.004s
ok  	github.com/GermanDZ/software-factory/internal/state	40.331s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.722s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.139s
ok  	github.com/GermanDZ/software-factory/steps	1.240s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.562s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.581s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	46.594s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 507e69c38117398217dfacdad4c22b03de9ab7ab: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
