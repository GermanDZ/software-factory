---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: cdcfdd33cc07a311652246d6f2da31d6502b32bd
result: pass
exit: 0
tree: 7a63ab64f3d08edd716b8831f32de96e1b5958bb
host: Linux 7.0.14-35-pve x86_64
log: gate.log
log_sha256: 6df188c3fbce1dc542195fa7548b420cc02f45d86b1fe1c6151bb4c175bafca6
signed: "no"
smoke_command: make smoke
smoke_sha: cdcfdd33cc07a311652246d6f2da31d6502b32bd
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at cdcfdd33cc07a311652246d6f2da31d6502b32bd, exit 0. The full output is gate.log, sha256 6df188c3fbce1dc542195fa7548b420cc02f45d86b1fe1c6151bb4c175bafca6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.069s
ok  	github.com/GermanDZ/software-factory/internal/items	0.122s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.004s
ok  	github.com/GermanDZ/software-factory/internal/product	0.027s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	101.555s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.012s
ok  	github.com/GermanDZ/software-factory/internal/state	29.935s
ok  	github.com/GermanDZ/software-factory/internal/testbin	3.371s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.242s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.107s
ok  	github.com/GermanDZ/software-factory/steps	0.493s
ok  	github.com/GermanDZ/software-factory/tools/bench	85.392s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.292s
ok  	github.com/GermanDZ/software-factory/tools/gate	1.363s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	25.133s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.035s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.335s
ok  	github.com/GermanDZ/software-factory/tools/process	304.911s
ok  	github.com/GermanDZ/software-factory/tools/replay	172.812s
ok  	github.com/GermanDZ/software-factory/tools/replay/realcases	148.544s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.887s
ok  	github.com/GermanDZ/software-factory/tools/stage	8.377s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.137s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	76.215s
ok  	github.com/GermanDZ/software-factory/internal/state	49.164s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at cdcfdd33cc07a311652246d6f2da31d6502b32bd: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
