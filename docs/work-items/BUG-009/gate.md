---
tool: gate
command: make check
sha: 167af74ec940a8537201e6dcb15a4347848a9444
result: pass
exit: 0
tree: d1af98f7a5b6909623382e4ab10057e0f2288f57
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 553a1787dc13fff84dfc15a381fde0a0cb4be51682f70d7e17bbfd1de32feb93
signed: "no"
---

# Gate: pass

`make check` at 167af74ec940a8537201e6dcb15a4347848a9444, exit 0. The full output is gate.log, sha256 553a1787dc13fff84dfc15a381fde0a0cb4be51682f70d7e17bbfd1de32feb93. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	168.797s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.180s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.679s
ok  	github.com/GermanDZ/software-factory/internal/items	0.738s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.174s
ok  	github.com/GermanDZ/software-factory/internal/runner	15.112s
ok  	github.com/GermanDZ/software-factory/internal/state	20.719s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.431s
ok  	github.com/GermanDZ/software-factory/steps	0.125s
ok  	github.com/GermanDZ/software-factory/tools/process	2.426s
go build -o bin/factory ./cmd/factory
```
