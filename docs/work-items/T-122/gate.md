---
tool: gate
command: make check
sha: 00da1142c12cd203fa52306f41239786c9f1ebaf
result: pass
exit: 0
tree: 65884529fa03281d40f861b5dd64fc67b604af5d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1b454aca1caa1833b9fc22971e507fd43d016376ca4d185b4fac47a086f097c8
signed: "no"
smoke_command: make smoke
smoke_sha: 00da1142c12cd203fa52306f41239786c9f1ebaf
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 00da1142c12cd203fa52306f41239786c9f1ebaf, exit 0. The full output is gate.log, sha256 1b454aca1caa1833b9fc22971e507fd43d016376ca4d185b4fac47a086f097c8. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	33.888s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	34.510s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	27.741s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	34.256s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.235s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.226s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.802s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	12.945s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.364s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.842s
ok  	github.com/GermanDZ/software-factory/internal/items	0.488s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.234s
ok  	github.com/GermanDZ/software-factory/internal/product	0.353s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	103.954s
ok  	github.com/GermanDZ/software-factory/internal/state	33.386s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.704s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.053s
ok  	github.com/GermanDZ/software-factory/steps	0.365s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.723s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	21.976s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	30.169s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.452s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.858s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.203s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 00da1142c12cd203fa52306f41239786c9f1ebaf: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
