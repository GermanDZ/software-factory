---
tool: gate
command: make check
sha: 46bfb0582d9e065a07f09e1ef6856ad86eb740b6
result: pass
exit: 0
tree: f61a1031e07db2150e9ea2582d9e5b0aa6a14e2f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8e9bac3b492c67501bb4a137e255401fa0dca8f303abb21ce4ee29d17ee3810f
signed: "no"
---

# Gate: pass

`make check` at 46bfb0582d9e065a07f09e1ef6856ad86eb740b6, exit 0. The full output is gate.log, sha256 8e9bac3b492c67501bb4a137e255401fa0dca8f303abb21ce4ee29d17ee3810f. The last 12 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	122.009s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.315s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.276s
ok  	github.com/GermanDZ/software-factory/internal/items	0.981s
ok  	github.com/GermanDZ/software-factory/internal/runner	9.260s
ok  	github.com/GermanDZ/software-factory/internal/state	19.203s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.659s
ok  	github.com/GermanDZ/software-factory/steps	0.135s
ok  	github.com/GermanDZ/software-factory/tools/process	3.086s
go build -o bin/factory ./cmd/factory
```
