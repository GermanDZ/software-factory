---
tool: gate
command: make check
sha: ccd9045ef23838109dddb9d8f083bc306bfabec6
result: pass
exit: 0
tree: 6d1d607e64ea62b9cbe1a0c58456bd456de17fd2
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5411306d0ff00ae96e43b792e29b07f42d5713319a47d39e7c2a3cfc8906672e
signed: "no"
smoke_command: make smoke
smoke_sha: ccd9045ef23838109dddb9d8f083bc306bfabec6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at ccd9045ef23838109dddb9d8f083bc306bfabec6, exit 0. The full output is gate.log, sha256 5411306d0ff00ae96e43b792e29b07f42d5713319a47d39e7c2a3cfc8906672e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	16.826s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	39.589s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.017s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.579s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.196s
ok  	github.com/GermanDZ/software-factory/internal/items	1.069s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.015s
ok  	github.com/GermanDZ/software-factory/internal/product	0.369s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	348.274s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.329s
ok  	github.com/GermanDZ/software-factory/internal/state	108.730s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.411s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.004s
ok  	github.com/GermanDZ/software-factory/steps	0.371s
ok  	github.com/GermanDZ/software-factory/tools/bench	30.679s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	71.171s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	7.471s
ok  	github.com/GermanDZ/software-factory/tools/process	166.015s
ok  	github.com/GermanDZ/software-factory/tools/replay	88.081s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.001s
ok  	github.com/GermanDZ/software-factory/tools/stage	16.983s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.015s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	318.759s
ok  	github.com/GermanDZ/software-factory/internal/state	99.290s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at ccd9045ef23838109dddb9d8f083bc306bfabec6: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
