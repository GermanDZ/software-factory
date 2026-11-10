---
tool: gate
command: make check
sha: 2d7665bc6798d3747cbc3b0603031564c3098833
result: pass
exit: 0
tree: 4c65aaba478712d924f0ef884c12e432580d8195
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 6b2e5eba440f5fbc3e5cd639a6bb56aebe451fb4ac677135ff9772d39d61f903
signed: "no"
---

# Gate: pass

`make check` at 2d7665bc6798d3747cbc3b0603031564c3098833, exit 0. The full output is gate.log, sha256 6b2e5eba440f5fbc3e5cd639a6bb56aebe451fb4ac677135ff9772d39d61f903. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	119.134s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.234s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.314s
ok  	github.com/GermanDZ/software-factory/internal/items	0.765s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.230s
ok  	github.com/GermanDZ/software-factory/internal/runner	11.376s
ok  	github.com/GermanDZ/software-factory/internal/state	15.850s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.672s
ok  	github.com/GermanDZ/software-factory/steps	0.231s
ok  	github.com/GermanDZ/software-factory/tools/process	2.420s
go build -o bin/factory ./cmd/factory
```
