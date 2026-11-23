---
tool: gate
command: make check
sha: a573deec6d0792e550e4f7647054081a6875b102
result: pass
exit: 0
tree: 201e99b60d49e65ea8537e6a848e54c933df9d3c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 00caad0282ee750326b697d86ea5c0f118dfa5923ffef6cd80099c6de37c6221
signed: "no"
smoke_command: make smoke
smoke_sha: a573deec6d0792e550e4f7647054081a6875b102
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at a573deec6d0792e550e4f7647054081a6875b102, exit 0. The full output is gate.log, sha256 00caad0282ee750326b697d86ea5c0f118dfa5923ffef6cd80099c6de37c6221. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	96.509s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	104.287s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	85.467s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	88.073s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.164s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.105s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.615s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	95.413s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.285s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.179s
ok  	github.com/GermanDZ/software-factory/internal/items	2.337s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.156s
ok  	github.com/GermanDZ/software-factory/internal/product	1.440s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	164.904s
ok  	github.com/GermanDZ/software-factory/internal/state	42.097s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.476s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.818s
ok  	github.com/GermanDZ/software-factory/steps	0.917s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.650s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	87.002s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	47.890s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.054s
ok  	github.com/GermanDZ/software-factory/tools/stage	15.276s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at a573deec6d0792e550e4f7647054081a6875b102: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
