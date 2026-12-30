---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 557f4bdc967b2b4f2750e2496657be102b1ef005
result: pass
exit: 0
tree: ab0c9d8da9c9eca6f018f9545fa35d0f95077372
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 401d99237ae03dbd1909ce0a250b60868f3b93ab4e71e38e04dedc26efe142d2
signed: "no"
smoke_command: make smoke
smoke_sha: 557f4bdc967b2b4f2750e2496657be102b1ef005
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 557f4bdc967b2b4f2750e2496657be102b1ef005, exit 0. The full output is gate.log, sha256 401d99237ae03dbd1909ce0a250b60868f3b93ab4e71e38e04dedc26efe142d2. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.048s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.707s
ok  	github.com/GermanDZ/software-factory/internal/items	0.242s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.027s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	102.115s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.006s
ok  	github.com/GermanDZ/software-factory/internal/state	29.757s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.361s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.275s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.142s
ok  	github.com/GermanDZ/software-factory/steps	0.453s
ok  	github.com/GermanDZ/software-factory/tools/bench	82.446s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.241s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.106s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.697s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.050s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.225s
ok  	github.com/GermanDZ/software-factory/tools/process	177.880s
ok  	github.com/GermanDZ/software-factory/tools/replay	114.451s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.749s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.916s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.997s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	75.232s
ok  	github.com/GermanDZ/software-factory/internal/state	45.307s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 557f4bdc967b2b4f2750e2496657be102b1ef005: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
