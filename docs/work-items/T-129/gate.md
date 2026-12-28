---
tool: gate
command: s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"
sha: b3ef6e2f71f3ffe7e04e463ab53aed2d08ff8e8d
result: pass
exit: 0
tree: 749decf7b85b32bfc73afca3e60fee02450c1648
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 986b1b7844343f030793ba7229871d87e952c66435ad9ed2e20ae9415c208250
signed: "no"
smoke_command: make smoke
smoke_sha: b3ef6e2f71f3ffe7e04e463ab53aed2d08ff8e8d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`s="$(git show origin/main:tools/gate/gate.sh)" && sh -c "$s"` at b3ef6e2f71f3ffe7e04e463ab53aed2d08ff8e8d, exit 0. The full output is gate.log, sha256 986b1b7844343f030793ba7229871d87e952c66435ad9ed2e20ae9415c208250. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.152s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.138s
ok  	github.com/GermanDZ/software-factory/internal/items	0.288s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.087s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	139.460s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.032s
ok  	github.com/GermanDZ/software-factory/internal/state	44.984s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.008s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.482s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.076s
ok  	github.com/GermanDZ/software-factory/steps	0.151s
ok  	github.com/GermanDZ/software-factory/tools/bench	27.308s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.198s
ok  	github.com/GermanDZ/software-factory/tools/gate	2.285s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.548s
ok  	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	0.015s
ok  	github.com/GermanDZ/software-factory/tools/mutants	2.128s
ok  	github.com/GermanDZ/software-factory/tools/process	64.914s
ok  	github.com/GermanDZ/software-factory/tools/replay	47.326s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.935s
ok  	github.com/GermanDZ/software-factory/tools/stage	7.499s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.181s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	123.410s
ok  	github.com/GermanDZ/software-factory/internal/state	55.155s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at b3ef6e2f71f3ffe7e04e463ab53aed2d08ff8e8d: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
