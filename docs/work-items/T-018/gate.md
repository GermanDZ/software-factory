---
tool: gate
command: make check
sha: 2d46d064847f28d2efc39341bd19ccdb289f433b
result: pass
exit: 0
tree: f64e17d2d450e1b722b345c562f10797a25338ed
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 10a0ad2bbb58fa3e56f131d86509362d245f6f9111267134706d0529543f1725
signed: "no"
smoke_command: ""
smoke_sha: ""
smoke_result: none
smoke_exit: 0
smoke_log: ""
smoke_log_sha256: ""
---

# Gate: pass

`make check` at 2d46d064847f28d2efc39341bd19ccdb289f433b, exit 0. The full output is gate.log, sha256 10a0ad2bbb58fa3e56f131d86509362d245f6f9111267134706d0529543f1725. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	313.368s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.684s
ok  	github.com/GermanDZ/software-factory/internal/brief	30.735s
ok  	github.com/GermanDZ/software-factory/internal/items	3.838s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.614s
ok  	github.com/GermanDZ/software-factory/internal/runner	42.039s
ok  	github.com/GermanDZ/software-factory/internal/state	71.253s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.874s
ok  	github.com/GermanDZ/software-factory/steps	0.446s
ok  	github.com/GermanDZ/software-factory/tools/process	11.693s
go build -o bin/factory ./cmd/factory
```

## Smoke

No smoke command is declared (commands.smoke).
