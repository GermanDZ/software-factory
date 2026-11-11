---
tool: gate
command: make check
sha: 58ff08bcf1fc49385dde2c86179a00b6ad61dc26
result: pass
exit: 0
tree: 44550cad3486c96688fa3d4429b5760aa2aa1eea
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 83a1ab09bfd5cb6cd982a76a2d01d6ce112bac1fadf7211c138868d842d12c23
signed: "no"
---

# Gate: pass

`make check` at 58ff08bcf1fc49385dde2c86179a00b6ad61dc26, exit 0. The full output is gate.log, sha256 83a1ab09bfd5cb6cd982a76a2d01d6ce112bac1fadf7211c138868d842d12c23. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	119.275s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.133s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.607s
ok  	github.com/GermanDZ/software-factory/internal/items	0.737s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.129s
ok  	github.com/GermanDZ/software-factory/internal/runner	14.275s
ok  	github.com/GermanDZ/software-factory/internal/state	17.679s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.412s
ok  	github.com/GermanDZ/software-factory/steps	0.269s
ok  	github.com/GermanDZ/software-factory/tools/process	3.028s
go build -o bin/factory ./cmd/factory
```
