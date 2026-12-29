---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: ef7490450495e5477965b5505b0d1b31bf49d995
result: fail
exit: 3
tree: 1d89de607528f4eb904bf2af8a798cee9c5c8914
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: dcf58c7b3fd5b4ca40b1d743425915f11645063cb1cce622177baf601ec392b2
signed: "no"
smoke_command: make smoke
smoke_sha: ef7490450495e5477965b5505b0d1b31bf49d995
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at ef7490450495e5477965b5505b0d1b31bf49d995, exit 3. The full output is gate.log, sha256 dcf58c7b3fd5b4ca40b1d743425915f11645063cb1cce622177baf601ec392b2. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.104s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	175.467s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	52.059s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.557s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.482s
ok  	github.com/GermanDZ/software-factory/steps	0.175s
ok  	github.com/GermanDZ/software-factory/tools/bench	32.348s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.418s
ok  	github.com/GermanDZ/software-factory/tools/gate	6.471s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	27.252s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.016s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.634s
ok  	github.com/GermanDZ/software-factory/tools/process	85.540s
ok  	github.com/GermanDZ/software-factory/tools/replay	58.644s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.263s
ok  	github.com/GermanDZ/software-factory/tools/stage	12.299s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.472s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	152.793s
ok  	github.com/GermanDZ/software-factory/internal/state	68.416s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/stage/plugin_test.go
  tools/stage/stage.sh
  tools/stage/stage_test.go
```

## Smoke

`make smoke` at ef7490450495e5477965b5505b0d1b31bf49d995: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
