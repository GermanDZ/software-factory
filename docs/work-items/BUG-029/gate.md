---
tool: gate
command: make check
sha: 2bfb7dfb48b23b0ff5e97e9780457c13f04acdff
result: pass
exit: 0
tree: 109f0bd50983e7727832d0a99f2c807de1f276b7
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 7745004e1f32525d2ee7bc9a194e7b23bca5d4bd10d20e90a26ad0e97497a34e
signed: "no"
smoke_command: make smoke
smoke_sha: 2bfb7dfb48b23b0ff5e97e9780457c13f04acdff
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 2bfb7dfb48b23b0ff5e97e9780457c13f04acdff, exit 0. The full output is gate.log, sha256 7745004e1f32525d2ee7bc9a194e7b23bca5d4bd10d20e90a26ad0e97497a34e. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	112.463s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	114.906s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	89.288s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	101.672s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.037s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.016s
ok  	github.com/GermanDZ/software-factory/internal/brief	12.558s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	42.096s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.749s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	7.781s
ok  	github.com/GermanDZ/software-factory/internal/items	3.005s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.057s
ok  	github.com/GermanDZ/software-factory/internal/product	1.081s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	145.168s
ok  	github.com/GermanDZ/software-factory/internal/state	84.265s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.180s
ok  	github.com/GermanDZ/software-factory/internal/tools	6.797s
ok  	github.com/GermanDZ/software-factory/steps	1.586s
ok  	github.com/GermanDZ/software-factory/tools/bench	44.533s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	50.257s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	54.243s
ok  	github.com/GermanDZ/software-factory/tools/smoke	10.146s
ok  	github.com/GermanDZ/software-factory/tools/stage	20.755s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	11.072s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 2bfb7dfb48b23b0ff5e97e9780457c13f04acdff: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
