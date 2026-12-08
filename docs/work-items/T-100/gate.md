---
tool: gate
command: make check
sha: c140e7e0ac36d36ed06cf56a2a340fafd8800cdf
result: pass
exit: 0
tree: 08be7da719af02be9c7e500c9a3e94ba0f5d79e9
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e2219fa953a4702c6eb4dfe0112526dc44915e149471eeecc982cfa66e89db50
signed: "no"
smoke_command: make smoke
smoke_sha: c140e7e0ac36d36ed06cf56a2a340fafd8800cdf
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at c140e7e0ac36d36ed06cf56a2a340fafd8800cdf, exit 0. The full output is gate.log, sha256 e2219fa953a4702c6eb4dfe0112526dc44915e149471eeecc982cfa66e89db50. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	114.438s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	120.924s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	93.080s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	95.363s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.158s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.108s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.439s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	47.481s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.488s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.659s
ok  	github.com/GermanDZ/software-factory/internal/items	2.722s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.169s
ok  	github.com/GermanDZ/software-factory/internal/product	1.168s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.346s
ok  	github.com/GermanDZ/software-factory/internal/state	85.973s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.657s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.502s
ok  	github.com/GermanDZ/software-factory/steps	1.588s
ok  	github.com/GermanDZ/software-factory/tools/bench	49.658s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	62.103s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	77.690s
ok  	github.com/GermanDZ/software-factory/tools/smoke	11.949s
ok  	github.com/GermanDZ/software-factory/tools/stage	27.111s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.663s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at c140e7e0ac36d36ed06cf56a2a340fafd8800cdf: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
