---
tool: gate
command: make check
sha: 0cba78ad5f68b8b6886d68ba628dd52f2e547624
result: pass
exit: 0
tree: 7beb55ead716fba39ac3521e5b4b06ad1804d7b5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8b1044b23bf96475df41542c6d97a91adf51e6747c7eceb20afe0802749cc7e9
signed: "no"
smoke_command: make smoke
smoke_sha: 0cba78ad5f68b8b6886d68ba628dd52f2e547624
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0cba78ad5f68b8b6886d68ba628dd52f2e547624, exit 0. The full output is gate.log, sha256 8b1044b23bf96475df41542c6d97a91adf51e6747c7eceb20afe0802749cc7e9. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	77.230s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	96.810s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	89.126s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	98.998s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	85.188s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	83.878s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.245s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.283s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.394s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	96.231s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.275s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.079s
ok  	github.com/GermanDZ/software-factory/internal/items	3.131s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.266s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	156.701s
ok  	github.com/GermanDZ/software-factory/internal/state	53.590s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.082s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.130s
ok  	github.com/GermanDZ/software-factory/steps	0.797s
ok  	github.com/GermanDZ/software-factory/tools/bench	57.498s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	99.614s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	56.825s
ok  	github.com/GermanDZ/software-factory/tools/smoke	10.035s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0cba78ad5f68b8b6886d68ba628dd52f2e547624: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
