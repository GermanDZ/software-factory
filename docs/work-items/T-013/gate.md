---
tool: gate
command: make check
sha: 371175599cb2e311e1a05eabf0390cebdf69b440
result: pass
exit: 0
---

# Gate: pass

`make check` at 371175599cb2e311e1a05eabf0390cebdf69b440, exit 0. The last 12 lines of its output:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	66.125s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.137s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.585s
ok  	github.com/GermanDZ/software-factory/internal/items	0.668s
ok  	github.com/GermanDZ/software-factory/internal/runner	3.763s
ok  	github.com/GermanDZ/software-factory/internal/state	15.609s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.390s
ok  	github.com/GermanDZ/software-factory/steps	0.130s
ok  	github.com/GermanDZ/software-factory/tools/process	2.428s
go build -o bin/factory ./cmd/factory
```
