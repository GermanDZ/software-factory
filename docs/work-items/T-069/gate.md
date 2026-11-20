---
tool: gate
command: make check
sha: d55359020387627785c370b85f0bd51d3e6252b1
result: pass
exit: 0
tree: ba7432b1b8fa40563155095fc2a57d6923eed619
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f119a3e22a365988a1ca6fe8b0c24233e670ebad96833c21efcea3f206c0a739
signed: "no"
smoke_command: make smoke
smoke_sha: d55359020387627785c370b85f0bd51d3e6252b1
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at d55359020387627785c370b85f0bd51d3e6252b1, exit 0. The full output is gate.log, sha256 f119a3e22a365988a1ca6fe8b0c24233e670ebad96833c21efcea3f206c0a739. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	6.658s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	72.305s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	83.760s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	74.604s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	73.254s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	69.056s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	35.762s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.268s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.222s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.692s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	77.081s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.372s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.805s
ok  	github.com/GermanDZ/software-factory/internal/items	3.116s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.270s
ok  	github.com/GermanDZ/software-factory/internal/runner	88.018s
ok  	github.com/GermanDZ/software-factory/internal/state	43.920s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.105s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.786s
ok  	github.com/GermanDZ/software-factory/steps	0.334s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.687s
ok  	github.com/GermanDZ/software-factory/tools/process	32.927s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d55359020387627785c370b85f0bd51d3e6252b1: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
