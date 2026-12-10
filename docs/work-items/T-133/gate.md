---
tool: gate
command: make check
sha: 8575deb1a7c9238acf4f1777e515e920bb53f0b1
result: pass
exit: 0
tree: 4c2fe53a9872040bbd02961453ca0c02ff950457
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 79214885de97dad98d07d66d332bf56fa5fe0f1e19a54def07658676daceac34
signed: "no"
smoke_command: make smoke
smoke_sha: 8575deb1a7c9238acf4f1777e515e920bb53f0b1
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 8575deb1a7c9238acf4f1777e515e920bb53f0b1, exit 0. The full output is gate.log, sha256 79214885de97dad98d07d66d332bf56fa5fe0f1e19a54def07658676daceac34. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	47.723s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	46.510s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	32.513s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	47.555s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.237s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.222s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.541s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.419s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.222s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.375s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.913s
ok  	github.com/GermanDZ/software-factory/internal/items	0.475s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.221s
ok  	github.com/GermanDZ/software-factory/internal/product	0.396s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	138.828s
ok  	github.com/GermanDZ/software-factory/internal/state	47.021s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.095s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.849s
ok  	github.com/GermanDZ/software-factory/steps	0.438s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.824s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	26.205s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	39.475s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.375s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.659s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.944s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 8575deb1a7c9238acf4f1777e515e920bb53f0b1: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
