---
tool: gate
command: make check
sha: f7f8c3c98caea4564cce7e6376f11ea4f0a2dcf6
result: pass
exit: 0
tree: 88dbf7e8e3c29e4f0e5dd13ab280a2f66c728fec
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: b95360e4a4525aeb6c3268b8db4bd87d3662eeaf4b131b4d90b8147e665403aa
signed: "no"
smoke_command: make smoke
smoke_sha: f7f8c3c98caea4564cce7e6376f11ea4f0a2dcf6
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at f7f8c3c98caea4564cce7e6376f11ea4f0a2dcf6, exit 0. The full output is gate.log, sha256 b95360e4a4525aeb6c3268b8db4bd87d3662eeaf4b131b4d90b8147e665403aa. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	108.393s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	117.028s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	96.056s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	101.778s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.121s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.099s
ok  	github.com/GermanDZ/software-factory/internal/brief	8.190s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	41.061s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.124s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	6.590s
ok  	github.com/GermanDZ/software-factory/internal/items	2.953s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.141s
ok  	github.com/GermanDZ/software-factory/internal/product	1.257s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.713s
ok  	github.com/GermanDZ/software-factory/internal/state	85.494s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.554s
ok  	github.com/GermanDZ/software-factory/internal/tools	1.788s
ok  	github.com/GermanDZ/software-factory/steps	2.413s
ok  	github.com/GermanDZ/software-factory/tools/bench	54.086s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	47.044s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	67.883s
ok  	github.com/GermanDZ/software-factory/tools/smoke	13.049s
ok  	github.com/GermanDZ/software-factory/tools/stage	24.013s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	12.694s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at f7f8c3c98caea4564cce7e6376f11ea4f0a2dcf6: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
