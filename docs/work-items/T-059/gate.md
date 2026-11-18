---
tool: gate
command: make check
sha: e20248e379cdf9f3790cc25e4f0c086bfd42540e
result: pass
exit: 0
tree: 216df96f20d8f7c6ba30184fbf96873dc2b29d3c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b074e4f63134d67c3a0d8b3c8cf1bbc0a6f4879f868ae1ca62a52b3f55d6409d
signed: "no"
smoke_command: make smoke
smoke_sha: e20248e379cdf9f3790cc25e4f0c086bfd42540e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e20248e379cdf9f3790cc25e4f0c086bfd42540e, exit 0. The full output is gate.log, sha256 b074e4f63134d67c3a0d8b3c8cf1bbc0a6f4879f868ae1ca62a52b3f55d6409d. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	164.687s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.390s
ok  	github.com/GermanDZ/software-factory/internal/brief	18.168s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	88.077s
ok  	github.com/GermanDZ/software-factory/internal/items	1.888s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.381s
ok  	github.com/GermanDZ/software-factory/internal/runner	149.200s
ok  	github.com/GermanDZ/software-factory/internal/state	73.087s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.206s
ok  	github.com/GermanDZ/software-factory/steps	0.436s
ok  	github.com/GermanDZ/software-factory/tools/bench	70.240s
ok  	github.com/GermanDZ/software-factory/tools/process	68.055s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e20248e379cdf9f3790cc25e4f0c086bfd42540e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
