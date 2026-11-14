---
tool: gate
command: make check
sha: ec5d421eca8d9cc745e850d05be4d415873d5249
result: pass
exit: 0
tree: cd16ecd99d81ee866cb234b2760121dde619345b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 971a3ee60ca4f6a6fe7f326e49f1143ba67306c325ea8891950920ce019db3b6
signed: "no"
smoke_command: make smoke
smoke_sha: ec5d421eca8d9cc745e850d05be4d415873d5249
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at ec5d421eca8d9cc745e850d05be4d415873d5249, exit 0. The full output is gate.log, sha256 971a3ee60ca4f6a6fe7f326e49f1143ba67306c325ea8891950920ce019db3b6. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	211.035s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.122s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.783s
ok  	github.com/GermanDZ/software-factory/internal/items	0.866s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.235s
ok  	github.com/GermanDZ/software-factory/internal/runner	74.071s
ok  	github.com/GermanDZ/software-factory/internal/state	58.787s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.595s
ok  	github.com/GermanDZ/software-factory/steps	0.155s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.841s
ok  	github.com/GermanDZ/software-factory/tools/process	3.294s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ec5d421eca8d9cc745e850d05be4d415873d5249: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
