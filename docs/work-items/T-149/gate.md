---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 825ba90428663f2ab0c6f1062b764880e88e5ae7
result: pass
exit: 0
tree: 77382dad44c29caa2b050934c9c07367d7b320ec
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: e9874b7c92011e09c655fb3f13fb9aaeb40e1363c4c3756d89981b2c2fa9d4d4
signed: "no"
smoke_command: make smoke
smoke_sha: 825ba90428663f2ab0c6f1062b764880e88e5ae7
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 825ba90428663f2ab0c6f1062b764880e88e5ae7, exit 0. The full output is gate.log, sha256 e9874b7c92011e09c655fb3f13fb9aaeb40e1363c4c3756d89981b2c2fa9d4d4. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.079s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.931s
ok  	github.com/GermanDZ/software-factory/internal/items	0.147s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.037s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	101.877s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.008s
ok  	github.com/GermanDZ/software-factory/internal/state	29.474s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.363s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.259s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.123s
ok  	github.com/GermanDZ/software-factory/steps	0.487s
ok  	github.com/GermanDZ/software-factory/tools/bench	82.988s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.350s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.185s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	22.219s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.041s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.024s
ok  	github.com/GermanDZ/software-factory/tools/process	213.644s
ok  	github.com/GermanDZ/software-factory/tools/replay	114.514s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.616s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.274s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.780s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.192s
ok  	github.com/GermanDZ/software-factory/internal/state	49.933s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 825ba90428663f2ab0c6f1062b764880e88e5ae7: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
