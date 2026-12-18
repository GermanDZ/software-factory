---
tool: gate
command: make check
sha: d9052a05c58348b5a6f0aa89f928881dd8e406d4
result: pass
exit: 0
tree: 037dd21ad7bfc7248e348c02a7b27a08f6be128a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: d11a067e2bba3c4e980a04aa088209e535a884f94892f91786b2b22b3373f420
signed: "no"
smoke_command: make smoke
smoke_sha: d9052a05c58348b5a6f0aa89f928881dd8e406d4
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at d9052a05c58348b5a6f0aa89f928881dd8e406d4, exit 0. The full output is gate.log, sha256 d11a067e2bba3c4e980a04aa088209e535a884f94892f91786b2b22b3373f420. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.043s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.012s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.027s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	17.683s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.012s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.199s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.915s
ok  	github.com/GermanDZ/software-factory/internal/items	0.284s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.110s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	149.642s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	52.574s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.715s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.421s
ok  	github.com/GermanDZ/software-factory/steps	0.202s
ok  	github.com/GermanDZ/software-factory/tools/bench	17.265s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	33.872s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.077s
ok  	github.com/GermanDZ/software-factory/tools/process	56.837s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.200s
ok  	github.com/GermanDZ/software-factory/tools/stage	19.533s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.174s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	131.744s
ok  	github.com/GermanDZ/software-factory/internal/state	62.552s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d9052a05c58348b5a6f0aa89f928881dd8e406d4: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
