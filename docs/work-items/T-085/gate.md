---
tool: gate
command: make check
sha: 26e7e379a7505441838efeab071a59aad8ea5e0e
result: pass
exit: 0
tree: f02dfa78d935e24fb5f911371ad5c0a6bdae0ddd
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 5552fb3b604e931377283d5d9958abe41104c34807185dee9cff0e7e5c34b282
signed: "no"
smoke_command: make smoke
smoke_sha: 26e7e379a7505441838efeab071a59aad8ea5e0e
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 26e7e379a7505441838efeab071a59aad8ea5e0e, exit 0. The full output is gate.log, sha256 5552fb3b604e931377283d5d9958abe41104c34807185dee9cff0e7e5c34b282. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	136.192s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	152.983s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	114.715s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	120.110s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.152s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.180s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.820s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	53.859s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.863s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.831s
ok  	github.com/GermanDZ/software-factory/internal/items	3.678s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.173s
ok  	github.com/GermanDZ/software-factory/internal/product	1.018s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	168.057s
ok  	github.com/GermanDZ/software-factory/internal/state	97.585s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.280s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.650s
ok  	github.com/GermanDZ/software-factory/steps	1.696s
ok  	github.com/GermanDZ/software-factory/tools/bench	54.350s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	61.755s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	85.925s
ok  	github.com/GermanDZ/software-factory/tools/smoke	15.820s
ok  	github.com/GermanDZ/software-factory/tools/stage	27.538s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.258s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 26e7e379a7505441838efeab071a59aad8ea5e0e: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
