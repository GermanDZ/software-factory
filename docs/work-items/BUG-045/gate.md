---
tool: gate
command: make check
sha: eb08743dff1af07b4255428586f6cb6f9930c4dc
result: pass
exit: 0
tree: 59ea607a612862d0f18fbdac6a989c9aae1ce9bf
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: da7a8b5711f59522dae04c0ea30133c59062821156feaaf572710dfd1fb12047
signed: "no"
smoke_command: make smoke
smoke_sha: eb08743dff1af07b4255428586f6cb6f9930c4dc
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at eb08743dff1af07b4255428586f6cb6f9930c4dc, exit 0. The full output is gate.log, sha256 da7a8b5711f59522dae04c0ea30133c59062821156feaaf572710dfd1fb12047. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	31.327s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	59.519s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.036s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.013s
ok  	github.com/GermanDZ/software-factory/internal/brief	12.380s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	21.771s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.011s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.231s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.231s
ok  	github.com/GermanDZ/software-factory/internal/items	0.496s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.203s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	148.450s
ok  	github.com/GermanDZ/software-factory/internal/state	55.050s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.669s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.087s
ok  	github.com/GermanDZ/software-factory/steps	0.207s
ok  	github.com/GermanDZ/software-factory/tools/bench	13.661s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.282s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	47.594s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.486s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.479s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.233s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	136.716s
ok  	github.com/GermanDZ/software-factory/internal/state	57.480s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at eb08743dff1af07b4255428586f6cb6f9930c4dc: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
