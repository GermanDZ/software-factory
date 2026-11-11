---
tool: gate
command: make check
sha: 4f7cf56e920cf3719054a36b932e303aaf9b94a7
result: pass
exit: 0
tree: 9ec7ae5ee68a2cb6425a4457ed0b443aa36f57a6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 18eecf8ad83325d20fabae2d7fa5763406b3cc626fb84c5872140a7f4e150c24
signed: "no"
---

# Gate: pass

`make check` at 4f7cf56e920cf3719054a36b932e303aaf9b94a7, exit 0. The full output is gate.log, sha256 18eecf8ad83325d20fabae2d7fa5763406b3cc626fb84c5872140a7f4e150c24. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	132.300s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.357s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.731s
ok  	github.com/GermanDZ/software-factory/internal/items	0.895s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.351s
ok  	github.com/GermanDZ/software-factory/internal/runner	14.608s
ok  	github.com/GermanDZ/software-factory/internal/state	35.482s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.555s
ok  	github.com/GermanDZ/software-factory/steps	0.237s
ok  	github.com/GermanDZ/software-factory/tools/process	2.514s
go build -o bin/factory ./cmd/factory
```
