---
tool: gate
command: make check
sha: a41b832742e3a9a498b8db2652040ec711fc2884
result: pass
exit: 0
tree: ffca770252957b3bcff6182fc38b9843dbf71f5d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5087994bb16dad584dbe5429040c783897b0f151540dd5a7f17dd54c2f8af0ee
signed: "no"
---

# Gate: pass

`make check` at a41b832742e3a9a498b8db2652040ec711fc2884, exit 0. The full output is gate.log, sha256 5087994bb16dad584dbe5429040c783897b0f151540dd5a7f17dd54c2f8af0ee. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	115.465s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.232s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.431s
ok  	github.com/GermanDZ/software-factory/internal/items	0.773s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.222s
ok  	github.com/GermanDZ/software-factory/internal/runner	9.377s
ok  	github.com/GermanDZ/software-factory/internal/state	16.059s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.468s
ok  	github.com/GermanDZ/software-factory/steps	0.230s
ok  	github.com/GermanDZ/software-factory/tools/process	2.557s
go build -o bin/factory ./cmd/factory
```
