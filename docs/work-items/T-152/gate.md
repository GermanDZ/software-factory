---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: a2baea90858c20fa1671bcfa7f6d0d7a2ec4a645
result: pass
exit: 0
tree: 828efb8c29b3b897234ded2e1f7470ba552b469c
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 9eb3b4d63ed1de752ab089ebc26210030f82de888465e285df7d2bd827bb04d6
signed: "no"
smoke_command: make smoke
smoke_sha: a2baea90858c20fa1671bcfa7f6d0d7a2ec4a645
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at a2baea90858c20fa1671bcfa7f6d0d7a2ec4a645, exit 0. The full output is gate.log, sha256 9eb3b4d63ed1de752ab089ebc26210030f82de888465e285df7d2bd827bb04d6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.008s
ok  	github.com/GermanDZ/software-factory/internal/items	0.172s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.030s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	92.505s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.020s
ok  	github.com/GermanDZ/software-factory/internal/state	27.132s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.378s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.249s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.128s
ok  	github.com/GermanDZ/software-factory/steps	0.481s
ok  	github.com/GermanDZ/software-factory/tools/bench	83.398s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.682s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.884s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	30.638s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.927s
ok  	github.com/GermanDZ/software-factory/tools/process	302.891s
ok  	github.com/GermanDZ/software-factory/tools/replay	172.656s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	145.412s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.095s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.118s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.369s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.598s
ok  	github.com/GermanDZ/software-factory/internal/state	48.329s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a2baea90858c20fa1671bcfa7f6d0d7a2ec4a645: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
