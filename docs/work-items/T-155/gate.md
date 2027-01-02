---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: e47c16c7b330ae2e69cc812c12f1f72a40ae122e
result: pass
exit: 0
tree: 749f45821845ebcf07d7f07501c13d8c7f84f076
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 9c05faf39be6f07d43f554c49275dc7f5be3744bf5e160c65166e7d099145c67
signed: "no"
smoke_command: make smoke
smoke_sha: e47c16c7b330ae2e69cc812c12f1f72a40ae122e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at e47c16c7b330ae2e69cc812c12f1f72a40ae122e, exit 0. The full output is gate.log, sha256 9c05faf39be6f07d43f554c49275dc7f5be3744bf5e160c65166e7d099145c67. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.679s
ok  	github.com/GermanDZ/software-factory/internal/items	0.133s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.024s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	103.905s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.007s
ok  	github.com/GermanDZ/software-factory/internal/state	30.807s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.378s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.249s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.148s
ok  	github.com/GermanDZ/software-factory/steps	0.490s
ok  	github.com/GermanDZ/software-factory/tools/bench	85.678s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.558s
ok  	github.com/GermanDZ/software-factory/tools/gate	0.825s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.773s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.023s
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.450s
ok  	github.com/GermanDZ/software-factory/tools/process	298.067s
ok  	github.com/GermanDZ/software-factory/tools/replay	190.186s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	144.958s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	5.312s
ok  	github.com/GermanDZ/software-factory/tools/stage	10.820s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.212s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	75.779s
ok  	github.com/GermanDZ/software-factory/internal/state	48.257s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e47c16c7b330ae2e69cc812c12f1f72a40ae122e: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
