---
tool: gate
command: make check
sha: 5fba4c8633eccddfb2d9d3ad31c6a40026dbbfa9
result: pass
exit: 0
tree: 7fe20de7b6ea228409ab93e4b244ae522001f212
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5c8efa7d44b6125f3b323cd2b08e621fb350bb7b81d5d3a168f8e95df88e8fcd
signed: "no"
smoke_command: make smoke
smoke_sha: 5fba4c8633eccddfb2d9d3ad31c6a40026dbbfa9
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 5fba4c8633eccddfb2d9d3ad31c6a40026dbbfa9, exit 0. The full output is gate.log, sha256 5c8efa7d44b6125f3b323cd2b08e621fb350bb7b81d5d3a168f8e95df88e8fcd. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	112.839s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	134.539s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	103.291s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	120.291s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.253s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.223s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.384s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	48.207s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.513s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	9.529s
ok  	github.com/GermanDZ/software-factory/internal/items	3.285s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.390s
ok  	github.com/GermanDZ/software-factory/internal/product	1.866s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	160.325s
ok  	github.com/GermanDZ/software-factory/internal/state	94.893s
ok  	github.com/GermanDZ/software-factory/internal/testgit	4.573s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.614s
ok  	github.com/GermanDZ/software-factory/steps	2.923s
ok  	github.com/GermanDZ/software-factory/tools/bench	53.101s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	61.496s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	81.633s
ok  	github.com/GermanDZ/software-factory/tools/smoke	18.215s
ok  	github.com/GermanDZ/software-factory/tools/stage	32.711s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	14.285s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 5fba4c8633eccddfb2d9d3ad31c6a40026dbbfa9: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
