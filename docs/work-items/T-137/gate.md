---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: e5a26f64df962b06cbfd3fe214d3a7ec61ec3b21
result: fail
exit: 3
tree: e284ff8680287e1c2815832ca9dbabf54624adf5
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f8a2fd5f5c2144a35088eb18e046d76783daf022a6f733d5dbad3b7ab23bb05b
signed: "no"
smoke_command: make smoke
smoke_sha: e5a26f64df962b06cbfd3fe214d3a7ec61ec3b21
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at e5a26f64df962b06cbfd3fe214d3a7ec61ec3b21, exit 3. The full output is gate.log, sha256 f8a2fd5f5c2144a35088eb18e046d76783daf022a6f733d5dbad3b7ab23bb05b. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.090s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	149.454s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	45.333s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.011s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.666s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.525s
ok  	github.com/GermanDZ/software-factory/steps	0.215s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.781s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.219s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.449s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	28.997s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.341s
ok  	github.com/GermanDZ/software-factory/tools/process	65.382s
ok  	github.com/GermanDZ/software-factory/tools/replay	50.941s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.122s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.153s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.234s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	129.781s
ok  	github.com/GermanDZ/software-factory/internal/state	58.919s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/gate/gate_test.go
  tools/process/viewsbudget_acceptance_test.go
  tools/smoke/smoke_test.go
```

## Smoke

`make smoke` at e5a26f64df962b06cbfd3fe214d3a7ec61ec3b21: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
