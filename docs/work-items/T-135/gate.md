---
tool: gate
command: make check
sha: c9fe6767c3e60a6ce3ca043f467f3552b7428aa3
result: pass
exit: 0
tree: 15dded078bf33884f09d61ee547e864704241c8f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7a6ce41500b741ba0942a984c98469d5d3ca1bb136afcde3bcbf707cb0cc3f7c
signed: "no"
smoke_command: make smoke
smoke_sha: c9fe6767c3e60a6ce3ca043f467f3552b7428aa3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at c9fe6767c3e60a6ce3ca043f467f3552b7428aa3, exit 0. The full output is gate.log, sha256 7a6ce41500b741ba0942a984c98469d5d3ca1bb136afcde3bcbf707cb0cc3f7c. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/brief	6.715s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	25.804s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.024s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.355s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.815s
ok  	github.com/GermanDZ/software-factory/internal/items	0.570s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.009s
ok  	github.com/GermanDZ/software-factory/internal/product	0.203s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	304.996s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.075s
ok  	github.com/GermanDZ/software-factory/internal/state	80.201s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.513s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.318s
ok  	github.com/GermanDZ/software-factory/steps	0.208s
ok  	github.com/GermanDZ/software-factory/tools/bench	30.112s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	58.126s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	11.585s
ok  	github.com/GermanDZ/software-factory/tools/process	164.961s
ok  	github.com/GermanDZ/software-factory/tools/replay	94.061s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.227s
ok  	github.com/GermanDZ/software-factory/tools/stage	21.683s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.367s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	218.457s
ok  	github.com/GermanDZ/software-factory/internal/state	84.517s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at c9fe6767c3e60a6ce3ca043f467f3552b7428aa3: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
