---
tool: gate
command: make check
sha: 9b11dfb4e515b44eba4498a4cdf09015be3aa5b6
result: pass
exit: 0
tree: 4b3bd1714d5152c71b066e2e15848995fa2c80e2
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a77cb0d21210dd54c2783a18282644700f9b98a2236c47b5d46337a6eb47f726
signed: "no"
smoke_command: make smoke
smoke_sha: 9b11dfb4e515b44eba4498a4cdf09015be3aa5b6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 9b11dfb4e515b44eba4498a4cdf09015be3aa5b6, exit 0. The full output is gate.log, sha256 a77cb0d21210dd54c2783a18282644700f9b98a2236c47b5d46337a6eb47f726. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	12.115s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	68.506s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	86.966s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	74.391s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	85.346s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	76.006s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	76.133s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.124s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.106s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.412s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	85.079s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.446s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.564s
ok  	github.com/GermanDZ/software-factory/internal/items	2.812s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.289s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	134.804s
ok  	github.com/GermanDZ/software-factory/internal/state	45.307s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.676s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.027s
ok  	github.com/GermanDZ/software-factory/steps	0.985s
ok  	github.com/GermanDZ/software-factory/tools/bench	52.455s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	43.395s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	52.719s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 9b11dfb4e515b44eba4498a4cdf09015be3aa5b6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
