---
tool: gate
command: make check
sha: 486c21a391246db9b451a00660bea77971df0d8c
result: pass
exit: 0
tree: 15f83f21c9914a227981f458f06c46e1f584368b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 3334139317448a09430468709494483637b7267cef4c2d7222732f32b6612893
signed: "no"
smoke_command: make smoke
smoke_sha: 486c21a391246db9b451a00660bea77971df0d8c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 486c21a391246db9b451a00660bea77971df0d8c, exit 0. The full output is gate.log, sha256 3334139317448a09430468709494483637b7267cef4c2d7222732f32b6612893. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	74.441s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	93.595s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	89.728s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	96.806s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	92.618s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	81.154s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.168s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.110s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.096s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	94.817s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.398s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.714s
ok  	github.com/GermanDZ/software-factory/internal/items	2.639s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.182s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	153.586s
ok  	github.com/GermanDZ/software-factory/internal/state	43.606s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.956s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.943s
ok  	github.com/GermanDZ/software-factory/steps	1.074s
ok  	github.com/GermanDZ/software-factory/tools/bench	52.882s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	92.384s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	50.635s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.163s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 486c21a391246db9b451a00660bea77971df0d8c: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
