---
tool: gate
command: make check
sha: b839cde5179a613d605d4b51704c6846abbdbb4d
result: pass
exit: 0
tree: 93c3191ddc8e760629f84f79cad48a19eaae6ee2
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b618a2f3c382fd1f5347208c32ab6e92503669f02bd11e3f8b77f4d9e08652ff
signed: "no"
smoke_command: make smoke
smoke_sha: b839cde5179a613d605d4b51704c6846abbdbb4d
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at b839cde5179a613d605d4b51704c6846abbdbb4d, exit 0. The full output is gate.log, sha256 b618a2f3c382fd1f5347208c32ab6e92503669f02bd11e3f8b77f4d9e08652ff. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	13.850s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	66.045s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	82.723s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	72.702s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	87.166s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	72.765s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	73.286s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.150s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.120s
ok  	github.com/GermanDZ/software-factory/internal/brief	5.100s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	81.784s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.103s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.343s
ok  	github.com/GermanDZ/software-factory/internal/items	2.253s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.135s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	116.900s
ok  	github.com/GermanDZ/software-factory/internal/state	30.665s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.368s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.793s
ok  	github.com/GermanDZ/software-factory/steps	0.631s
ok  	github.com/GermanDZ/software-factory/tools/bench	41.653s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	34.078s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	40.681s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at b839cde5179a613d605d4b51704c6846abbdbb4d: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
