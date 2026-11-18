---
tool: gate
command: make check
sha: 9e3794fd3e5113d9f570df10e1f65be24d066466
result: pass
exit: 0
tree: 2c448157aec0511ea9f9e285eb2f388876d8a91b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 30ef5f6cdfc08aa7b32ccebc41c66d783be3c53a84767239e5e9073a9cb6c0c4
signed: "no"
smoke_command: make smoke
smoke_sha: 9e3794fd3e5113d9f570df10e1f65be24d066466
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 9e3794fd3e5113d9f570df10e1f65be24d066466, exit 0. The full output is gate.log, sha256 30ef5f6cdfc08aa7b32ccebc41c66d783be3c53a84767239e5e9073a9cb6c0c4. The last 15 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	298.436s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.581s
ok  	github.com/GermanDZ/software-factory/internal/brief	22.681s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	35.945s
ok  	github.com/GermanDZ/software-factory/internal/items	1.239s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.558s
ok  	github.com/GermanDZ/software-factory/internal/runner	104.742s
ok  	github.com/GermanDZ/software-factory/internal/state	98.110s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.601s
ok  	github.com/GermanDZ/software-factory/steps	0.340s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.207s
ok  	github.com/GermanDZ/software-factory/tools/process	21.510s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 9e3794fd3e5113d9f570df10e1f65be24d066466: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
