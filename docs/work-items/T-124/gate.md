---
tool: gate
command: make check
sha: 3694b73516fa3cd1be3eea4422c0e01993bd8bcf
result: pass
exit: 0
tree: 335bbde80836d2b8b8ad190330f9e67e27192d5c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 0773a92d2cbaf025a7b5770b2e51d479dc93feaeb02a8729d68a3847f52b8ad3
signed: "no"
smoke_command: make smoke
smoke_sha: 3694b73516fa3cd1be3eea4422c0e01993bd8bcf
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 3694b73516fa3cd1be3eea4422c0e01993bd8bcf, exit 0. The full output is gate.log, sha256 0773a92d2cbaf025a7b5770b2e51d479dc93feaeb02a8729d68a3847f52b8ad3. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	37.322s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	43.886s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	26.042s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	37.634s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.124s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.152s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.238s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.883s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.263s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.201s
ok  	github.com/GermanDZ/software-factory/internal/items	0.529s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.105s
ok  	github.com/GermanDZ/software-factory/internal/product	0.526s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	113.931s
ok  	github.com/GermanDZ/software-factory/internal/state	44.648s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.727s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.504s
ok  	github.com/GermanDZ/software-factory/steps	0.353s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.979s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.459s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.661s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.427s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.358s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.494s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3694b73516fa3cd1be3eea4422c0e01993bd8bcf: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
