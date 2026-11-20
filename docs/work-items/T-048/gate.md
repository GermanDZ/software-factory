---
tool: gate
command: make check
sha: 4bb9161c24dc41d19308541e4fc295127da844b6
result: pass
exit: 0
tree: 4800bb56a934f3ecd702fa8b471526a1351036de
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 43d167cd1cd6f5266ca2a718fb0dc53d5d14add31ee6a9ec275e345328a38304
signed: "no"
smoke_command: make smoke
smoke_sha: 4bb9161c24dc41d19308541e4fc295127da844b6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 4bb9161c24dc41d19308541e4fc295127da844b6, exit 0. The full output is gate.log, sha256 43d167cd1cd6f5266ca2a718fb0dc53d5d14add31ee6a9ec275e345328a38304. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	11.847s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	67.225s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	86.937s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	78.980s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	86.058s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	81.998s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	75.427s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.150s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.241s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.986s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	86.121s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.294s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.567s
ok  	github.com/GermanDZ/software-factory/internal/items	2.333s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.173s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	124.367s
ok  	github.com/GermanDZ/software-factory/internal/state	40.500s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.672s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.079s
ok  	github.com/GermanDZ/software-factory/steps	0.965s
ok  	github.com/GermanDZ/software-factory/tools/bench	43.533s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	35.630s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	41.722s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4bb9161c24dc41d19308541e4fc295127da844b6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
