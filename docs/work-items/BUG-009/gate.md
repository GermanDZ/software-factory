---
tool: gate
command: make check
sha: b5496d0d238bc82b98ca9e76163aa2f375851217
result: pass
exit: 0
tree: 3006ac4cf36c85d55f5268f6218d149c3bf2007b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 18147bf4a8bae752a50bd7fdbb3640a64230ffc4cdb3be9051b677126459db18
signed: "no"
---

# Gate: pass

`make check` at b5496d0d238bc82b98ca9e76163aa2f375851217, exit 0. The full output is gate.log, sha256 18147bf4a8bae752a50bd7fdbb3640a64230ffc4cdb3be9051b677126459db18. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	112.469s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.298s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.335s
ok  	github.com/GermanDZ/software-factory/internal/items	0.868s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.296s
ok  	github.com/GermanDZ/software-factory/internal/runner	11.540s
ok  	github.com/GermanDZ/software-factory/internal/state	16.041s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.546s
ok  	github.com/GermanDZ/software-factory/steps	0.229s
ok  	github.com/GermanDZ/software-factory/tools/process	2.514s
go build -o bin/factory ./cmd/factory
```
