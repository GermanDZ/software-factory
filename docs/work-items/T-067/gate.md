---
tool: gate
command: make check
sha: 8bbcaa2c7489318d7be05651e033c3c52103aafb
result: pass
exit: 0
tree: 30e63243c347cbfd3395bd87ce7f8ff9f0a5368e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 33bad74e4ecbb31c501fd2e2e644fa3accb2095823ec24bd7b22b2808cc3a989
signed: "no"
smoke_command: make smoke
smoke_sha: 8bbcaa2c7489318d7be05651e033c3c52103aafb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 8bbcaa2c7489318d7be05651e033c3c52103aafb, exit 0. The full output is gate.log, sha256 33bad74e4ecbb31c501fd2e2e644fa3accb2095823ec24bd7b22b2808cc3a989. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	6.179s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	56.100s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	72.364s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	62.668s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	58.343s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	56.883s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	55.105s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.141s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.100s
ok  	github.com/GermanDZ/software-factory/internal/brief	4.817s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	67.753s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.343s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.998s
ok  	github.com/GermanDZ/software-factory/internal/items	2.596s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.155s
ok  	github.com/GermanDZ/software-factory/internal/runner	83.597s
ok  	github.com/GermanDZ/software-factory/internal/state	29.714s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.593s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.721s
ok  	github.com/GermanDZ/software-factory/steps	0.208s
ok  	github.com/GermanDZ/software-factory/tools/bench	40.281s
ok  	github.com/GermanDZ/software-factory/tools/process	49.757s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 8bbcaa2c7489318d7be05651e033c3c52103aafb: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
