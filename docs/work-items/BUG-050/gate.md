---
tool: gate
command: make check
sha: 758b8185544b28af4112150d23653d1a84b8b647
result: fail
exit: 2
tree: 59d92df310165046ece02b34c754deabf204a6f4
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8c22958c7459d53323e4b11206dff5c87d4527bbfa505125f49e9d2209297aee
signed: "no"
smoke_command: make smoke
smoke_sha: 758b8185544b28af4112150d23653d1a84b8b647
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: fail

`make check` at 758b8185544b28af4112150d23653d1a84b8b647, exit 2. The full output is gate.log, sha256 8c22958c7459d53323e4b11206dff5c87d4527bbfa505125f49e9d2209297aee. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.011s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.659s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	11.720s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.008s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.136s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.877s
ok  	github.com/GermanDZ/software-factory/internal/items	0.258s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.007s
ok  	github.com/GermanDZ/software-factory/internal/product	0.092s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	106.015s
ok  	github.com/GermanDZ/software-factory/internal/sandbox	0.031s
ok  	github.com/GermanDZ/software-factory/internal/state	32.471s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.452s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.961s
ok  	github.com/GermanDZ/software-factory/steps	0.134s
ok  	github.com/GermanDZ/software-factory/tools/bench	10.458s
ok  	github.com/GermanDZ/software-factory/tools/churn	0.007s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.266s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/mutants	3.414s
ok  	github.com/GermanDZ/software-factory/tools/process	69.973s
ok  	github.com/GermanDZ/software-factory/tools/replay	44.579s
?   	github.com/GermanDZ/software-factory/tools/replay/replaycase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.413s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.080s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.079s
FAIL
make: *** [test] Error 1
```

## Smoke

`make smoke` at 758b8185544b28af4112150d23653d1a84b8b647: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
