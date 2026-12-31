---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: e05d3e739f21f382aefaf9fff667b7c957f5a55f
result: pass
exit: 0
tree: 84c68fd83e7a9ace687d8d5d7058956df09d0dc9
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 18a086611692ac2e3decfa0d80c90862c225bbac1100a39a317cb255e936c99c
signed: "no"
smoke_command: make smoke
smoke_sha: e05d3e739f21f382aefaf9fff667b7c957f5a55f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at e05d3e739f21f382aefaf9fff667b7c957f5a55f, exit 0. The full output is gate.log, sha256 18a086611692ac2e3decfa0d80c90862c225bbac1100a39a317cb255e936c99c. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.648s
ok  	github.com/GermanDZ/software-factory/internal/items	0.123s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.003s
ok  	github.com/GermanDZ/software-factory/internal/product	0.026s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	102.005s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.007s
ok  	github.com/GermanDZ/software-factory/internal/state	30.504s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.381s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.274s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.341s
ok  	github.com/GermanDZ/software-factory/steps	0.463s
ok  	github.com/GermanDZ/software-factory/tools/bench	82.833s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.250s
ok  	github.com/GermanDZ/software-factory/tools/gate	0.807s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.990s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.035s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.078s
ok  	github.com/GermanDZ/software-factory/tools/process	278.118s
ok  	github.com/GermanDZ/software-factory/tools/replay	184.011s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	161.552s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.000s
ok  	github.com/GermanDZ/software-factory/tools/stage	11.519s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.101s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	75.652s
ok  	github.com/GermanDZ/software-factory/internal/state	49.641s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e05d3e739f21f382aefaf9fff667b7c957f5a55f: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
