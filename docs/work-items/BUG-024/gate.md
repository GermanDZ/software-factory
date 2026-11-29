---
tool: gate
command: make check
sha: aaa3c512c431c81ce8337b4917c327fcdc4d131e
result: pass
exit: 0
tree: 9bd664a87f5b27f5ce0934e32965c05c29bb76f7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c7f89c9d23b3bc6f76d20db4696e81eee2ef910043ec663776c77defbc7bc84a
signed: "no"
smoke_command: make smoke
smoke_sha: aaa3c512c431c81ce8337b4917c327fcdc4d131e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at aaa3c512c431c81ce8337b4917c327fcdc4d131e, exit 0. The full output is gate.log, sha256 c7f89c9d23b3bc6f76d20db4696e81eee2ef910043ec663776c77defbc7bc84a. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	100.466s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	108.557s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	88.983s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	88.233s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.176s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.218s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.672s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	100.296s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.621s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.568s
ok  	github.com/GermanDZ/software-factory/internal/items	2.687s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.161s
ok  	github.com/GermanDZ/software-factory/internal/product	1.731s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	161.654s
ok  	github.com/GermanDZ/software-factory/internal/state	45.418s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.799s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.064s
ok  	github.com/GermanDZ/software-factory/steps	1.402s
ok  	github.com/GermanDZ/software-factory/tools/bench	49.445s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	90.147s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	46.225s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.949s
ok  	github.com/GermanDZ/software-factory/tools/stage	15.010s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at aaa3c512c431c81ce8337b4917c327fcdc4d131e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
