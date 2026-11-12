---
tool: gate
command: make check
sha: 83eab95cf54124f00b6eae6b8553269724a7b34e
result: pass
exit: 0
tree: 9d366b880d25bcbfb3bb94b21d10d573ff772d7a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b3b97a1b1631a6e3e61809c48df1667d5e9a3f2a561e4c6caa2c1accbbe5afc4
signed: "no"
smoke_command: make smoke
smoke_sha: 83eab95cf54124f00b6eae6b8553269724a7b34e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 83eab95cf54124f00b6eae6b8553269724a7b34e, exit 0. The full output is gate.log, sha256 b3b97a1b1631a6e3e61809c48df1667d5e9a3f2a561e4c6caa2c1accbbe5afc4. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	264.646s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.335s
ok  	github.com/GermanDZ/software-factory/internal/brief	19.821s
ok  	github.com/GermanDZ/software-factory/internal/items	1.363s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.325s
ok  	github.com/GermanDZ/software-factory/internal/runner	55.095s
ok  	github.com/GermanDZ/software-factory/internal/state	66.226s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.883s
ok  	github.com/GermanDZ/software-factory/steps	0.164s
ok  	github.com/GermanDZ/software-factory/tools/bench	33.056s
ok  	github.com/GermanDZ/software-factory/tools/process	5.129s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 83eab95cf54124f00b6eae6b8553269724a7b34e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
