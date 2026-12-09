---
tool: gate
command: make check
sha: e78448de875585281466b8ea552fdeb1e9886320
result: pass
exit: 0
tree: 99d87017b53a7a09f08c1f132faedd826f1fde7b
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 769bf2b9ce764898f705b6063d0775acf325609567d22a7cf4a1018d6d9e861c
signed: "no"
smoke_command: make smoke
smoke_sha: e78448de875585281466b8ea552fdeb1e9886320
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at e78448de875585281466b8ea552fdeb1e9886320, exit 0. The full output is gate.log, sha256 769bf2b9ce764898f705b6063d0775acf325609567d22a7cf4a1018d6d9e861c. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	49.552s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	46.038s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	28.601s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	41.119s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.194s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.119s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.359s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	17.137s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.296s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.261s
ok  	github.com/GermanDZ/software-factory/internal/items	0.483s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.104s
ok  	github.com/GermanDZ/software-factory/internal/product	0.264s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	108.523s
ok  	github.com/GermanDZ/software-factory/internal/state	48.897s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.801s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.960s
ok  	github.com/GermanDZ/software-factory/steps	0.308s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.389s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.062s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	37.422s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.298s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.136s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.754s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e78448de875585281466b8ea552fdeb1e9886320: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
