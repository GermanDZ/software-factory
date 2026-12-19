---
tool: gate
command: make check
sha: 242f9a732f1d52e0815df47348980e8e001a99d8
result: pass
exit: 0
tree: a01a90fcc9fdc8327a0b4fa4afa4972228aa8b58
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 229cd0e05951e2c615db3fd5d6064f682f87e71a8f7c31b7b742207cec69fb37
signed: "no"
smoke_command: make smoke
smoke_sha: 242f9a732f1d52e0815df47348980e8e001a99d8
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 242f9a732f1d52e0815df47348980e8e001a99d8, exit 0. The full output is gate.log, sha256 229cd0e05951e2c615db3fd5d6064f682f87e71a8f7c31b7b742207cec69fb37. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.075s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.139s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.893s
ok  	github.com/GermanDZ/software-factory/internal/items	0.265s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.084s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	150.983s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.034s
ok  	github.com/GermanDZ/software-factory/internal/state	42.955s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.868s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.945s
ok  	github.com/GermanDZ/software-factory/steps	0.176s
ok  	github.com/GermanDZ/software-factory/tools/bench	11.737s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.007s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	28.916s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.471s
ok  	github.com/GermanDZ/software-factory/tools/process	91.944s
ok  	github.com/GermanDZ/software-factory/tools/replay	46.468s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.498s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.942s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.081s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	133.525s
ok  	github.com/GermanDZ/software-factory/internal/state	54.277s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 242f9a732f1d52e0815df47348980e8e001a99d8: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
