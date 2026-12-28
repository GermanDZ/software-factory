---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 0f8e30d0b9f20525ab1096d0163177edd0a03acb
result: fail
exit: 3
tree: 504cfff6ac8fbc104f8af1ebfb50ef5631bbc03a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 515d7de6249c39d78aac123e11b19a8217f96e92437d4e8f1049c03e19d7358a
signed: "no"
smoke_command: make smoke
smoke_sha: 0f8e30d0b9f20525ab1096d0163177edd0a03acb
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 0f8e30d0b9f20525ab1096d0163177edd0a03acb, exit 3. The full output is gate.log, sha256 515d7de6249c39d78aac123e11b19a8217f96e92437d4e8f1049c03e19d7358a. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/product	0.100s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.118s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.030s
ok  	github.com/GermanDZ/software-factory/internal/state	46.675s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.478s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.126s
ok  	github.com/GermanDZ/software-factory/steps	0.155s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.347s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.200s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.442s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	28.118s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.165s
ok  	github.com/GermanDZ/software-factory/tools/process	71.868s
ok  	github.com/GermanDZ/software-factory/tools/replay	59.497s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.268s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.396s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.113s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	157.026s
ok  	github.com/GermanDZ/software-factory/internal/state	62.505s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/stage/plugin_test.go
  tools/stage/stage.sh
  tools/stage/stage_test.go
```

## Smoke

`make smoke` at 0f8e30d0b9f20525ab1096d0163177edd0a03acb: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
