---
tool: gate
command: make check
sha: 73fe3e5cafe93e65e404d56f8e6399b7a0f3a3c7
result: pass
exit: 0
tree: 29b7bcef704a6e5a0ef6078b5dad4cf1d249bee8
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5c0bae079b8cdf721928028b57d70ae07951f7156ca0befb56e4f83f9255a3b3
signed: "no"
smoke_command: make smoke
smoke_sha: 73fe3e5cafe93e65e404d56f8e6399b7a0f3a3c7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 73fe3e5cafe93e65e404d56f8e6399b7a0f3a3c7, exit 0. The full output is gate.log, sha256 5c0bae079b8cdf721928028b57d70ae07951f7156ca0befb56e4f83f9255a3b3. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	13.535s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.189s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.921s
ok  	github.com/GermanDZ/software-factory/internal/items	0.311s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.093s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	129.672s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.034s
ok  	github.com/GermanDZ/software-factory/internal/state	42.483s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.608s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.250s
ok  	github.com/GermanDZ/software-factory/steps	0.197s
ok  	github.com/GermanDZ/software-factory/tools/bench	13.355s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.010s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	28.465s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.159s
ok  	github.com/GermanDZ/software-factory/tools/process	80.212s
ok  	github.com/GermanDZ/software-factory/tools/replay	52.858s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.690s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.691s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.014s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	123.952s
ok  	github.com/GermanDZ/software-factory/internal/state	53.500s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 73fe3e5cafe93e65e404d56f8e6399b7a0f3a3c7: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
