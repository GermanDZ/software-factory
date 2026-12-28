---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 19604aa448cef468752d1a1396d7aebba1fb0ca4
result: fail
exit: 3
tree: abc7dd437d48cfbb11c8f71213bde001b2d8ce9f
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 6e6e4ac8ad54b42144b28e3a7f6e5b99adeeca4b1f268d354916e5a09a9ed0e5
signed: "no"
smoke_command: make smoke
smoke_sha: 19604aa448cef468752d1a1396d7aebba1fb0ca4
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 19604aa448cef468752d1a1396d7aebba1fb0ca4, exit 3. The full output is gate.log, sha256 6e6e4ac8ad54b42144b28e3a7f6e5b99adeeca4b1f268d354916e5a09a9ed0e5. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.089s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.286s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	45.092s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.007s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.603s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.063s
ok  	github.com/GermanDZ/software-factory/steps	0.152s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.544s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.205s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.407s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.129s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.013s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.150s
ok  	github.com/GermanDZ/software-factory/tools/process	70.134s
ok  	github.com/GermanDZ/software-factory/tools/replay	52.253s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.712s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.398s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.301s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	125.998s
ok  	github.com/GermanDZ/software-factory/internal/state	56.257s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/stage/plugin_test.go
  tools/stage/stage.sh
  tools/stage/stage_test.go
```

## Smoke

`make smoke` at 19604aa448cef468752d1a1396d7aebba1fb0ca4: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
