---
tool: gate
command: make check
sha: e182f3d9d0daa2efd91a736a3b997b523ed7a75b
result: pass
exit: 0
tree: 2ac79fb07c5833763e25ea36deee7e58a50e60b6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: bb78b4d321e696b6cd3d51e88c4397e662d90822fc581f0d36590219547ec6d6
signed: "no"
smoke_command: make smoke
smoke_sha: e182f3d9d0daa2efd91a736a3b997b523ed7a75b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at e182f3d9d0daa2efd91a736a3b997b523ed7a75b, exit 0. The full output is gate.log, sha256 bb78b4d321e696b6cd3d51e88c4397e662d90822fc581f0d36590219547ec6d6. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	33.853s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	35.803s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	23.181s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	26.503s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.118s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.108s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.289s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	9.354s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.254s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.104s
ok  	github.com/GermanDZ/software-factory/internal/items	0.436s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.107s
ok  	github.com/GermanDZ/software-factory/internal/product	0.238s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	81.358s
ok  	github.com/GermanDZ/software-factory/internal/state	37.735s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.625s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.272s
ok  	github.com/GermanDZ/software-factory/steps	0.269s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.423s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	21.105s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	25.158s
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.975s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.892s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.457s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e182f3d9d0daa2efd91a736a3b997b523ed7a75b: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
