---
tool: gate
command: make check
sha: 710e1068a089ad6610f2473701c925739bc84e99
result: pass
exit: 0
tree: 6a9f98258580cc919a2d1d412fd87f06209b1d45
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e2221563c48d2d231b7823f8e57807d241d57e55452b13e6562c0c92bb2eed9b
signed: "no"
smoke_command: make smoke
smoke_sha: 710e1068a089ad6610f2473701c925739bc84e99
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 710e1068a089ad6610f2473701c925739bc84e99, exit 0. The full output is gate.log, sha256 e2221563c48d2d231b7823f8e57807d241d57e55452b13e6562c0c92bb2eed9b. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	97.496s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	122.793s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	113.859s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	123.316s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	110.223s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	113.828s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.245s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.227s
ok  	github.com/GermanDZ/software-factory/internal/brief	14.473s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	118.902s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.592s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.800s
ok  	github.com/GermanDZ/software-factory/internal/items	3.893s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.399s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	193.697s
ok  	github.com/GermanDZ/software-factory/internal/state	55.174s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.379s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.160s
ok  	github.com/GermanDZ/software-factory/steps	1.443s
ok  	github.com/GermanDZ/software-factory/tools/bench	65.482s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	118.020s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	82.024s
ok  	github.com/GermanDZ/software-factory/tools/smoke	10.948s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 710e1068a089ad6610f2473701c925739bc84e99: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
