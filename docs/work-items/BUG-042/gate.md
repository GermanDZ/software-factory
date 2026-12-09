---
tool: gate
command: make check
sha: 27f199c6aa3bef6fb30acde52e7baaf8fadf2f81
result: pass
exit: 0
tree: 1415657d756a05e55d06e680aafd9a5435d954f9
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1f6636ba0332928e01f0a049e40ac9e2670d9696aa064269c5417cbc078cd183
signed: "no"
smoke_command: make smoke
smoke_sha: 27f199c6aa3bef6fb30acde52e7baaf8fadf2f81
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 27f199c6aa3bef6fb30acde52e7baaf8fadf2f81, exit 0. The full output is gate.log, sha256 1f6636ba0332928e01f0a049e40ac9e2670d9696aa064269c5417cbc078cd183. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	41.895s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	40.573s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	29.875s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	37.326s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.146s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.177s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.594s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	15.010s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.276s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.772s
ok  	github.com/GermanDZ/software-factory/internal/items	0.494s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.134s
ok  	github.com/GermanDZ/software-factory/internal/product	0.217s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	115.426s
ok  	github.com/GermanDZ/software-factory/internal/state	44.815s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.783s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.996s
ok  	github.com/GermanDZ/software-factory/steps	0.313s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.121s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	20.268s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	33.529s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.476s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.034s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.270s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 27f199c6aa3bef6fb30acde52e7baaf8fadf2f81: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
