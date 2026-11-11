---
tool: gate
command: make check
sha: d392ffbff05ff698d309504f81400e3822441451
result: pass
exit: 0
tree: a059b841f2e6985f597b1eefb7724ad18686bdc6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e801215d163106529d0cb8511b71a43430874d748d2f40ba5cdf89d3ceeab946
signed: "no"
---

# Gate: pass

`make check` at d392ffbff05ff698d309504f81400e3822441451, exit 0. The full output is gate.log, sha256 e801215d163106529d0cb8511b71a43430874d748d2f40ba5cdf89d3ceeab946. The last 14 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	115.886s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.350s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.280s
ok  	github.com/GermanDZ/software-factory/internal/items	0.990s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.346s
ok  	github.com/GermanDZ/software-factory/internal/runner	11.067s
ok  	github.com/GermanDZ/software-factory/internal/state	17.743s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.562s
ok  	github.com/GermanDZ/software-factory/steps	0.244s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.047s
ok  	github.com/GermanDZ/software-factory/tools/process	2.754s
go build -o bin/factory ./cmd/factory
```
