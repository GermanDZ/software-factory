---
tool: gate
command: make check
sha: e3f62240528912e752305607c355130d2837f8f5
result: pass
exit: 0
tree: 9b8f16e90168f9ecc9eb49dcec9a3a54b2eebb25
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 77e885ef272fe85002483f2b8b9f3b9636c64c325296cac71fef52952accad2a
signed: "no"
smoke_command: make smoke
smoke_sha: e3f62240528912e752305607c355130d2837f8f5
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at e3f62240528912e752305607c355130d2837f8f5, exit 0. The full output is gate.log, sha256 77e885ef272fe85002483f2b8b9f3b9636c64c325296cac71fef52952accad2a. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	46.946s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	47.747s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	29.767s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	36.383s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.252s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.227s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.829s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	12.285s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.438s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.345s
ok  	github.com/GermanDZ/software-factory/internal/items	0.729s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.306s
ok  	github.com/GermanDZ/software-factory/internal/product	0.455s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	109.110s
ok  	github.com/GermanDZ/software-factory/internal/state	46.639s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.753s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.493s
ok  	github.com/GermanDZ/software-factory/steps	0.421s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.672s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.466s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	31.273s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.476s
ok  	github.com/GermanDZ/software-factory/tools/stage	11.057s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.986s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e3f62240528912e752305607c355130d2837f8f5: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
