---
tool: gate
command: make check
sha: 74dc8a38c0ba6adf64b9a2a13b889bbec18553d3
result: pass
exit: 0
tree: 89ca8cc59c872782af494f6ebc6df2dc16c7f6b0
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 73881aa7439685bdc8f5df8fbe5e419ab6ace5b397851957482477bf00a1ea54
signed: "no"
smoke_command: make smoke
smoke_sha: 74dc8a38c0ba6adf64b9a2a13b889bbec18553d3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 74dc8a38c0ba6adf64b9a2a13b889bbec18553d3, exit 0. The full output is gate.log, sha256 73881aa7439685bdc8f5df8fbe5e419ab6ace5b397851957482477bf00a1ea54. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	40.602s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	42.162s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	25.976s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	35.519s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.242s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.225s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.713s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.359s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.497s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.927s
ok  	github.com/GermanDZ/software-factory/internal/items	0.382s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.187s
ok  	github.com/GermanDZ/software-factory/internal/product	0.279s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	118.246s
ok  	github.com/GermanDZ/software-factory/internal/state	38.695s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.670s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.696s
ok  	github.com/GermanDZ/software-factory/steps	0.294s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.411s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.065s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.690s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.701s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.555s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.254s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 74dc8a38c0ba6adf64b9a2a13b889bbec18553d3: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
