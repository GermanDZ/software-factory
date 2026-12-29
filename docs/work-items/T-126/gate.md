---
tool: gate
command: make check
sha: 6a48285acf37b340610344f8d3690b527626af9f
result: pass
exit: 0
tree: 1c38207b8164d4d1df647564110ebb693c4bf2e4
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e66a3c1317603f5c75d3e4e379fd356170fc5fe4dc64eba3f88d1aeb2fc04d2c
signed: "no"
smoke_command: make smoke
smoke_sha: 6a48285acf37b340610344f8d3690b527626af9f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 6a48285acf37b340610344f8d3690b527626af9f, exit 0. The full output is gate.log, sha256 e66a3c1317603f5c75d3e4e379fd356170fc5fe4dc64eba3f88d1aeb2fc04d2c. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.040s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.012s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.367s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.029s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.018s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.382s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.518s
ok  	github.com/GermanDZ/software-factory/internal/items	0.454s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.010s
ok  	github.com/GermanDZ/software-factory/internal/product	0.171s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	122.052s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.051s
ok  	github.com/GermanDZ/software-factory/internal/state	49.614s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.512s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.546s
ok  	github.com/GermanDZ/software-factory/steps	0.130s
ok  	github.com/GermanDZ/software-factory/tools/bench	11.902s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.136s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.052s
ok  	github.com/GermanDZ/software-factory/tools/process	42.565s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.298s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.716s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.042s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	123.354s
ok  	github.com/GermanDZ/software-factory/internal/state	57.228s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6a48285acf37b340610344f8d3690b527626af9f: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
