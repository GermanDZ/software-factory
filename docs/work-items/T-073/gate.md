---
tool: gate
command: make check
sha: e59b8de235f3c371108555ea6666938f316a7c22
result: pass
exit: 0
tree: 69646e6d2bbd45979646d0b2fe0706482911afc5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 975b9b2059cc49067b65a10902d72f5716486ca252ae51fc46985eda4c770f62
signed: "no"
smoke_command: make smoke
smoke_sha: e59b8de235f3c371108555ea6666938f316a7c22
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e59b8de235f3c371108555ea6666938f316a7c22, exit 0. The full output is gate.log, sha256 975b9b2059cc49067b65a10902d72f5716486ca252ae51fc46985eda4c770f62. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	66.587s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	84.203s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	76.323s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	85.724s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	81.727s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	71.618s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.348s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.216s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.695s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	84.313s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.323s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.254s
ok  	github.com/GermanDZ/software-factory/internal/items	2.669s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.272s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	121.765s
ok  	github.com/GermanDZ/software-factory/internal/state	33.722s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.817s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.009s
ok  	github.com/GermanDZ/software-factory/steps	0.912s
ok  	github.com/GermanDZ/software-factory/tools/bench	44.895s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	76.154s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	40.479s
ok  	github.com/GermanDZ/software-factory/tools/smoke	7.296s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e59b8de235f3c371108555ea6666938f316a7c22: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
