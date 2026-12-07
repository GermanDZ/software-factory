---
tool: gate
command: make check
sha: 9df17e9da76e749d95c2184be59b4bbc7c312987
result: pass
exit: 0
tree: 9b2193ef47d29e79d780ca12de820f2c6805930c
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: cb68589dc7126c0238d4d78e62c0c77c31bbaa629783033fcb0844b9fcfe2a66
signed: "no"
smoke_command: make smoke
smoke_sha: 9df17e9da76e749d95c2184be59b4bbc7c312987
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 9df17e9da76e749d95c2184be59b4bbc7c312987, exit 0. The full output is gate.log, sha256 cb68589dc7126c0238d4d78e62c0c77c31bbaa629783033fcb0844b9fcfe2a66. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	114.884s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	119.065s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	87.796s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	99.845s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.037s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.013s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.238s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	41.631s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.546s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.703s
ok  	github.com/GermanDZ/software-factory/internal/items	2.499s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.071s
ok  	github.com/GermanDZ/software-factory/internal/product	0.867s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	141.731s
ok  	github.com/GermanDZ/software-factory/internal/state	90.569s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.332s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.122s
ok  	github.com/GermanDZ/software-factory/steps	1.809s
ok  	github.com/GermanDZ/software-factory/tools/bench	45.403s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	53.825s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	59.289s
ok  	github.com/GermanDZ/software-factory/tools/smoke	11.379s
ok  	github.com/GermanDZ/software-factory/tools/stage	22.803s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.287s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 9df17e9da76e749d95c2184be59b4bbc7c312987: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
