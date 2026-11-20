---
tool: gate
command: make check
sha: a9a586deea560e41404288789f8b98f9a1147aea
result: pass
exit: 0
tree: fa589a0e66d46df7418b7a5dd4072e009f4a31a8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f6cf39c5003b96f81a98fcfd8598da39c150ed5b1c9985339411b78e19310c0a
signed: "no"
smoke_command: make smoke
smoke_sha: a9a586deea560e41404288789f8b98f9a1147aea
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at a9a586deea560e41404288789f8b98f9a1147aea, exit 0. The full output is gate.log, sha256 f6cf39c5003b96f81a98fcfd8598da39c150ed5b1c9985339411b78e19310c0a. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	15.260s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	67.602s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	85.080s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	75.607s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	74.406s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	79.656s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	70.562s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.133s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.111s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.023s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	83.397s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.216s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.422s
ok  	github.com/GermanDZ/software-factory/internal/items	3.053s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.136s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	121.124s
ok  	github.com/GermanDZ/software-factory/internal/state	42.592s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.677s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.914s
ok  	github.com/GermanDZ/software-factory/steps	0.584s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.701s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.036s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	51.450s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a9a586deea560e41404288789f8b98f9a1147aea: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
