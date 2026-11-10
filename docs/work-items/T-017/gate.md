---
tool: gate
command: make check
sha: f713e6445f9c9438d4f89384fc4339951687ce3c
result: pass
exit: 0
---

# Gate: pass

`make check` at f713e6445f9c9438d4f89384fc4339951687ce3c, exit 0. The last 12 lines of its output:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	73.772s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.226s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.060s
ok  	github.com/GermanDZ/software-factory/internal/items	0.749s
ok  	github.com/GermanDZ/software-factory/internal/runner	4.179s
ok  	github.com/GermanDZ/software-factory/internal/state	16.698s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.400s
ok  	github.com/GermanDZ/software-factory/steps	0.231s
ok  	github.com/GermanDZ/software-factory/tools/process	2.438s
go build -o bin/factory ./cmd/factory
```
