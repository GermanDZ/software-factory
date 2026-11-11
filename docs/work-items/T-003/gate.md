---
tool: gate
command: make check
sha: 25e7fe095748c5df37044e383518e9603aac9e40
result: pass
exit: 0
tree: 3e40ce28ad2ca785a3e547d8eaed0906cc1e0192
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8cd67cf2efca03be4774193511cf8b661263ce69f07a26febcec903bca65fd64
signed: "no"
---

# Gate: pass

`make check` at 25e7fe095748c5df37044e383518e9603aac9e40, exit 0. The full output is gate.log, sha256 8cd67cf2efca03be4774193511cf8b661263ce69f07a26febcec903bca65fd64. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	162.603s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.312s
ok  	github.com/GermanDZ/software-factory/internal/brief	10.237s
ok  	github.com/GermanDZ/software-factory/internal/items	1.068s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.306s
ok  	github.com/GermanDZ/software-factory/internal/runner	21.476s
ok  	github.com/GermanDZ/software-factory/internal/state	27.317s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.593s
ok  	github.com/GermanDZ/software-factory/steps	0.140s
ok  	github.com/GermanDZ/software-factory/tools/process	3.454s
go build -o bin/factory ./cmd/factory
```
