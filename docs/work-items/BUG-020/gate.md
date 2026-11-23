---
tool: gate
command: make check
sha: af5e70251e9c374d0946dd694b1b04174380f506
result: pass
exit: 0
tree: cb46ee2a385adffcca7d59823c3935e72764db38
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f298b030d47c798407274301e5167f007a4277302f3bde2ea93ac861a4d63ee3
signed: "no"
smoke_command: make smoke
smoke_sha: af5e70251e9c374d0946dd694b1b04174380f506
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at af5e70251e9c374d0946dd694b1b04174380f506, exit 0. The full output is gate.log, sha256 f298b030d47c798407274301e5167f007a4277302f3bde2ea93ac861a4d63ee3. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	71.494s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	91.189s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	81.641s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	87.761s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	88.107s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	78.552s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.151s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.116s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.993s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	88.715s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.287s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.888s
ok  	github.com/GermanDZ/software-factory/internal/items	2.728s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.176s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	137.815s
ok  	github.com/GermanDZ/software-factory/internal/state	37.292s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.912s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.834s
ok  	github.com/GermanDZ/software-factory/steps	0.796s
ok  	github.com/GermanDZ/software-factory/tools/bench	46.833s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	81.714s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	44.697s
ok  	github.com/GermanDZ/software-factory/tools/smoke	7.823s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at af5e70251e9c374d0946dd694b1b04174380f506: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
