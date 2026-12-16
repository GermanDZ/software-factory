---
tool: gate
command: make check
sha: 59508b023d5e9417aaf675fc6ecce54e0453ed1a
result: pass
exit: 0
tree: 5d8d678ac6022056096428f311652c52e798ed29
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 43ba4b8ba5dc8da8ee1339051e202e3a28963cfb2f9b0f3243811877a6c3131d
signed: "no"
smoke_command: make smoke
smoke_sha: 59508b023d5e9417aaf675fc6ecce54e0453ed1a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 59508b023d5e9417aaf675fc6ecce54e0453ed1a, exit 0. The full output is gate.log, sha256 43ba4b8ba5dc8da8ee1339051e202e3a28963cfb2f9b0f3243811877a6c3131d. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	44.554s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	45.835s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	25.450s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	47.376s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.039s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.013s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.499s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	20.557s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.013s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.223s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.281s
ok  	github.com/GermanDZ/software-factory/internal/items	0.438s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.011s
ok  	github.com/GermanDZ/software-factory/internal/product	0.191s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	119.125s
ok  	github.com/GermanDZ/software-factory/internal/state	43.994s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.566s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.576s
ok  	github.com/GermanDZ/software-factory/steps	0.162s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.494s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.440s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	32.106s
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.753s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.210s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.270s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 59508b023d5e9417aaf675fc6ecce54e0453ed1a: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
