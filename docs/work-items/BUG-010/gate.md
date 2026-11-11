---
tool: gate
command: make check
sha: f268ca5791dfc41b8c80c71e282aa59ce55bbd24
result: pass
exit: 0
tree: 531f0326c0197783f344c43d61136bdad15e3b62
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: af09ced1e16fd6bac75ace876afb29faabfac8943ea1ecf54d051d6b6091a2cf
signed: "no"
---

# Gate: pass

`make check` at f268ca5791dfc41b8c80c71e282aa59ce55bbd24, exit 0. The full output is gate.log, sha256 af09ced1e16fd6bac75ace876afb29faabfac8943ea1ecf54d051d6b6091a2cf. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	200.359s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.229s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.727s
ok  	github.com/GermanDZ/software-factory/internal/items	0.871s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.227s
ok  	github.com/GermanDZ/software-factory/internal/runner	9.886s
ok  	github.com/GermanDZ/software-factory/internal/state	16.576s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.589s
ok  	github.com/GermanDZ/software-factory/steps	0.130s
ok  	github.com/GermanDZ/software-factory/tools/process	2.678s
go build -o bin/factory ./cmd/factory
```
