---
tool: gate
command: make check
sha: 6f46a4fa2781f7882cc259f0eb01abea1f7579ac
result: pass
exit: 0
tree: c793db94109e5466368e802e4a6dbaf6675b34a5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f97251095456c6233c03e66f092ee23ea5f8d16f12c38c4dff330e44a5a4d317
signed: "no"
smoke_command: ""
smoke_sha: ""
smoke_result: none
smoke_exit: 0
smoke_log: ""
smoke_log_sha256: ""
---

# Gate: pass

`make check` at 6f46a4fa2781f7882cc259f0eb01abea1f7579ac, exit 0. The full output is gate.log, sha256 f97251095456c6233c03e66f092ee23ea5f8d16f12c38c4dff330e44a5a4d317. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	465.171s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.296s
ok  	github.com/GermanDZ/software-factory/internal/brief	43.892s
ok  	github.com/GermanDZ/software-factory/internal/items	4.141s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.364s
ok  	github.com/GermanDZ/software-factory/internal/runner	59.913s
ok  	github.com/GermanDZ/software-factory/internal/state	105.104s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.092s
ok  	github.com/GermanDZ/software-factory/steps	0.437s
ok  	github.com/GermanDZ/software-factory/tools/process	17.553s
go build -o bin/factory ./cmd/factory
```

## Smoke

No smoke command is declared (commands.smoke).
