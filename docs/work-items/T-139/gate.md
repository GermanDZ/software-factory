---
tool: gate
command: make check
sha: f12bfadf6a2b45481c2907bbd7af7fe04fc85b8d
result: pass
exit: 0
tree: 705a7e8c2c9aa95aa66d6b2c936a06aa39830e75
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b1cad9368decc0b3bb70f1c521fd457e8667839d96bcffb22f5201b22a5512bf
signed: "no"
smoke_command: make smoke
smoke_sha: f12bfadf6a2b45481c2907bbd7af7fe04fc85b8d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at f12bfadf6a2b45481c2907bbd7af7fe04fc85b8d, exit 0. The full output is gate.log, sha256 b1cad9368decc0b3bb70f1c521fd457e8667839d96bcffb22f5201b22a5512bf. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	7.444s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	18.820s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.008s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.147s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.723s
ok  	github.com/GermanDZ/software-factory/internal/items	0.365s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.114s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	167.265s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.036s
ok  	github.com/GermanDZ/software-factory/internal/state	50.264s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.634s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.954s
ok  	github.com/GermanDZ/software-factory/steps	0.192s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.380s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	37.560s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.823s
ok  	github.com/GermanDZ/software-factory/tools/process	94.126s
ok  	github.com/GermanDZ/software-factory/tools/replay	54.000s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.245s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.410s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.150s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	145.484s
ok  	github.com/GermanDZ/software-factory/internal/state	64.005s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f12bfadf6a2b45481c2907bbd7af7fe04fc85b8d: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
