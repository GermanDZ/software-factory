---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: 983b96215558250c865a004910c7d9ec1942000b
result: pass
exit: 0
tree: 4562de78cb06d34605f5aad14b20d79cf2d26170
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 312a93fadaf2835c8b57d5c962e5af1a667e4903103fbf5fc938ec3361789d6f
signed: "no"
smoke_command: make smoke
smoke_sha: 983b96215558250c865a004910c7d9ec1942000b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at 983b96215558250c865a004910c7d9ec1942000b, exit 0. The full output is gate.log, sha256 312a93fadaf2835c8b57d5c962e5af1a667e4903103fbf5fc938ec3361789d6f. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.281s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.825s
ok  	github.com/GermanDZ/software-factory/internal/items	0.458s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.008s
ok  	github.com/GermanDZ/software-factory/internal/product	0.131s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	225.258s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.039s
ok  	github.com/GermanDZ/software-factory/internal/state	62.753s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.335s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.757s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.941s
ok  	github.com/GermanDZ/software-factory/steps	0.200s
ok  	github.com/GermanDZ/software-factory/tools/bench	45.891s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.351s
ok  	github.com/GermanDZ/software-factory/tools/gate	3.662s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.443s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.098s
ok  	github.com/GermanDZ/software-factory/tools/mutants	4.790s
ok  	github.com/GermanDZ/software-factory/tools/process	104.324s
ok  	github.com/GermanDZ/software-factory/tools/replay	99.962s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.821s
ok  	github.com/GermanDZ/software-factory/tools/stage	17.041s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.594s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	262.301s
ok  	github.com/GermanDZ/software-factory/internal/state	97.385s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 983b96215558250c865a004910c7d9ec1942000b: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
