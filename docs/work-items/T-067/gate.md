---
tool: gate
command: make check
sha: ff0997068ac65ffb2576ad1d70ef1e56221a6ee3
result: pass
exit: 0
tree: bf29bdc851c7a62f014f1a2912ca9f4397fe25fd
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 58bdcfb528559ee031e777a62d09e4905d5a897e5c93e039e440478b20be2562
signed: "no"
smoke_command: make smoke
smoke_sha: ff0997068ac65ffb2576ad1d70ef1e56221a6ee3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ff0997068ac65ffb2576ad1d70ef1e56221a6ee3, exit 0. The full output is gate.log, sha256 58bdcfb528559ee031e777a62d09e4905d5a897e5c93e039e440478b20be2562. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	6.705s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	62.519s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	81.931s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	67.232s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	65.858s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	60.285s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	58.844s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.150s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.102s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.190s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	74.740s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.360s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.075s
ok  	github.com/GermanDZ/software-factory/internal/items	2.983s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.159s
ok  	github.com/GermanDZ/software-factory/internal/runner	87.000s
ok  	github.com/GermanDZ/software-factory/internal/state	31.391s
ok  	github.com/GermanDZ/software-factory/internal/testgit	2.100s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.827s
ok  	github.com/GermanDZ/software-factory/steps	0.346s
ok  	github.com/GermanDZ/software-factory/tools/bench	37.284s
ok  	github.com/GermanDZ/software-factory/tools/process	46.636s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ff0997068ac65ffb2576ad1d70ef1e56221a6ee3: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
