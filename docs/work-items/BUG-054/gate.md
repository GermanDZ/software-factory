---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 480f9215bd4cd3948c6762411d6abc5d8dc15e4a
result: pass
exit: 0
tree: 10e2141422cd859fed8922c04326bad6ce48bf5d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c748504870b0317dd7e9a4b8f10f2f136f3053b830c04f2b7ddb0001fc0fef8e
signed: "no"
smoke_command: make smoke
smoke_sha: 480f9215bd4cd3948c6762411d6abc5d8dc15e4a
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 480f9215bd4cd3948c6762411d6abc5d8dc15e4a, exit 0. The full output is gate.log, sha256 c748504870b0317dd7e9a4b8f10f2f136f3053b830c04f2b7ddb0001fc0fef8e. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.154s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.311s
ok  	github.com/GermanDZ/software-factory/internal/items	0.262s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.090s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	146.171s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	45.444s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.009s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.573s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.232s
ok  	github.com/GermanDZ/software-factory/steps	0.243s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.037s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.203s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.376s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.265s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.014s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.161s
ok  	github.com/GermanDZ/software-factory/tools/process	71.158s
ok  	github.com/GermanDZ/software-factory/tools/replay	49.230s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.269s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.286s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.320s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	131.573s
ok  	github.com/GermanDZ/software-factory/internal/state	59.632s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 480f9215bd4cd3948c6762411d6abc5d8dc15e4a: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
