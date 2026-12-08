---
tool: gate
command: make check
sha: 6aa61fc9fff8992d27b7c0cecfda00affb871431
result: pass
exit: 0
tree: a80b8a8fa1799f742d90aef31e578c7d2d56f311
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: ef6e08de270187c8217d5fc1ef08e3aa711f03b8cb93381f4c3bef70d00c291e
signed: "no"
smoke_command: make smoke
smoke_sha: 6aa61fc9fff8992d27b7c0cecfda00affb871431
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 6aa61fc9fff8992d27b7c0cecfda00affb871431, exit 0. The full output is gate.log, sha256 ef6e08de270187c8217d5fc1ef08e3aa711f03b8cb93381f4c3bef70d00c291e. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	41.272s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	42.323s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	24.075s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	29.395s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.141s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.134s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.338s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	13.018s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.262s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.476s
ok  	github.com/GermanDZ/software-factory/internal/items	0.417s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.198s
ok  	github.com/GermanDZ/software-factory/internal/product	0.212s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	88.025s
ok  	github.com/GermanDZ/software-factory/internal/state	38.929s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.578s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.241s
ok  	github.com/GermanDZ/software-factory/steps	0.257s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.781s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.663s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.234s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.280s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.821s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.074s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6aa61fc9fff8992d27b7c0cecfda00affb871431: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
