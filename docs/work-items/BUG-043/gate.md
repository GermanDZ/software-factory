---
tool: gate
command: make check
sha: 7dbdb616bdff92a664226ccdc7dcd63fe309a767
result: pass
exit: 0
tree: 9a5443a9cb8e6d782022de4d429c767065170c8c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 0a8f8661efc7e287cd49f3ee378ea8c4a8bb04145841a7d23f6ebf53b7d79151
signed: "no"
smoke_command: make smoke
smoke_sha: 7dbdb616bdff92a664226ccdc7dcd63fe309a767
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 7dbdb616bdff92a664226ccdc7dcd63fe309a767, exit 0. The full output is gate.log, sha256 0a8f8661efc7e287cd49f3ee378ea8c4a8bb04145841a7d23f6ebf53b7d79151. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	39.619s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	42.703s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	25.361s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	37.826s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.270s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.250s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.164s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.730s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.404s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.556s
ok  	github.com/GermanDZ/software-factory/internal/items	0.612s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.223s
ok  	github.com/GermanDZ/software-factory/internal/product	0.386s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	124.132s
ok  	github.com/GermanDZ/software-factory/internal/state	42.253s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.877s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.529s
ok  	github.com/GermanDZ/software-factory/steps	0.410s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.795s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.321s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.596s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.826s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.428s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.210s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7dbdb616bdff92a664226ccdc7dcd63fe309a767: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
