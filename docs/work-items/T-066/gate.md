---
tool: gate
command: make check
sha: e64ba2e904cdb5441aa3f2d6c65ad912bdc9e77d
result: pass
exit: 0
tree: f2095dfc563a03c6133a8fe9c8ede22a5da6cf2f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 677774f53b282d9524f240c1c72565f9f1f5d2be35bdad7a4bfdc9f97a5b2b1d
signed: "no"
smoke_command: make smoke
smoke_sha: e64ba2e904cdb5441aa3f2d6c65ad912bdc9e77d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e64ba2e904cdb5441aa3f2d6c65ad912bdc9e77d, exit 0. The full output is gate.log, sha256 677774f53b282d9524f240c1c72565f9f1f5d2be35bdad7a4bfdc9f97a5b2b1d. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	17.536s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	75.702s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	94.297s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	85.102s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	78.141s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	82.308s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	79.878s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.256s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.239s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.680s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	90.824s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.510s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.824s
ok  	github.com/GermanDZ/software-factory/internal/items	2.260s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.258s
ok  	github.com/GermanDZ/software-factory/internal/runner	128.689s
ok  	github.com/GermanDZ/software-factory/internal/state	34.172s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.758s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.091s
ok  	github.com/GermanDZ/software-factory/steps	0.708s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.098s
ok  	github.com/GermanDZ/software-factory/tools/process	47.789s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e64ba2e904cdb5441aa3f2d6c65ad912bdc9e77d: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
