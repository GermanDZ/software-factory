---
tool: gate
command: make check
sha: 3029d8ccfc3f168f3e47203f6d64c6874da9fc42
result: pass
exit: 0
tree: 3b9b3fdbca5c6500cde5b44870369d05ed7c5b04
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 38e6aafbed63499b5ad7d069f1367facf0a7847f916e464525ce8adb32640e87
signed: "no"
smoke_command: make smoke
smoke_sha: 3029d8ccfc3f168f3e47203f6d64c6874da9fc42
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 3029d8ccfc3f168f3e47203f6d64c6874da9fc42, exit 0. The full output is gate.log, sha256 38e6aafbed63499b5ad7d069f1367facf0a7847f916e464525ce8adb32640e87. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	141.396s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	141.208s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	72.070s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	86.882s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.602s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.239s
ok  	github.com/GermanDZ/software-factory/internal/brief	22.885s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	33.768s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.377s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.669s
ok  	github.com/GermanDZ/software-factory/internal/items	0.784s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.224s
ok  	github.com/GermanDZ/software-factory/internal/product	0.437s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	472.366s
ok  	github.com/GermanDZ/software-factory/internal/state	228.109s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.272s
ok  	github.com/GermanDZ/software-factory/internal/tools	12.429s
ok  	github.com/GermanDZ/software-factory/steps	0.906s
ok  	github.com/GermanDZ/software-factory/tools/bench	105.347s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	86.593s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	55.373s
ok  	github.com/GermanDZ/software-factory/tools/smoke	4.699s
ok  	github.com/GermanDZ/software-factory/tools/stage	15.176s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	8.653s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3029d8ccfc3f168f3e47203f6d64c6874da9fc42: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
