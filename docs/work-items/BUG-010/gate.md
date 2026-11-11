---
tool: gate
command: make check
sha: 576b1add1d0ff9e16ec55bd9b7bdf9c4a1a7e38a
result: pass
exit: 0
tree: c38ac9f0e635392743278d2917cf88bd7e2f1851
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ccbf8e6f5e114de3691eaceae09f1d76a4c19da8c7f20a4796bc7cb6bb9b4730
signed: "no"
---

# Gate: pass

`make check` at 576b1add1d0ff9e16ec55bd9b7bdf9c4a1a7e38a, exit 0. The full output is gate.log, sha256 ccbf8e6f5e114de3691eaceae09f1d76a4c19da8c7f20a4796bc7cb6bb9b4730. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	141.227s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.156s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.317s
ok  	github.com/GermanDZ/software-factory/internal/items	0.877s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.151s
ok  	github.com/GermanDZ/software-factory/internal/runner	11.755s
ok  	github.com/GermanDZ/software-factory/internal/state	21.237s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.652s
ok  	github.com/GermanDZ/software-factory/steps	0.128s
ok  	github.com/GermanDZ/software-factory/tools/process	3.559s
go build -o bin/factory ./cmd/factory
```
