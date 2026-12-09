---
tool: gate
command: make check
sha: 2e12ced2ec5082a194816563b319d1af6b95e34a
result: pass
exit: 0
tree: 6d0da2959e12510b3ff6477ce405f2a4a80f7c7d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e110a0b5e9ed4902eae4b4f85554ba45d14a0a4ae7ea92ae95abe7f9e001f44a
signed: "no"
smoke_command: make smoke
smoke_sha: 2e12ced2ec5082a194816563b319d1af6b95e34a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 2e12ced2ec5082a194816563b319d1af6b95e34a, exit 0. The full output is gate.log, sha256 e110a0b5e9ed4902eae4b4f85554ba45d14a0a4ae7ea92ae95abe7f9e001f44a. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	71.672s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	115.131s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	94.730s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	148.653s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.675s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.221s
ok  	github.com/GermanDZ/software-factory/internal/brief	22.183s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	53.377s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.505s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	5.144s
ok  	github.com/GermanDZ/software-factory/internal/items	3.104s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.323s
ok  	github.com/GermanDZ/software-factory/internal/product	1.576s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	258.047s
ok  	github.com/GermanDZ/software-factory/internal/state	126.339s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.375s
ok  	github.com/GermanDZ/software-factory/internal/tools	4.358s
ok  	github.com/GermanDZ/software-factory/steps	0.464s
ok  	github.com/GermanDZ/software-factory/tools/bench	23.345s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	35.696s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	47.735s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.994s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.012s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.628s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 2e12ced2ec5082a194816563b319d1af6b95e34a: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
