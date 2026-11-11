---
tool: gate
command: make check
sha: 050ce8974d58fb431f3026648b31b66a3a325de8
result: pass
exit: 0
tree: 4f346f4130078ccd733bcf58adc934d48bc1a1cd
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 80b1a0c9d6630dce4aff757acbeb852106bd3046490bc88453f898793e252757
signed: "no"
---

# Gate: pass

`make check` at 050ce8974d58fb431f3026648b31b66a3a325de8, exit 0. The full output is gate.log, sha256 80b1a0c9d6630dce4aff757acbeb852106bd3046490bc88453f898793e252757. The last 13 lines of it:

```
go vet ./...
go test -count=1 ./...
ok  	github.com/GermanDZ/software-factory/cmd/factory	128.464s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.230s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.782s
ok  	github.com/GermanDZ/software-factory/internal/items	0.925s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.226s
ok  	github.com/GermanDZ/software-factory/internal/runner	16.486s
ok  	github.com/GermanDZ/software-factory/internal/state	20.307s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.625s
ok  	github.com/GermanDZ/software-factory/steps	0.143s
ok  	github.com/GermanDZ/software-factory/tools/process	3.119s
go build -o bin/factory ./cmd/factory
```
