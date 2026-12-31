---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: d8502177543574dc829b0912d8c75947e2ccb744
result: pass
exit: 0
tree: 24c19b9015bd977b9000f3637e1b85aafe8a53c4
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 2213ec23f371c569dd4b4ee667a56f68351fc0f44e1dcfc44b057bb91ceb0f62
signed: "no"
smoke_command: make smoke
smoke_sha: d8502177543574dc829b0912d8c75947e2ccb744
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at d8502177543574dc829b0912d8c75947e2ccb744, exit 0. The full output is gate.log, sha256 2213ec23f371c569dd4b4ee667a56f68351fc0f44e1dcfc44b057bb91ceb0f62. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.475s
ok  	github.com/GermanDZ/software-factory/internal/items	0.149s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.071s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	85.644s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.012s
ok  	github.com/GermanDZ/software-factory/internal/state	24.571s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.358s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.272s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.323s
ok  	github.com/GermanDZ/software-factory/steps	0.461s
ok  	github.com/GermanDZ/software-factory/tools/bench	79.632s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.355s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.293s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	35.891s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.017s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.955s
ok  	github.com/GermanDZ/software-factory/tools/process	321.032s
ok  	github.com/GermanDZ/software-factory/tools/replay	191.999s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	145.003s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.630s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.695s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.447s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	77.623s
ok  	github.com/GermanDZ/software-factory/internal/state	45.221s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at d8502177543574dc829b0912d8c75947e2ccb744: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
