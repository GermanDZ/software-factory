---
tool: gate
command: make check
sha: 7b54c021db51987a8b6415cdfd090bf66475948c
result: pass
exit: 0
tree: 2b10ba3cedad016162fe0c1f0e9c6f68b2c5c0cd
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 99bb119889b6dc1e87e8f848c5b0cd02dd99c09afec226e3a6431daca3eb08b8
signed: "no"
smoke_command: make smoke
smoke_sha: 7b54c021db51987a8b6415cdfd090bf66475948c
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 7b54c021db51987a8b6415cdfd090bf66475948c, exit 0. The full output is gate.log, sha256 99bb119889b6dc1e87e8f848c5b0cd02dd99c09afec226e3a6431daca3eb08b8. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/environ	0.029s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.459s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.390s
ok  	github.com/GermanDZ/software-factory/internal/items	0.895s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.018s
ok  	github.com/GermanDZ/software-factory/internal/product	0.249s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	403.566s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.084s
ok  	github.com/GermanDZ/software-factory/internal/state	173.884s
ok  	github.com/GermanDZ/software-factory/internal/testbin	0.015s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.029s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.571s
ok  	github.com/GermanDZ/software-factory/steps	0.329s
ok  	github.com/GermanDZ/software-factory/tools/bench	76.614s
ok  	github.com/GermanDZ/software-factory/tools/churn	1.176s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	48.433s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	7.665s
ok  	github.com/GermanDZ/software-factory/tools/process	178.953s
ok  	github.com/GermanDZ/software-factory/tools/replay	117.836s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.436s
ok  	github.com/GermanDZ/software-factory/tools/stage	14.490s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.777s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	310.933s
ok  	github.com/GermanDZ/software-factory/internal/state	128.694s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7b54c021db51987a8b6415cdfd090bf66475948c: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
