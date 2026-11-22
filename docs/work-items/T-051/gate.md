---
tool: gate
command: make check
sha: c7d2f916266e7935536d762d0f5aa65ee8e07a42
result: pass
exit: 0
tree: cff4b95c4099f1c8f40b1748351bd50f7ebe6f2a
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8b27fe5a0e77a212ed44b5aa22535bc9600aa5cbee1392a1817b52a60f95b2cb
signed: "no"
smoke_command: make smoke
smoke_sha: c7d2f916266e7935536d762d0f5aa65ee8e07a42
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at c7d2f916266e7935536d762d0f5aa65ee8e07a42, exit 0. The full output is gate.log, sha256 8b27fe5a0e77a212ed44b5aa22535bc9600aa5cbee1392a1817b52a60f95b2cb. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.861s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	74.071s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	93.859s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	84.434s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	96.127s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	82.745s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	80.703s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.126s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.126s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.605s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	90.152s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.446s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.285s
ok  	github.com/GermanDZ/software-factory/internal/items	3.634s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.162s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	136.080s
ok  	github.com/GermanDZ/software-factory/internal/state	36.455s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.960s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.941s
ok  	github.com/GermanDZ/software-factory/steps	1.196s
ok  	github.com/GermanDZ/software-factory/tools/bench	45.961s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.858s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	45.823s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at c7d2f916266e7935536d762d0f5aa65ee8e07a42: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
