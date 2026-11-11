---
tool: gate
command: make check
sha: fb7cdc1853aa2372fd40f6d4a88cd7d2ab9d2729
result: pass
exit: 0
tree: 655d1c4b7b6febe06fce82354662ad4f9dec2433
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 52fbcc2e7a4066053f38080dd884f253577af1a6987f6793b3b9740480f7c92b
signed: "no"
smoke_command: make smoke
smoke_sha: fb7cdc1853aa2372fd40f6d4a88cd7d2ab9d2729
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at fb7cdc1853aa2372fd40f6d4a88cd7d2ab9d2729, exit 0. The full output is gate.log, sha256 52fbcc2e7a4066053f38080dd884f253577af1a6987f6793b3b9740480f7c92b. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	143.758s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.240s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.610s
ok  	github.com/GermanDZ/software-factory/internal/items	0.883s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.236s
ok  	github.com/GermanDZ/software-factory/internal/runner	20.306s
ok  	github.com/GermanDZ/software-factory/internal/state	26.962s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.614s
ok  	github.com/GermanDZ/software-factory/steps	0.260s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.195s
ok  	github.com/GermanDZ/software-factory/tools/process	2.758s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at fb7cdc1853aa2372fd40f6d4a88cd7d2ab9d2729: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
