---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 779be71aa76ef4a361b07f0ec035a610af329697
result: fail
exit: 3
tree: 211e06deaafe2bce174ff97f8f7fc875617b3216
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 9e306a7173c9d265ff8f35fbdf2f68531e71b222384c7dd41bd6861687a418d9
signed: "no"
smoke_command: make smoke
smoke_sha: 779be71aa76ef4a361b07f0ec035a610af329697
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 779be71aa76ef4a361b07f0ec035a610af329697, exit 3. The full output is gate.log, sha256 9e306a7173c9d265ff8f35fbdf2f68531e71b222384c7dd41bd6861687a418d9. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.320s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.091s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	142.853s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	43.354s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.683s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.860s
ok  	github.com/GermanDZ/software-factory/steps	0.202s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.509s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.201s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.339s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	25.735s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.199s
ok  	github.com/GermanDZ/software-factory/tools/process	64.103s
ok  	github.com/GermanDZ/software-factory/tools/replay	47.575s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.004s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.912s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.414s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	124.829s
ok  	github.com/GermanDZ/software-factory/internal/state	57.055s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/process/readfirst_test.go
```

## Smoke

`make smoke` at 779be71aa76ef4a361b07f0ec035a610af329697: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
