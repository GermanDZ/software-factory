---
tool: gate
command: make check
sha: db7ba6b87f09951b2d95c05402492840b499b6b8
result: pass
exit: 0
tree: db20315eb6ec5acf1f7b679dacb64c6c1e01a9e8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 25f2429a0c4a1be1eaabfdaf2151b60366b25aaf56fa395c0f69a2c26bfbf649
signed: "no"
smoke_command: make smoke
smoke_sha: db7ba6b87f09951b2d95c05402492840b499b6b8
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at db7ba6b87f09951b2d95c05402492840b499b6b8, exit 0. The full output is gate.log, sha256 25f2429a0c4a1be1eaabfdaf2151b60366b25aaf56fa395c0f69a2c26bfbf649. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	261.210s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.259s
ok  	github.com/GermanDZ/software-factory/internal/brief	17.733s
ok  	github.com/GermanDZ/software-factory/internal/items	1.382s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.243s
ok  	github.com/GermanDZ/software-factory/internal/runner	42.961s
ok  	github.com/GermanDZ/software-factory/internal/state	68.542s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.763s
ok  	github.com/GermanDZ/software-factory/steps	0.280s
ok  	github.com/GermanDZ/software-factory/tools/bench	28.421s
ok  	github.com/GermanDZ/software-factory/tools/process	5.092s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at db7ba6b87f09951b2d95c05402492840b499b6b8: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
