---
tool: gate
command: make check
sha: 2c3ce5747cb6608d10ffba1661b6d3352c9a9232
result: pass
exit: 0
tree: dca43817ba03067af42881d03f7a6f1da5e12a1c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a85822c583aef0d72b3c4e7c06202bf6f9ed09b20f26111f0476258bce097e6a
signed: "no"
smoke_command: make smoke
smoke_sha: 2c3ce5747cb6608d10ffba1661b6d3352c9a9232
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 2c3ce5747cb6608d10ffba1661b6d3352c9a9232, exit 0. The full output is gate.log, sha256 a85822c583aef0d72b3c4e7c06202bf6f9ed09b20f26111f0476258bce097e6a. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	35.584s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	37.406s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	34.077s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	108.647s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.266s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.229s
ok  	github.com/GermanDZ/software-factory/internal/brief	26.145s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	49.679s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.779s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.193s
ok  	github.com/GermanDZ/software-factory/internal/items	1.700s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.226s
ok  	github.com/GermanDZ/software-factory/internal/product	1.188s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	280.724s
ok  	github.com/GermanDZ/software-factory/internal/state	159.455s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.268s
ok  	github.com/GermanDZ/software-factory/internal/tools	5.339s
ok  	github.com/GermanDZ/software-factory/steps	0.429s
ok  	github.com/GermanDZ/software-factory/tools/bench	31.196s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	56.003s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	50.060s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.243s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.777s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.216s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 2c3ce5747cb6608d10ffba1661b6d3352c9a9232: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
