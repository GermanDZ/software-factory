---
tool: gate
command: make check
sha: 0997b8979061e6a6b718bcc953eb450d90db2285
result: pass
exit: 0
tree: 99f4d9e407f8f16ee808f12cedd68905f4c97ff7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 3b83b671d308a697c0d40a8b6ecc1389d026238c0753564af10e8639ebf8b0e7
signed: "no"
smoke_command: make smoke
smoke_sha: 0997b8979061e6a6b718bcc953eb450d90db2285
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0997b8979061e6a6b718bcc953eb450d90db2285, exit 0. The full output is gate.log, sha256 3b83b671d308a697c0d40a8b6ecc1389d026238c0753564af10e8639ebf8b0e7. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	158.275s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.235s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.642s
ok  	github.com/GermanDZ/software-factory/internal/items	0.935s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.224s
ok  	github.com/GermanDZ/software-factory/internal/runner	22.181s
ok  	github.com/GermanDZ/software-factory/internal/state	33.539s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.540s
ok  	github.com/GermanDZ/software-factory/steps	0.128s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.989s
ok  	github.com/GermanDZ/software-factory/tools/process	3.364s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0997b8979061e6a6b718bcc953eb450d90db2285: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
