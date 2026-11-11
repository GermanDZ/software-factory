---
tool: gate
command: make check
sha: 1f5c84fd0f54572aa9dbfe137e0e8dad2d98043e
result: pass
exit: 0
tree: 7d1f0bad9e5f0f676a2daa4be888655babcb5531
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1754755e9bd0797660a10278af5125cdd7cdef04e60998282e8c77494084e163
signed: "no"
smoke_command: ""
smoke_sha: ""
smoke_result: none
smoke_exit: 0
smoke_log: ""
smoke_log_sha256: ""
---

# Gate: pass

`make check` at 1f5c84fd0f54572aa9dbfe137e0e8dad2d98043e, exit 0. The full output is gate.log, sha256 1754755e9bd0797660a10278af5125cdd7cdef04e60998282e8c77494084e163. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	185.732s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.266s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.821s
ok  	github.com/GermanDZ/software-factory/internal/items	0.888s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.253s
ok  	github.com/GermanDZ/software-factory/internal/runner	11.575s
ok  	github.com/GermanDZ/software-factory/internal/state	18.268s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.526s
ok  	github.com/GermanDZ/software-factory/steps	0.127s
ok  	github.com/GermanDZ/software-factory/tools/process	2.637s
go build -o bin/factory ./cmd/factory
```

## Smoke

No smoke command is declared (commands.smoke).
