---
tool: gate
command: make check
sha: d893d2e8cdd7d95132660c8bd4c875df27e7af0c
result: pass
exit: 0
tree: 679791130354576d79b6141dac3224b1ca5b617d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f53bd753745c91237a01c55a2e37d07dd7bab14f74ef74f83d6b8df9eeda529f
signed: "no"
smoke_command: make smoke
smoke_sha: d893d2e8cdd7d95132660c8bd4c875df27e7af0c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at d893d2e8cdd7d95132660c8bd4c875df27e7af0c, exit 0. The full output is gate.log, sha256 f53bd753745c91237a01c55a2e37d07dd7bab14f74ef74f83d6b8df9eeda529f. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	51.321s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	51.254s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	40.420s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	44.771s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.250s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.223s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.743s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	18.170s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.463s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.258s
ok  	github.com/GermanDZ/software-factory/internal/items	0.628s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.226s
ok  	github.com/GermanDZ/software-factory/internal/product	0.328s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	120.843s
ok  	github.com/GermanDZ/software-factory/internal/state	53.984s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.994s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.716s
ok  	github.com/GermanDZ/software-factory/steps	0.452s
ok  	github.com/GermanDZ/software-factory/tools/bench	18.335s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	30.749s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	39.009s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.265s
ok  	github.com/GermanDZ/software-factory/tools/stage	12.295s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.210s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d893d2e8cdd7d95132660c8bd4c875df27e7af0c: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
