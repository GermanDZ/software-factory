---
tool: gate
command: make check
sha: a3cb32f48a76e9d00eb8302d9c184dacd39db524
result: pass
exit: 0
tree: 85dbf295dda61724ef56df5bb1dcff7f0d1f09cc
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b7e000d7a35a3367c3a0b213f467c4c443f087ae55ea7d17352f7cff08d352d0
signed: "no"
smoke_command: make smoke
smoke_sha: a3cb32f48a76e9d00eb8302d9c184dacd39db524
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at a3cb32f48a76e9d00eb8302d9c184dacd39db524, exit 0. The full output is gate.log, sha256 b7e000d7a35a3367c3a0b213f467c4c443f087ae55ea7d17352f7cff08d352d0. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	185.543s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.122s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.563s
ok  	github.com/GermanDZ/software-factory/internal/items	0.799s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.114s
ok  	github.com/GermanDZ/software-factory/internal/runner	36.672s
ok  	github.com/GermanDZ/software-factory/internal/state	47.903s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.442s
ok  	github.com/GermanDZ/software-factory/steps	0.214s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.477s
ok  	github.com/GermanDZ/software-factory/tools/process	2.892s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a3cb32f48a76e9d00eb8302d9c184dacd39db524: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
