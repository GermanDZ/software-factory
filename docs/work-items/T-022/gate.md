---
tool: gate
command: make check
sha: c9398276b54b537256d49a5931c414a7c332bb6f
result: pass
exit: 0
tree: cf56f661519ef97174c8522b6a048c07350f6239
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: aa7c4814ad118a3d3dcb90921ba5936a7530e4f61e98c5970f823ce74bbd7de3
signed: "no"
---

# Gate: pass

`make check` at c9398276b54b537256d49a5931c414a7c332bb6f, exit 0. The full output is gate.log, sha256 aa7c4814ad118a3d3dcb90921ba5936a7530e4f61e98c5970f823ce74bbd7de3. The last 12 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	92.797s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.153s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.078s
ok  	github.com/GermanDZ/software-factory/internal/items	0.777s
ok  	github.com/GermanDZ/software-factory/internal/runner	4.080s
ok  	github.com/GermanDZ/software-factory/internal/state	16.611s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.475s
ok  	github.com/GermanDZ/software-factory/steps	0.201s
ok  	github.com/GermanDZ/software-factory/tools/process	2.503s
go build -o bin/factory ./cmd/factory
```
