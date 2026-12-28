---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 9fc610bd059e64e90b9ca4af3a42c0736af06eb4
result: fail
exit: 3
tree: be2af90c966708d2ebc786bc65e39fd373a5c1d5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b1f4222bd4c342b466335fb452e28ae1f62c50a7dee1284cda52b65d40fb8979
signed: "no"
smoke_command: make smoke
smoke_sha: 9fc610bd059e64e90b9ca4af3a42c0736af06eb4
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 9fc610bd059e64e90b9ca4af3a42c0736af06eb4, exit 3. The full output is gate.log, sha256 b1f4222bd4c342b466335fb452e28ae1f62c50a7dee1284cda52b65d40fb8979. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/items	0.227s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.083s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	160.138s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	49.400s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.494s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.177s
ok  	github.com/GermanDZ/software-factory/steps	0.155s
ok  	github.com/GermanDZ/software-factory/tools/bench	29.586s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.222s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.598s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	25.097s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.014s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.434s
ok  	github.com/GermanDZ/software-factory/tools/process	80.967s
ok  	github.com/GermanDZ/software-factory/tools/replay	51.344s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.778s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.931s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.273s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	130.851s
ok  	github.com/GermanDZ/software-factory/internal/state	60.514s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/process/readfirst_test.go
```

## Smoke

`make smoke` at 9fc610bd059e64e90b9ca4af3a42c0736af06eb4: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
