---
tool: gate
command: make check
sha: 71b17edd440a9c200a165003b5b1e674cbd9c225
result: pass
exit: 0
tree: 0e7babbd7a83c7b3841169f1f957d764a86659f1
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 0cc96fd101c283a65b0d1f6c7b8630a155652c87d2824f91faf9bb2005ff927c
signed: "no"
smoke_command: make smoke
smoke_sha: 71b17edd440a9c200a165003b5b1e674cbd9c225
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 71b17edd440a9c200a165003b5b1e674cbd9c225, exit 0. The full output is gate.log, sha256 0cc96fd101c283a65b0d1f6c7b8630a155652c87d2824f91faf9bb2005ff927c. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.695s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	71.373s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	89.275s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	74.645s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	81.404s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	85.366s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	73.679s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.139s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.100s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.596s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	86.931s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.187s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.550s
ok  	github.com/GermanDZ/software-factory/internal/items	2.616s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.139s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	130.140s
ok  	github.com/GermanDZ/software-factory/internal/state	38.025s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.534s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.807s
ok  	github.com/GermanDZ/software-factory/steps	0.565s
ok  	github.com/GermanDZ/software-factory/tools/bench	46.212s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.384s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	42.742s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 71b17edd440a9c200a165003b5b1e674cbd9c225: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
