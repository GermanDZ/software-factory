---
tool: gate
command: make check
sha: 7f394a41a750248c7cfc8bc6e5af611cf36563b3
result: pass
exit: 0
tree: 4e898a73a8634d251b334e78c3d2ec8b5c6bf13c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: a831425070ec1e7569edb49fc6c010ac8d85588e56799fb68034af63a3d457f3
signed: "no"
smoke_command: make smoke
smoke_sha: 7f394a41a750248c7cfc8bc6e5af611cf36563b3
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 7f394a41a750248c7cfc8bc6e5af611cf36563b3, exit 0. The full output is gate.log, sha256 a831425070ec1e7569edb49fc6c010ac8d85588e56799fb68034af63a3d457f3. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/environ	0.019s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.389s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.383s
ok  	github.com/GermanDZ/software-factory/internal/items	0.831s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.015s
ok  	github.com/GermanDZ/software-factory/internal/product	0.303s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	260.351s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.076s
ok  	github.com/GermanDZ/software-factory/internal/state	79.782s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.015s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.880s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.396s
ok  	github.com/GermanDZ/software-factory/steps	0.312s
ok  	github.com/GermanDZ/software-factory/tools/bench	45.427s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.311s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	38.780s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.690s
ok  	github.com/GermanDZ/software-factory/tools/process	117.165s
ok  	github.com/GermanDZ/software-factory/tools/replay	54.693s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.687s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.950s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.700s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	189.375s
ok  	github.com/GermanDZ/software-factory/internal/state	79.300s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7f394a41a750248c7cfc8bc6e5af611cf36563b3: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
