---
tool: gate
command: make check
sha: efbfa614bbeb271eed4ed09965846d4cf670dd82
result: pass
exit: 0
tree: d4e9f69cd22e40ac4b05d3eea2ac5be8281a791a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b7d1134db01f459b79595e1a72e19fe02eeeed97b975c155d601d3aa0a90e1bd
signed: "no"
---

# Gate: pass

`make check` at efbfa614bbeb271eed4ed09965846d4cf670dd82, exit 0. The full output is gate.log, sha256 b7d1134db01f459b79595e1a72e19fe02eeeed97b975c155d601d3aa0a90e1bd. The last 12 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	86.753s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.400s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.200s
ok  	github.com/GermanDZ/software-factory/internal/items	0.917s
ok  	github.com/GermanDZ/software-factory/internal/runner	4.300s
ok  	github.com/GermanDZ/software-factory/internal/state	15.749s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.646s
ok  	github.com/GermanDZ/software-factory/steps	0.366s
ok  	github.com/GermanDZ/software-factory/tools/process	2.462s
go build -o bin/factory ./cmd/factory
```
