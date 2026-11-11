---
tool: gate
command: make check
sha: 09ef1ad66a049744dbd8db317de726877b4b084d
result: pass
exit: 0
tree: e0404832eb9e3a7d150984266a05eba11d52bb87
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 85fc3c9e284cdabcd75aa8051e16356790b0c77ff876233b5fd2056c87a0121b
signed: "no"
smoke_command: make smoke
smoke_sha: 09ef1ad66a049744dbd8db317de726877b4b084d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 78ca1aae3e3602922b01d359dc8951edf7d287d0cde6eb25c78a04c95eac93d0
---

# Gate: pass

`make check` at 09ef1ad66a049744dbd8db317de726877b4b084d, exit 0. The full output is gate.log, sha256 85fc3c9e284cdabcd75aa8051e16356790b0c77ff876233b5fd2056c87a0121b. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	134.412s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.240s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.238s
ok  	github.com/GermanDZ/software-factory/internal/items	0.871s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.236s
ok  	github.com/GermanDZ/software-factory/internal/runner	18.204s
ok  	github.com/GermanDZ/software-factory/internal/state	22.096s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.584s
ok  	github.com/GermanDZ/software-factory/steps	0.128s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.894s
ok  	github.com/GermanDZ/software-factory/tools/process	2.684s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 09ef1ad66a049744dbd8db317de726877b4b084d: pass (exit 0). The full output is smoke.log, sha256 78ca1aae3e3602922b01d359dc8951edf7d287d0cde6eb25c78a04c95eac93d0. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-plan
smoke: factory next is T-1
smoke: factory brief T-1 names sf-plan T-1 A smoke item
smoke: pass
```
