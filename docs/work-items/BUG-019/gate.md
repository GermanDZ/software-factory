---
tool: gate
command: make check
sha: 98af873476060d5a1300a716405cd1c3121146d9
result: pass
exit: 0
tree: 83ff8dac1600695596871830168e121a0b1587f2
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e447d1c8d1e53634a5026b8fcbbbcc26e33d16ee0b660e4d8efd4e702ec6c97d
signed: "no"
smoke_command: make smoke
smoke_sha: 98af873476060d5a1300a716405cd1c3121146d9
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 98af873476060d5a1300a716405cd1c3121146d9, exit 0. The full output is gate.log, sha256 e447d1c8d1e53634a5026b8fcbbbcc26e33d16ee0b660e4d8efd4e702ec6c97d. The last 16 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	311.047s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.249s
ok  	github.com/GermanDZ/software-factory/internal/brief	26.787s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	146.517s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.170s
ok  	github.com/GermanDZ/software-factory/internal/items	2.243s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.256s
ok  	github.com/GermanDZ/software-factory/internal/runner	202.189s
ok  	github.com/GermanDZ/software-factory/internal/state	125.653s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.181s
ok  	github.com/GermanDZ/software-factory/steps	0.583s
ok  	github.com/GermanDZ/software-factory/tools/bench	106.354s
ok  	github.com/GermanDZ/software-factory/tools/process	98.946s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 98af873476060d5a1300a716405cd1c3121146d9: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
