---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: def30007e2232df3bae0def56da7e5c2d3a02139
result: fail
exit: 3
tree: e632de5778504c0896232df4b1cc8835b8cdbef6
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 09dbdce5828267a6a6608dcc42d1147e06562331d4c9b25c4e9e167ef8dbc4c1
signed: "no"
smoke_command: make smoke
smoke_sha: def30007e2232df3bae0def56da7e5c2d3a02139
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at def30007e2232df3bae0def56da7e5c2d3a02139, exit 3. The full output is gate.log, sha256 09dbdce5828267a6a6608dcc42d1147e06562331d4c9b25c4e9e167ef8dbc4c1. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.088s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.266s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	46.144s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.007s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.463s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.028s
ok  	github.com/GermanDZ/software-factory/steps	0.153s
ok  	github.com/GermanDZ/software-factory/tools/bench	25.909s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.196s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.338s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.006s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.168s
ok  	github.com/GermanDZ/software-factory/tools/process	58.971s
ok  	github.com/GermanDZ/software-factory/tools/replay	26.507s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.333s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.088s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.047s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	123.344s
ok  	github.com/GermanDZ/software-factory/internal/state	56.062s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  .claude/factory.yml
  tools/process/observe_test.go
```

## Smoke

`make smoke` at def30007e2232df3bae0def56da7e5c2d3a02139: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
