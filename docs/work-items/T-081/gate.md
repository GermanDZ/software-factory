---
tool: gate
command: make check
sha: 294ee317eba4c671b888e9be29c806af3f3ce254
result: pass
exit: 0
tree: c4892348ee820a850be317dfbce15b1692eaa340
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 806563537a731b2fc34682dca351a21b25701897f1c95565314b76beb464031e
signed: "no"
smoke_command: make smoke
smoke_sha: 294ee317eba4c671b888e9be29c806af3f3ce254
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 294ee317eba4c671b888e9be29c806af3f3ce254, exit 0. The full output is gate.log, sha256 806563537a731b2fc34682dca351a21b25701897f1c95565314b76beb464031e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	99.122s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	101.196s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	97.568s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	92.139s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	90.284s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.133s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.101s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.545s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	98.251s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.498s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.914s
ok  	github.com/GermanDZ/software-factory/internal/items	2.487s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.264s
ok  	github.com/GermanDZ/software-factory/internal/product	1.275s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	168.517s
ok  	github.com/GermanDZ/software-factory/internal/state	47.157s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.954s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.960s
ok  	github.com/GermanDZ/software-factory/steps	1.376s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.303s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	89.363s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	47.004s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.069s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 294ee317eba4c671b888e9be29c806af3f3ce254: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
