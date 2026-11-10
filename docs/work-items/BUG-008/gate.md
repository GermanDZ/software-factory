---
tool: gate
command: make check
sha: d260d0d0468479b1a4d6953fa9e517555d09410f
result: pass
exit: 0
tree: 814135b568b5ea70f9a72c47b6a4504c6d90054f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 906c34b0d8d7d352dbf5e9bfc1f34cac325270e875894710068b6bf4ff375b43
signed: "no"
---

# Gate: pass

`make check` at d260d0d0468479b1a4d6953fa9e517555d09410f, exit 0. The full output is gate.log, sha256 906c34b0d8d7d352dbf5e9bfc1f34cac325270e875894710068b6bf4ff375b43. The last 12 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	146.378s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.188s
ok  	github.com/GermanDZ/software-factory/internal/brief	11.239s
ok  	github.com/GermanDZ/software-factory/internal/items	1.007s
ok  	github.com/GermanDZ/software-factory/internal/runner	12.220s
ok  	github.com/GermanDZ/software-factory/internal/state	30.620s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.572s
ok  	github.com/GermanDZ/software-factory/steps	0.291s
ok  	github.com/GermanDZ/software-factory/tools/process	3.984s
go build -o bin/factory ./cmd/factory
```
