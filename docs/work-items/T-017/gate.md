---
tool: gate
command: make check
sha: 218847ebd5372df8b1a47cc395f97a50d65f078d
result: pass
exit: 0
---

# Gate: pass

`make check` at 218847ebd5372df8b1a47cc395f97a50d65f078d, exit 0. The last 12 lines of its output:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	69.810s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.259s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.987s
ok  	github.com/GermanDZ/software-factory/internal/items	0.802s
ok  	github.com/GermanDZ/software-factory/internal/runner	4.181s
ok  	github.com/GermanDZ/software-factory/internal/state	15.426s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.536s
ok  	github.com/GermanDZ/software-factory/steps	0.253s
ok  	github.com/GermanDZ/software-factory/tools/process	2.441s
go build -o bin/factory ./cmd/factory
```
