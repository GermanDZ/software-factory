---
tool: gate
command: make check
sha: bb9486d8ffb9fdfcda18a7b7d22dd45928e618d6
result: pass
exit: 0
tree: f4cf432d1a0764564503359d112e44426dcc85ca
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 26c89fdab25741e46a372f164c08003d302f44c2726950dc2899dc8e8b38934d
signed: "no"
smoke_command: make smoke
smoke_sha: bb9486d8ffb9fdfcda18a7b7d22dd45928e618d6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at bb9486d8ffb9fdfcda18a7b7d22dd45928e618d6, exit 0. The full output is gate.log, sha256 26c89fdab25741e46a372f164c08003d302f44c2726950dc2899dc8e8b38934d. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	42.203s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	47.890s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	39.345s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	43.933s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.134s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.110s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.590s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.222s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.231s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.715s
ok  	github.com/GermanDZ/software-factory/internal/items	0.341s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.107s
ok  	github.com/GermanDZ/software-factory/internal/product	0.199s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	120.623s
ok  	github.com/GermanDZ/software-factory/internal/state	43.664s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.945s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.990s
ok  	github.com/GermanDZ/software-factory/steps	0.290s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.938s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.558s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	34.131s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.189s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.007s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.084s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at bb9486d8ffb9fdfcda18a7b7d22dd45928e618d6: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
