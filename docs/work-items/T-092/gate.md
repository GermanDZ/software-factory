---
tool: gate
command: make check
sha: d88d7ef3000af638019f340478d85180c0c862e4
result: pass
exit: 0
tree: 2bca80836dcdead63381f4460f6e2a6ce69388fd
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 0df3dc7e7dbaaa7005e2a3243374c7ef069b09124e24f2b7159f62e1c41e142f
signed: "no"
smoke_command: make smoke
smoke_sha: d88d7ef3000af638019f340478d85180c0c862e4
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at d88d7ef3000af638019f340478d85180c0c862e4, exit 0. The full output is gate.log, sha256 0df3dc7e7dbaaa7005e2a3243374c7ef069b09124e24f2b7159f62e1c41e142f. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	126.981s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	143.502s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	103.292s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	109.731s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.026s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.014s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.628s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	46.821s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.346s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.922s
ok  	github.com/GermanDZ/software-factory/internal/items	2.736s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.033s
ok  	github.com/GermanDZ/software-factory/internal/product	1.352s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	167.261s
ok  	github.com/GermanDZ/software-factory/internal/state	101.175s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.776s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.408s
ok  	github.com/GermanDZ/software-factory/steps	1.764s
ok  	github.com/GermanDZ/software-factory/tools/bench	52.960s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	53.419s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	73.914s
ok  	github.com/GermanDZ/software-factory/tools/smoke	13.780s
ok  	github.com/GermanDZ/software-factory/tools/stage	24.345s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.801s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d88d7ef3000af638019f340478d85180c0c862e4: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
