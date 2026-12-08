---
tool: gate
command: make check
sha: 3d001ba1d1b8bb43ec739adefa2da742f60f9b85
result: pass
exit: 0
tree: 1a6075bc74110d637643b9a8f441fa41c6ecdedb
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b379e087e305b640b1bdf2f31f4897ac03c565fe8d4d507e7c4e5d8cc047acbb
signed: "no"
smoke_command: make smoke
smoke_sha: 3d001ba1d1b8bb43ec739adefa2da742f60f9b85
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 3d001ba1d1b8bb43ec739adefa2da742f60f9b85, exit 0. The full output is gate.log, sha256 b379e087e305b640b1bdf2f31f4897ac03c565fe8d4d507e7c4e5d8cc047acbb. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	143.615s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	128.989s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	110.121s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	127.062s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.284s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.259s
ok  	github.com/GermanDZ/software-factory/internal/brief	17.086s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	57.310s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	4.009s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	11.215s
ok  	github.com/GermanDZ/software-factory/internal/items	3.119s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.289s
ok  	github.com/GermanDZ/software-factory/internal/product	1.318s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	157.262s
ok  	github.com/GermanDZ/software-factory/internal/state	91.696s
ok  	github.com/GermanDZ/software-factory/internal/testgit	4.235s
ok  	github.com/GermanDZ/software-factory/internal/tools	8.512s
ok  	github.com/GermanDZ/software-factory/steps	1.554s
ok  	github.com/GermanDZ/software-factory/tools/bench	53.411s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	63.755s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	71.670s
ok  	github.com/GermanDZ/software-factory/tools/smoke	11.942s
ok  	github.com/GermanDZ/software-factory/tools/stage	29.281s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.401s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3d001ba1d1b8bb43ec739adefa2da742f60f9b85: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
