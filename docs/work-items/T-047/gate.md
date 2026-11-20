---
tool: gate
command: make check
sha: bf918fd6b0645df4e1fac06901ebb9a1f2934c0a
result: pass
exit: 0
tree: f3febf62b36d4d76b21c498ff0e674826bb5cc9f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: daa81ab0b18f37c8d71787cb83b52f685727cfc2fb880623ad6c351a84250db1
signed: "no"
smoke_command: make smoke
smoke_sha: bf918fd6b0645df4e1fac06901ebb9a1f2934c0a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at bf918fd6b0645df4e1fac06901ebb9a1f2934c0a, exit 0. The full output is gate.log, sha256 daa81ab0b18f37c8d71787cb83b52f685727cfc2fb880623ad6c351a84250db1. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	16.074s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	78.438s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	104.695s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	85.988s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	109.686s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	87.504s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	87.920s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.137s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.108s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.734s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	102.852s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.386s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.541s
ok  	github.com/GermanDZ/software-factory/internal/items	2.881s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.154s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	174.051s
ok  	github.com/GermanDZ/software-factory/internal/state	62.272s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.037s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.191s
ok  	github.com/GermanDZ/software-factory/steps	1.105s
ok  	github.com/GermanDZ/software-factory/tools/bench	66.442s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	54.069s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	66.604s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at bf918fd6b0645df4e1fac06901ebb9a1f2934c0a: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
