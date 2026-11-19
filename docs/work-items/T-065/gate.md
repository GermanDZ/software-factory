---
tool: gate
command: make check
sha: 95451f5876b2ab0527784c87c9d045eb73945cc4
result: pass
exit: 0
tree: de0a8bc5fab6b5b6d58af1d1e61483440b27f1aa
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c51ca331d2f55845c25bd7b3124b7ac4f6a827114608b123dfc777f88c3346ba
signed: "no"
smoke_command: make smoke
smoke_sha: 95451f5876b2ab0527784c87c9d045eb73945cc4
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 95451f5876b2ab0527784c87c9d045eb73945cc4, exit 0. The full output is gate.log, sha256 c51ca331d2f55845c25bd7b3124b7ac4f6a827114608b123dfc777f88c3346ba. The last 27 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.827s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	71.191s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	84.952s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	72.878s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	70.898s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	70.247s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	38.416s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.305s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.238s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.546s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	76.449s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.624s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	6.322s
ok  	github.com/GermanDZ/software-factory/internal/items	2.521s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.256s
ok  	github.com/GermanDZ/software-factory/internal/runner	80.685s
ok  	github.com/GermanDZ/software-factory/internal/state	42.182s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.815s
ok  	github.com/GermanDZ/software-factory/steps	0.275s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.458s
ok  	github.com/GermanDZ/software-factory/tools/process	32.463s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 95451f5876b2ab0527784c87c9d045eb73945cc4: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
