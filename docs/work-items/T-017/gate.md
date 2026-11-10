---
tool: gate
command: make check
sha: b24abb6b2343fc25e4dc4f542decfcf4d13d97dc
result: pass
exit: 0
---

# Gate: pass

`make check` at b24abb6b2343fc25e4dc4f542decfcf4d13d97dc, exit 0. The last 12 lines of its output:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	73.573s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.215s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.042s
ok  	github.com/GermanDZ/software-factory/internal/items	0.748s
ok  	github.com/GermanDZ/software-factory/internal/runner	4.058s
ok  	github.com/GermanDZ/software-factory/internal/state	16.186s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.505s
ok  	github.com/GermanDZ/software-factory/steps	0.187s
ok  	github.com/GermanDZ/software-factory/tools/process	2.388s
go build -o bin/factory ./cmd/factory
```
