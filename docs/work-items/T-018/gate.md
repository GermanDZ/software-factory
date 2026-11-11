---
tool: gate
command: make check
sha: 4dd6affb6a32c9edb26ec8dd354e178244c78424
result: pass
exit: 0
tree: 7db88a3e7ae70236cc53fe0607ba367d58f1d8eb
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 66c9d7d7c7f98783cc2c2803c71cdb709085033248a8b1e8ba5d903363987d9f
signed: "no"
smoke_command: ""
smoke_sha: ""
smoke_result: none
smoke_exit: 0
smoke_log: ""
smoke_log_sha256: ""
---

# Gate: pass

`make check` at 4dd6affb6a32c9edb26ec8dd354e178244c78424, exit 0. The full output is gate.log, sha256 66c9d7d7c7f98783cc2c2803c71cdb709085033248a8b1e8ba5d903363987d9f. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	283.490s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.259s
ok  	github.com/GermanDZ/software-factory/internal/brief	12.977s
ok  	github.com/GermanDZ/software-factory/internal/items	1.189s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.250s
ok  	github.com/GermanDZ/software-factory/internal/runner	18.492s
ok  	github.com/GermanDZ/software-factory/internal/state	30.844s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.677s
ok  	github.com/GermanDZ/software-factory/steps	0.146s
ok  	github.com/GermanDZ/software-factory/tools/process	5.457s
go build -o bin/factory ./cmd/factory
```

## Smoke

No smoke command is declared (commands.smoke).
