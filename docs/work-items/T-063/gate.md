---
tool: gate
command: make check
sha: 573624bc4ba81f003e6b82b783256c0c0a685b78
result: pass
exit: 0
tree: c2097778071d1061b50cf729191302fdf0c64132
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5c932e23d0317f6a385c94ca78788c8b83a8d9df7a94527d44a4c0b5f754d56e
signed: "no"
smoke_command: make smoke
smoke_sha: 573624bc4ba81f003e6b82b783256c0c0a685b78
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 573624bc4ba81f003e6b82b783256c0c0a685b78, exit 0. The full output is gate.log, sha256 5c932e23d0317f6a385c94ca78788c8b83a8d9df7a94527d44a4c0b5f754d56e. The last 24 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	32.718s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	93.676s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	103.655s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	101.826s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	85.937s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	85.536s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	42.815s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.136s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.108s
ok  	github.com/GermanDZ/software-factory/internal/brief	32.410s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	81.140s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.318s
ok  	github.com/GermanDZ/software-factory/internal/items	1.783s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.149s
ok  	github.com/GermanDZ/software-factory/internal/runner	92.257s
ok  	github.com/GermanDZ/software-factory/internal/state	60.133s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.708s
ok  	github.com/GermanDZ/software-factory/steps	0.294s
ok  	github.com/GermanDZ/software-factory/tools/bench	34.785s
ok  	github.com/GermanDZ/software-factory/tools/process	31.809s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 573624bc4ba81f003e6b82b783256c0c0a685b78: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
