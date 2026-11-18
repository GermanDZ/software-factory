---
tool: gate
command: make check
sha: 0f0d186b4ef1bf723f3bc10047b54ffb9f44cf03
result: pass
exit: 0
tree: 653c09cbae21fd26b1dc649a261f8be93adea3e1
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 35eb1be31d1a8ecad7c799c6ee24c0171899ab86f9fcf61124b2b34beb33ab30
signed: "no"
smoke_command: make smoke
smoke_sha: 0f0d186b4ef1bf723f3bc10047b54ffb9f44cf03
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0f0d186b4ef1bf723f3bc10047b54ffb9f44cf03, exit 0. The full output is gate.log, sha256 35eb1be31d1a8ecad7c799c6ee24c0171899ab86f9fcf61124b2b34beb33ab30. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	141.795s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.230s
ok  	github.com/GermanDZ/software-factory/internal/brief	15.814s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	77.396s
ok  	github.com/GermanDZ/software-factory/internal/items	1.612s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.221s
ok  	github.com/GermanDZ/software-factory/internal/runner	130.288s
ok  	github.com/GermanDZ/software-factory/internal/state	65.788s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.997s
ok  	github.com/GermanDZ/software-factory/steps	0.322s
ok  	github.com/GermanDZ/software-factory/tools/bench	61.760s
ok  	github.com/GermanDZ/software-factory/tools/process	59.055s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0f0d186b4ef1bf723f3bc10047b54ffb9f44cf03: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
