---
tool: gate
command: make check
sha: efc05710ad1321e9ef16abe46d1ce54e9ccc8211
result: pass
exit: 0
tree: 75be39c4f8d7baeb3e041375ed204c7960871c26
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c6b6b6e8e0b0f5019c6b4ce249f7aa57f76b90afabaf219d5fb927d754636aba
signed: "no"
---

# Gate: pass

`make check` at efc05710ad1321e9ef16abe46d1ce54e9ccc8211, exit 0. The full output is gate.log, sha256 c6b6b6e8e0b0f5019c6b4ce249f7aa57f76b90afabaf219d5fb927d754636aba. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	107.416s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.511s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.550s
ok  	github.com/GermanDZ/software-factory/internal/items	1.057s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.508s
ok  	github.com/GermanDZ/software-factory/internal/runner	9.896s
ok  	github.com/GermanDZ/software-factory/internal/state	15.958s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.706s
ok  	github.com/GermanDZ/software-factory/steps	0.235s
ok  	github.com/GermanDZ/software-factory/tools/process	2.501s
go build -o bin/factory ./cmd/factory
```
