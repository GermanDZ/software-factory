---
tool: gate
command: make check
sha: 4e7c9e456ad2fed16838bd4530edeb80b03d2b58
result: pass
exit: 0
tree: 3d99d7c105bdd173592313e32ccad54b1f5936c0
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 759b2eb9447ceed72ea654667049f70bc4aaabea32b6c1b4536747e001fd0ecd
signed: "no"
smoke_command: make smoke
smoke_sha: 4e7c9e456ad2fed16838bd4530edeb80b03d2b58
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 4e7c9e456ad2fed16838bd4530edeb80b03d2b58, exit 0. The full output is gate.log, sha256 759b2eb9447ceed72ea654667049f70bc4aaabea32b6c1b4536747e001fd0ecd. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	60.156s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	56.296s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	47.678s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	64.255s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.056s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.015s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.794s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	21.623s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.009s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.497s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	2.242s
ok  	github.com/GermanDZ/software-factory/internal/items	0.934s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.027s
ok  	github.com/GermanDZ/software-factory/internal/product	0.317s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	198.965s
ok  	github.com/GermanDZ/software-factory/internal/state	69.034s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.238s
ok  	github.com/GermanDZ/software-factory/internal/tools	3.346s
ok  	github.com/GermanDZ/software-factory/steps	0.256s
ok  	github.com/GermanDZ/software-factory/tools/bench	22.870s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	44.308s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	54.945s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.688s
ok  	github.com/GermanDZ/software-factory/tools/stage	11.450s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.483s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4e7c9e456ad2fed16838bd4530edeb80b03d2b58: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
