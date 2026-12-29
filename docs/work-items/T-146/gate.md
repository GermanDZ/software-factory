---
tool: gate
command: make check
sha: 7e5fefecd5764142ffaf50fbfb2b4d9a4c31aca9
result: pass
exit: 0
tree: 077a626bb25e16ccba00e128937b8b53d4d5314e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1ce9da8116a08327d63ae36cd99e410994c9b63fff0ac102b701658f93412c1e
signed: "no"
smoke_command: make smoke
smoke_sha: 7e5fefecd5764142ffaf50fbfb2b4d9a4c31aca9
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 7e5fefecd5764142ffaf50fbfb2b4d9a4c31aca9, exit 0. The full output is gate.log, sha256 1ce9da8116a08327d63ae36cd99e410994c9b63fff0ac102b701658f93412c1e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.281s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.763s
ok  	github.com/GermanDZ/software-factory/internal/items	0.548s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.040s
ok  	github.com/GermanDZ/software-factory/internal/product	0.229s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	523.196s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.057s
ok  	github.com/GermanDZ/software-factory/internal/state	154.308s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.084s
ok  	github.com/GermanDZ/software-factory/internal/testgit	5.016s
ok  	github.com/GermanDZ/software-factory/internal/tools	15.075s
ok  	github.com/GermanDZ/software-factory/steps	7.842s
ok  	github.com/GermanDZ/software-factory/tools/bench	143.541s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.344s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	37.326s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	7.830s
ok  	github.com/GermanDZ/software-factory/tools/process	179.303s
ok  	github.com/GermanDZ/software-factory/tools/replay	66.543s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.123s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.810s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.481s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	456.629s
ok  	github.com/GermanDZ/software-factory/internal/state	102.721s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7e5fefecd5764142ffaf50fbfb2b4d9a4c31aca9: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
