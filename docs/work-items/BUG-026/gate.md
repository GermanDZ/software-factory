---
tool: gate
command: make check
sha: 7df1d2df017524a9f9b106c256668329abd3068f
result: pass
exit: 0
tree: 0c8581237967ab2ba5879ca7efa758caec491b96
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: c3ec1f3102255eddce63eb52130562f4d1fe3dfdba0b589724f96383d6b6c159
signed: "no"
smoke_command: make smoke
smoke_sha: 7df1d2df017524a9f9b106c256668329abd3068f
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 7df1d2df017524a9f9b106c256668329abd3068f, exit 0. The full output is gate.log, sha256 c3ec1f3102255eddce63eb52130562f4d1fe3dfdba0b589724f96383d6b6c159. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	96.053s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	112.347s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	86.489s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	86.852s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.165s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.129s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.112s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	38.992s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.961s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	7.515s
ok  	github.com/GermanDZ/software-factory/internal/items	3.560s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.178s
ok  	github.com/GermanDZ/software-factory/internal/product	1.405s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	138.609s
ok  	github.com/GermanDZ/software-factory/internal/state	77.381s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.898s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.554s
ok  	github.com/GermanDZ/software-factory/steps	1.118s
ok  	github.com/GermanDZ/software-factory/tools/bench	43.714s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	46.901s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	71.215s
ok  	github.com/GermanDZ/software-factory/tools/smoke	14.319s
ok  	github.com/GermanDZ/software-factory/tools/stage	24.326s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	10.825s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 7df1d2df017524a9f9b106c256668329abd3068f: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
