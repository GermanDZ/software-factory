---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 6fec50286a17ee0d378e472adae14f6a2799a88d
result: pass
exit: 0
tree: 679887167a247666d07ac982adeaede4d6ea2ae3
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8b181309d60a1b5ed73858d11557b268338a1a8f94cbfa0c2045053450202349
signed: "no"
smoke_command: make smoke
smoke_sha: 6fec50286a17ee0d378e472adae14f6a2799a88d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 6fec50286a17ee0d378e472adae14f6a2799a88d, exit 0. The full output is gate.log, sha256 8b181309d60a1b5ed73858d11557b268338a1a8f94cbfa0c2045053450202349. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.193s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.032s
ok  	github.com/GermanDZ/software-factory/internal/items	0.453s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.132s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	288.853s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.036s
ok  	github.com/GermanDZ/software-factory/internal/state	155.402s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.346s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.635s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.769s
ok  	github.com/GermanDZ/software-factory/steps	0.150s
ok  	github.com/GermanDZ/software-factory/tools/bench	35.710s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.279s
ok  	github.com/GermanDZ/software-factory/tools/gate	3.327s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.194s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.020s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.069s
ok  	github.com/GermanDZ/software-factory/tools/process	87.856s
ok  	github.com/GermanDZ/software-factory/tools/replay	58.977s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.139s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.381s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.906s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	168.196s
ok  	github.com/GermanDZ/software-factory/internal/state	66.807s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6fec50286a17ee0d378e472adae14f6a2799a88d: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
