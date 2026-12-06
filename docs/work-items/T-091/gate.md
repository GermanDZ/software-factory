---
tool: gate
command: make check
sha: e850201c2099e73841a60fedd74c09ce3a032f4f
result: pass
exit: 0
tree: c78dd1e828beaaf268a81235e1918a010a739418
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: db7de4189716313075599ca1f974c481ee884dfac46fde92742295dbe5d84889
signed: "no"
smoke_command: make smoke
smoke_sha: e850201c2099e73841a60fedd74c09ce3a032f4f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at e850201c2099e73841a60fedd74c09ce3a032f4f, exit 0. The full output is gate.log, sha256 db7de4189716313075599ca1f974c481ee884dfac46fde92742295dbe5d84889. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	131.165s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	140.499s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	92.001s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	113.533s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.034s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.018s
ok  	github.com/GermanDZ/software-factory/internal/brief	12.007s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	42.215s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.041s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	8.944s
ok  	github.com/GermanDZ/software-factory/internal/items	2.710s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.028s
ok  	github.com/GermanDZ/software-factory/internal/product	1.199s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	192.228s
ok  	github.com/GermanDZ/software-factory/internal/state	112.138s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.254s
ok  	github.com/GermanDZ/software-factory/internal/tools	7.819s
ok  	github.com/GermanDZ/software-factory/steps	2.460s
ok  	github.com/GermanDZ/software-factory/tools/bench	63.927s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	75.598s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	90.449s
ok  	github.com/GermanDZ/software-factory/tools/smoke	16.461s
ok  	github.com/GermanDZ/software-factory/tools/stage	29.475s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	13.005s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at e850201c2099e73841a60fedd74c09ce3a032f4f: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
