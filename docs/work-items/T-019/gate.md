---
tool: gate
command: make check
sha: 10558b95a9b92b186f20b37f5b767d225a1dc8b5
result: pass
exit: 0
tree: 6df0d74cc7ba4fc9fdd0568ec9b32b7dccda14ab
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 85a98655e36bcf24929ca776aafd98e4c76fd53b11d5a77b2055566cca37ac45
signed: "no"
---

# Gate: pass

`make check` at 10558b95a9b92b186f20b37f5b767d225a1dc8b5, exit 0. The full output is gate.log, sha256 85a98655e36bcf24929ca776aafd98e4c76fd53b11d5a77b2055566cca37ac45. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	105.765s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.222s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.259s
ok  	github.com/GermanDZ/software-factory/internal/items	0.842s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.120s
ok  	github.com/GermanDZ/software-factory/internal/runner	7.420s
ok  	github.com/GermanDZ/software-factory/internal/state	15.936s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.527s
ok  	github.com/GermanDZ/software-factory/steps	0.324s
ok  	github.com/GermanDZ/software-factory/tools/process	2.602s
go build -o bin/factory ./cmd/factory
```
