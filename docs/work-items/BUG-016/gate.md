---
tool: gate
command: make check
sha: 3055a0e94b2c0df37993cbb039b55dea1a940f2a
result: pass
exit: 0
tree: 5c1fd215e824fc1f63c5ac72474f00456d67cb38
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 233fa326536052b2d3a5d23da44388d40c7a1ea75bc9d8357a21625b3d44afc0
signed: "no"
smoke_command: make smoke
smoke_sha: 3055a0e94b2c0df37993cbb039b55dea1a940f2a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 3055a0e94b2c0df37993cbb039b55dea1a940f2a, exit 0. The full output is gate.log, sha256 233fa326536052b2d3a5d23da44388d40c7a1ea75bc9d8357a21625b3d44afc0. The last 28 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	7.859s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	65.577s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	82.540s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	70.751s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	67.551s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	63.606s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	62.433s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.270s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.223s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.259s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	77.506s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.991s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.233s
ok  	github.com/GermanDZ/software-factory/internal/items	2.510s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.269s
ok  	github.com/GermanDZ/software-factory/internal/runner	88.698s
ok  	github.com/GermanDZ/software-factory/internal/state	33.949s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.854s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.850s
ok  	github.com/GermanDZ/software-factory/steps	0.379s
ok  	github.com/GermanDZ/software-factory/tools/bench	36.930s
ok  	github.com/GermanDZ/software-factory/tools/process	49.619s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3055a0e94b2c0df37993cbb039b55dea1a940f2a: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
