---
tool: gate
command: make check
sha: 59c6f0fa7cdcc406daad924bcf79c2111e268dcc
result: pass
exit: 0
tree: 0ba1d044f2277c973a1f33bda7d0db59fbf7705e
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7636273e774290cdce53ab749b0d1d6bcd280babd62fedc9b544ed2c099598bc
signed: "no"
smoke_command: make smoke
smoke_sha: 59c6f0fa7cdcc406daad924bcf79c2111e268dcc
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 59c6f0fa7cdcc406daad924bcf79c2111e268dcc, exit 0. The full output is gate.log, sha256 7636273e774290cdce53ab749b0d1d6bcd280babd62fedc9b544ed2c099598bc. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	77.379s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	58.650s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	33.194s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	47.987s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.247s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.228s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.700s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	20.347s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.417s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.943s
ok  	github.com/GermanDZ/software-factory/internal/items	0.468s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.251s
ok  	github.com/GermanDZ/software-factory/internal/product	0.348s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	105.145s
ok  	github.com/GermanDZ/software-factory/internal/state	44.865s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.906s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.097s
ok  	github.com/GermanDZ/software-factory/steps	0.407s
ok  	github.com/GermanDZ/software-factory/tools/bench	15.071s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	24.712s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	31.904s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.966s
ok  	github.com/GermanDZ/software-factory/tools/stage	9.994s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.251s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 59c6f0fa7cdcc406daad924bcf79c2111e268dcc: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
