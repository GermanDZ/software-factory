---
tool: gate
command: make check
sha: 4f00f00592e6d0d31ef2f6b572b083e067b20a49
result: pass
exit: 0
tree: cac9539939e37022da9daf75cf81299449edf17f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: af658565085b91a53abb12ed597b5e8d7943858d2a53b46ff628ed8e323db6b9
signed: "no"
smoke_command: make smoke
smoke_sha: 4f00f00592e6d0d31ef2f6b572b083e067b20a49
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 4f00f00592e6d0d31ef2f6b572b083e067b20a49, exit 0. The full output is gate.log, sha256 af658565085b91a53abb12ed597b5e8d7943858d2a53b46ff628ed8e323db6b9. The last 27 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.813s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	72.440s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	88.303s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	78.059s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	75.163s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	75.854s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	45.141s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.135s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.110s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.384s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	81.464s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.292s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.868s
ok  	github.com/GermanDZ/software-factory/internal/items	3.277s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.169s
ok  	github.com/GermanDZ/software-factory/internal/runner	88.412s
ok  	github.com/GermanDZ/software-factory/internal/state	39.774s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.817s
ok  	github.com/GermanDZ/software-factory/steps	0.532s
ok  	github.com/GermanDZ/software-factory/tools/bench	32.143s
ok  	github.com/GermanDZ/software-factory/tools/process	37.374s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4f00f00592e6d0d31ef2f6b572b083e067b20a49: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
