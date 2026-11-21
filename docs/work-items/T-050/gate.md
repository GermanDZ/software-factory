---
tool: gate
command: make check
sha: f53f89181853522d0544b90c9903f0d4a1dad93b
result: pass
exit: 0
tree: cbe1fe57705bb3665fd24971f0f816ef4bbbf1e3
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c809a3c0a1600c5fcf95105985b87fa8348586d63ed09d0d45b9696d9d9f8ed6
signed: "no"
smoke_command: make smoke
smoke_sha: f53f89181853522d0544b90c9903f0d4a1dad93b
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at f53f89181853522d0544b90c9903f0d4a1dad93b, exit 0. The full output is gate.log, sha256 c809a3c0a1600c5fcf95105985b87fa8348586d63ed09d0d45b9696d9d9f8ed6. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	12.413s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	66.799s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	86.169s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	77.845s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	87.365s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	73.454s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	74.543s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.130s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.104s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.680s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	84.078s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.851s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.512s
ok  	github.com/GermanDZ/software-factory/internal/items	3.196s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.235s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	120.932s
ok  	github.com/GermanDZ/software-factory/internal/state	36.956s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.523s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.941s
ok  	github.com/GermanDZ/software-factory/steps	1.106s
ok  	github.com/GermanDZ/software-factory/tools/bench	44.442s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	35.917s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	43.940s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f53f89181853522d0544b90c9903f0d4a1dad93b: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
