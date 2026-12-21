---
tool: gate
command: make check
sha: f75f670b459555260513184ba143971c0f527d47
result: pass
exit: 0
tree: f80c199c26116dcd2df35a29940cca81ae146003
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1767e07d02076d8a3395e473f24b1665f77f691e745800918df857d753b06489
signed: "no"
smoke_command: make smoke
smoke_sha: f75f670b459555260513184ba143971c0f527d47
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at f75f670b459555260513184ba143971c0f527d47, exit 0. The full output is gate.log, sha256 1767e07d02076d8a3395e473f24b1665f77f691e745800918df857d753b06489. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	13.494s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.009s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.143s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.856s
ok  	github.com/GermanDZ/software-factory/internal/items	0.256s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.085s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	179.445s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	48.752s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.767s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.086s
ok  	github.com/GermanDZ/software-factory/steps	0.246s
ok  	github.com/GermanDZ/software-factory/tools/bench	34.483s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.009s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.942s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.455s
ok  	github.com/GermanDZ/software-factory/tools/process	82.610s
ok  	github.com/GermanDZ/software-factory/tools/replay	44.064s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.525s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.556s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.132s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	131.075s
ok  	github.com/GermanDZ/software-factory/internal/state	59.672s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f75f670b459555260513184ba143971c0f527d47: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
