---
tool: gate
command: make check
sha: 1e680ce7d3985faa7c37d4bd539e229292050e7a
result: pass
exit: 0
tree: 0cbc45c009f4ac4a031019d3f185603b939098f5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 28d6b0f88ea39b1cf79bb05cbd944d77006f214d71abb63aabc0749326ffa454
signed: "no"
smoke_command: make smoke
smoke_sha: 1e680ce7d3985faa7c37d4bd539e229292050e7a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 1e680ce7d3985faa7c37d4bd539e229292050e7a, exit 0. The full output is gate.log, sha256 28d6b0f88ea39b1cf79bb05cbd944d77006f214d71abb63aabc0749326ffa454. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	58.527s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	64.091s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	45.599s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	56.174s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.270s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.231s
ok  	github.com/GermanDZ/software-factory/internal/brief	12.997s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	22.043s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.569s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.004s
ok  	github.com/GermanDZ/software-factory/internal/items	0.556s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.222s
ok  	github.com/GermanDZ/software-factory/internal/product	0.338s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	112.351s
ok  	github.com/GermanDZ/software-factory/internal/state	46.747s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.900s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.244s
ok  	github.com/GermanDZ/software-factory/steps	0.415s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.037s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.908s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	33.143s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.633s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.739s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.385s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 1e680ce7d3985faa7c37d4bd539e229292050e7a: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
