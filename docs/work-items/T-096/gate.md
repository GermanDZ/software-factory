---
tool: gate
command: make check
sha: 2a7d32f8bab8318765dbe04bf3c7fac6c458a1a5
result: pass
exit: 0
tree: efa59ee724464c4b0a604d7d22f7591fa32bf2ce
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e7930a21f47367663e1d8d42f234c7136deb45a80ec819d79a9397cd22fa690d
signed: "no"
smoke_command: make smoke
smoke_sha: 2a7d32f8bab8318765dbe04bf3c7fac6c458a1a5
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 2a7d32f8bab8318765dbe04bf3c7fac6c458a1a5, exit 0. The full output is gate.log, sha256 e7930a21f47367663e1d8d42f234c7136deb45a80ec819d79a9397cd22fa690d. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	113.676s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	123.320s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	84.807s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	101.159s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.042s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.013s
ok  	github.com/GermanDZ/software-factory/internal/brief	13.378s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	40.023s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.497s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.458s
ok  	github.com/GermanDZ/software-factory/internal/items	2.676s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.068s
ok  	github.com/GermanDZ/software-factory/internal/product	0.804s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	143.905s
ok  	github.com/GermanDZ/software-factory/internal/state	90.760s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.370s
ok  	github.com/GermanDZ/software-factory/internal/tools	5.856s
ok  	github.com/GermanDZ/software-factory/steps	1.631s
ok  	github.com/GermanDZ/software-factory/tools/bench	43.882s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	54.607s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	58.024s
ok  	github.com/GermanDZ/software-factory/tools/smoke	10.166s
ok  	github.com/GermanDZ/software-factory/tools/stage	21.631s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.642s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 2a7d32f8bab8318765dbe04bf3c7fac6c458a1a5: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
