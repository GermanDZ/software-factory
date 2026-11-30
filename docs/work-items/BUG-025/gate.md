---
tool: gate
command: make check
sha: fec84c416969143c153a00ba99b67a93e8c8c42c
result: pass
exit: 0
tree: 6fdfe1be86b2f05717b5d9c034636d991251276d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 64b7d08fec2977e22d3e7f1bce259f8a2ba462368049308212319fd881ac9050
signed: "no"
smoke_command: make smoke
smoke_sha: fec84c416969143c153a00ba99b67a93e8c8c42c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at fec84c416969143c153a00ba99b67a93e8c8c42c, exit 0. The full output is gate.log, sha256 64b7d08fec2977e22d3e7f1bce259f8a2ba462368049308212319fd881ac9050. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	129.240s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	153.506s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	130.552s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	119.996s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.126s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.112s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.019s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	49.604s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.469s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	6.047s
ok  	github.com/GermanDZ/software-factory/internal/items	2.989s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.150s
ok  	github.com/GermanDZ/software-factory/internal/product	0.991s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	180.843s
ok  	github.com/GermanDZ/software-factory/internal/state	98.412s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.420s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.783s
ok  	github.com/GermanDZ/software-factory/steps	2.606s
ok  	github.com/GermanDZ/software-factory/tools/bench	59.588s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	62.275s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	82.751s
ok  	github.com/GermanDZ/software-factory/tools/smoke	18.464s
ok  	github.com/GermanDZ/software-factory/tools/stage	34.273s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.476s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at fec84c416969143c153a00ba99b67a93e8c8c42c: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
