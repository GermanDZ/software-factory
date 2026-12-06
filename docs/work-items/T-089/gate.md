---
tool: gate
command: make check
sha: 4bdc4994bd6e260c6b6ac1e1e43fcc99565f2b4f
result: pass
exit: 0
tree: 369f6bc1d4c84311f74505c91a84b67c09f42336
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 2f92ed20e47d9c89f0556b5e2b86329af4aaebfa2ed8a0a133ee47adb64c005b
signed: "no"
smoke_command: make smoke
smoke_sha: 4bdc4994bd6e260c6b6ac1e1e43fcc99565f2b4f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 4bdc4994bd6e260c6b6ac1e1e43fcc99565f2b4f, exit 0. The full output is gate.log, sha256 2f92ed20e47d9c89f0556b5e2b86329af4aaebfa2ed8a0a133ee47adb64c005b. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	114.513s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	115.908s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	86.224s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	108.447s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.045s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.015s
ok  	github.com/GermanDZ/software-factory/internal/brief	13.408s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	47.842s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.472s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	9.122s
ok  	github.com/GermanDZ/software-factory/internal/items	2.081s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.025s
ok  	github.com/GermanDZ/software-factory/internal/product	1.089s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	154.173s
ok  	github.com/GermanDZ/software-factory/internal/state	86.362s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.710s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.290s
ok  	github.com/GermanDZ/software-factory/steps	1.886s
ok  	github.com/GermanDZ/software-factory/tools/bench	45.767s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	55.575s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	65.152s
ok  	github.com/GermanDZ/software-factory/tools/smoke	11.764s
ok  	github.com/GermanDZ/software-factory/tools/stage	22.423s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.432s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4bdc4994bd6e260c6b6ac1e1e43fcc99565f2b4f: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
