---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: fdd83b6afaf9cf482a39615716e638f9019d07c9
result: pass
exit: 0
tree: e34e887453a5e63f910f416ee81e3b2bcbec58f0
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: bf2e7c6af74018b3b85e34155a5ae1b643473c7113757c8e496357b52aff87a6
signed: "no"
smoke_command: make smoke
smoke_sha: fdd83b6afaf9cf482a39615716e638f9019d07c9
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at fdd83b6afaf9cf482a39615716e638f9019d07c9, exit 0. The full output is gate.log, sha256 bf2e7c6af74018b3b85e34155a5ae1b643473c7113757c8e496357b52aff87a6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.758s
ok  	github.com/GermanDZ/software-factory/internal/items	0.259s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.026s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	103.455s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.008s
ok  	github.com/GermanDZ/software-factory/internal/state	30.826s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.371s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.234s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.120s
ok  	github.com/GermanDZ/software-factory/steps	0.458s
ok  	github.com/GermanDZ/software-factory/tools/bench	82.538s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.459s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.229s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.578s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.052s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.566s
ok  	github.com/GermanDZ/software-factory/tools/process	291.867s
ok  	github.com/GermanDZ/software-factory/tools/replay	167.531s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	146.083s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.851s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.867s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.901s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.314s
ok  	github.com/GermanDZ/software-factory/internal/state	45.394s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at fdd83b6afaf9cf482a39615716e638f9019d07c9: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
