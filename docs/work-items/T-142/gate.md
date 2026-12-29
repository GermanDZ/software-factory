---
tool: gate
command: make check
sha: 6693692809b59bd9daa46ecc3773d3dd2d716b18
result: pass
exit: 0
tree: caf951345e6aa5ca51c05fbf4f2d94392ad8925a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7a068cb0889726419c8b07bd0badf45e17774f6cceae8d172cb618ff4e2fe0ed
signed: "no"
smoke_command: make smoke
smoke_sha: 6693692809b59bd9daa46ecc3773d3dd2d716b18
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 6693692809b59bd9daa46ecc3773d3dd2d716b18, exit 0. The full output is gate.log, sha256 7a068cb0889726419c8b07bd0badf45e17774f6cceae8d172cb618ff4e2fe0ed. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/dashboard	18.230s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.010s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.242s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.221s
ok  	github.com/GermanDZ/software-factory/internal/items	0.404s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.116s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	160.727s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.042s
ok  	github.com/GermanDZ/software-factory/internal/state	50.466s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.714s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.180s
ok  	github.com/GermanDZ/software-factory/steps	0.247s
ok  	github.com/GermanDZ/software-factory/tools/bench	14.614s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.011s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	33.647s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.836s
ok  	github.com/GermanDZ/software-factory/tools/process	103.461s
ok  	github.com/GermanDZ/software-factory/tools/replay	63.505s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.939s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.293s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.336s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	152.127s
ok  	github.com/GermanDZ/software-factory/internal/state	62.037s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 6693692809b59bd9daa46ecc3773d3dd2d716b18: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
