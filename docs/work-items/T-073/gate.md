---
tool: gate
command: make check
sha: 0a23e6894c7ce4adfb88d9b99901e0b8220c21c6
result: pass
exit: 0
tree: e2d43d6f66e1a433718659a6834929791315a4c4
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 81c7177913aabbacc121131717a45ecca48cf1a21bead46d585708641dd262ff
signed: "no"
smoke_command: make smoke
smoke_sha: 0a23e6894c7ce4adfb88d9b99901e0b8220c21c6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0a23e6894c7ce4adfb88d9b99901e0b8220c21c6, exit 0. The full output is gate.log, sha256 81c7177913aabbacc121131717a45ecca48cf1a21bead46d585708641dd262ff. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	66.857s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	85.990s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	79.612s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	93.039s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	75.792s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	76.532s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.134s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.099s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.979s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	85.448s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.523s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.106s
ok  	github.com/GermanDZ/software-factory/internal/items	2.534s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.208s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	128.138s
ok  	github.com/GermanDZ/software-factory/internal/state	37.064s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.562s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.791s
ok  	github.com/GermanDZ/software-factory/steps	0.982s
ok  	github.com/GermanDZ/software-factory/tools/bench	44.364s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	76.304s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	44.533s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.296s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0a23e6894c7ce4adfb88d9b99901e0b8220c21c6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
