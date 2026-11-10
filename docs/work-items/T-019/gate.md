---
tool: gate
command: make check
sha: fdac007164f7db8ff2ed887daf426861f35abe24
result: pass
exit: 0
tree: e5cef95d1a7f7600bb580fa273ddb06c0e7b0ce0
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ce887340908b22ff128391f4620f7a960167fccdddb319a9eb288332ad5149e3
signed: "no"
---

# Gate: pass

`make check` at fdac007164f7db8ff2ed887daf426861f35abe24, exit 0. The full output is gate.log, sha256 ce887340908b22ff128391f4620f7a960167fccdddb319a9eb288332ad5149e3. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	204.431s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.359s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.474s
ok  	github.com/GermanDZ/software-factory/internal/items	1.236s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.353s
ok  	github.com/GermanDZ/software-factory/internal/runner	9.567s
ok  	github.com/GermanDZ/software-factory/internal/state	19.973s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.742s
ok  	github.com/GermanDZ/software-factory/steps	0.257s
ok  	github.com/GermanDZ/software-factory/tools/process	3.871s
go build -o bin/factory ./cmd/factory
```
