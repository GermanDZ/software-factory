---
tool: gate
command: make check
sha: 88208fc9fc585aaaba30547ec0bce60866c0a34d
result: pass
exit: 0
tree: 38978431cc6f837e7ec495fc647c03e408647e94
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cc3760bf183be12d89e80a729978aba3825355e1524ab4e6838f1536026898d6
signed: "no"
smoke_command: make smoke
smoke_sha: 88208fc9fc585aaaba30547ec0bce60866c0a34d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 88208fc9fc585aaaba30547ec0bce60866c0a34d, exit 0. The full output is gate.log, sha256 cc3760bf183be12d89e80a729978aba3825355e1524ab4e6838f1536026898d6. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	113.688s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	117.285s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	85.547s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	103.687s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.052s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.021s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.192s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	44.792s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.038s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.364s
ok  	github.com/GermanDZ/software-factory/internal/items	3.186s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.057s
ok  	github.com/GermanDZ/software-factory/internal/product	1.011s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	147.337s
ok  	github.com/GermanDZ/software-factory/internal/state	89.992s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.849s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.813s
ok  	github.com/GermanDZ/software-factory/steps	1.606s
ok  	github.com/GermanDZ/software-factory/tools/bench	44.309s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	53.047s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	52.780s
ok  	github.com/GermanDZ/software-factory/tools/smoke	9.951s
ok  	github.com/GermanDZ/software-factory/tools/stage	20.179s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.276s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 88208fc9fc585aaaba30547ec0bce60866c0a34d: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
