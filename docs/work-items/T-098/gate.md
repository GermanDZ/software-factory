---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: e9c8be1db84e75c9807f4899f3cfb014102a806e
result: pass
exit: 0
tree: 0a2502291202df0e282974d918eb4f9646b221b7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 218fc108cdd77954096cc0f1517d08285819a7587f687e00734f72eac6a6860c
signed: "no"
smoke_command: make smoke
smoke_sha: e9c8be1db84e75c9807f4899f3cfb014102a806e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at e9c8be1db84e75c9807f4899f3cfb014102a806e, exit 0. The full output is gate.log, sha256 218fc108cdd77954096cc0f1517d08285819a7587f687e00734f72eac6a6860c. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.178s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.130s
ok  	github.com/GermanDZ/software-factory/internal/items	0.270s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.095s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	158.104s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	51.071s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.324s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.508s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.180s
ok  	github.com/GermanDZ/software-factory/steps	0.153s
ok  	github.com/GermanDZ/software-factory/tools/bench	30.914s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.286s
ok  	github.com/GermanDZ/software-factory/tools/gate	3.843s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.737s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.309s
ok  	github.com/GermanDZ/software-factory/tools/process	70.123s
ok  	github.com/GermanDZ/software-factory/tools/replay	49.014s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.912s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.698s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.521s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	134.799s
ok  	github.com/GermanDZ/software-factory/internal/state	58.731s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e9c8be1db84e75c9807f4899f3cfb014102a806e: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
