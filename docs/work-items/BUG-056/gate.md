---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 3acb52e97f4b4748b7c1a25db7c13f9698b74c3d
result: fail
exit: 3
tree: 249c6dfcfba539054df710ddade3c95e1856e3e1
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 4abc7a68b84aeaa6ca64d4b21d0b4d50df5ac823f7cd67a65cf1e8031ce5ab07
signed: "no"
smoke_command: make smoke
smoke_sha: 3acb52e97f4b4748b7c1a25db7c13f9698b74c3d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 3acb52e97f4b4748b7c1a25db7c13f9698b74c3d, exit 3. The full output is gate.log, sha256 4abc7a68b84aeaa6ca64d4b21d0b4d50df5ac823f7cd67a65cf1e8031ce5ab07. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.471s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.042s
ok  	github.com/GermanDZ/software-factory/steps	0.155s
ok  	github.com/GermanDZ/software-factory/tools/bench	26.107s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.198s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.297s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	29.776s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.248s
ok  	github.com/GermanDZ/software-factory/tools/process	64.832s
ok  	github.com/GermanDZ/software-factory/tools/replay	49.705s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.272s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.504s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.485s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	133.423s
ok  	github.com/GermanDZ/software-factory/internal/state	59.076s
go build -o bin/factory ./cmd/factory
gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:
  tools/process/benchmarks_test.go
  tools/process/execwrites_test.go
  tools/process/lint_test.go
  tools/process/runtmp_test.go
  tools/process/sharedbin_acceptance_test.go
  tools/process/testgithostile_test.go
  tools/smoke/smoke_test.go
  tools/stage/plugin_test.go
  tools/stage/stage_test.go
```

## Smoke

`make smoke` at 3acb52e97f4b4748b7c1a25db7c13f9698b74c3d: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
