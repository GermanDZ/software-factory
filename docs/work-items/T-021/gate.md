---
tool: gate
command: make check
sha: e025f91e448d3dc49ceff2c0ac4bccb022b28946
result: pass
exit: 0
tree: 3be15f68b08cb4b7ec0c0f692bc4d9a94e709ac0
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 32c52f90765d1e738ca7f8383f0440d3c12fa1dbf06eb2b189678239aef7a369
signed: "no"
---

# Gate: pass

`make check` at e025f91e448d3dc49ceff2c0ac4bccb022b28946, exit 0. The full output is gate.log, sha256 32c52f90765d1e738ca7f8383f0440d3c12fa1dbf06eb2b189678239aef7a369. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	112.135s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.227s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.340s
ok  	github.com/GermanDZ/software-factory/internal/items	0.794s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.221s
ok  	github.com/GermanDZ/software-factory/internal/runner	9.521s
ok  	github.com/GermanDZ/software-factory/internal/state	15.921s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.516s
ok  	github.com/GermanDZ/software-factory/steps	0.242s
ok  	github.com/GermanDZ/software-factory/tools/process	2.415s
go build -o bin/factory ./cmd/factory
```
