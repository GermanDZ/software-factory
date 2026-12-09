---
tool: gate
command: make check
sha: b6b9a6a5c40ef85ad72656b94899ec752712581d
result: pass
exit: 0
tree: b051bd05aee34c53f801ca4537ed7a4d0bc98ac4
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 696844275b0da77170b2b084b6e485de8c644db1b11307ea482a003f359b2e58
signed: "no"
smoke_command: make smoke
smoke_sha: b6b9a6a5c40ef85ad72656b94899ec752712581d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at b6b9a6a5c40ef85ad72656b94899ec752712581d, exit 0. The full output is gate.log, sha256 696844275b0da77170b2b084b6e485de8c644db1b11307ea482a003f359b2e58. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	101.790s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	104.791s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	70.138s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	104.292s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.304s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.258s
ok  	github.com/GermanDZ/software-factory/internal/brief	26.180s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	43.716s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.821s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.141s
ok  	github.com/GermanDZ/software-factory/internal/items	1.054s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.245s
ok  	github.com/GermanDZ/software-factory/internal/product	0.477s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	162.603s
ok  	github.com/GermanDZ/software-factory/internal/state	66.119s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.132s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.117s
ok  	github.com/GermanDZ/software-factory/steps	0.474s
ok  	github.com/GermanDZ/software-factory/tools/bench	23.683s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	50.610s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	44.478s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.268s
ok  	github.com/GermanDZ/software-factory/tools/stage	15.113s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.603s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at b6b9a6a5c40ef85ad72656b94899ec752712581d: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
