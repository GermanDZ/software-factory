---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: eafae200ab0f3bd731b01570bb5cbb99c0f5948b
result: pass
exit: 0
tree: 8b0377491fa714cbcde202170972a259eca353d1
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 4fffbe78cfbfb4f79db55d02763668ffc87854ab23b491951d0f1f03e8b9a2a8
signed: "no"
smoke_command: make smoke
smoke_sha: eafae200ab0f3bd731b01570bb5cbb99c0f5948b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 72282f21d1ddf4160340945940b74e35ee0094087b32f5313914da492bb18040
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at eafae200ab0f3bd731b01570bb5cbb99c0f5948b, exit 0. The full output is gate.log, sha256 4fffbe78cfbfb4f79db55d02763668ffc87854ab23b491951d0f1f03e8b9a2a8. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.452s
ok  	github.com/GermanDZ/software-factory/internal/items	0.241s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.066s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	89.824s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.016s
ok  	github.com/GermanDZ/software-factory/internal/state	26.916s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.380s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.232s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.150s
ok  	github.com/GermanDZ/software-factory/steps	0.456s
ok  	github.com/GermanDZ/software-factory/tools/bench	82.093s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.643s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.102s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	34.672s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.017s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.365s
ok  	github.com/GermanDZ/software-factory/tools/process	320.938s
ok  	github.com/GermanDZ/software-factory/tools/replay	193.522s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	173.700s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.816s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.420s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.481s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	75.559s
ok  	github.com/GermanDZ/software-factory/internal/state	47.858s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at eafae200ab0f3bd731b01570bb5cbb99c0f5948b: pass (exit 0). The full output is smoke.log, sha256 72282f21d1ddf4160340945940b74e35ee0094087b32f5313914da492bb18040. The last 7 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
factory: worktree: this checkout (/work/factory/tmp/factory-locked-2790877288/tmp/factory-smoke.RMcfAb/w) is not T-1's worktree: no branch claims T-1 yet; factory claim T-1 makes its branch and its worktree
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
