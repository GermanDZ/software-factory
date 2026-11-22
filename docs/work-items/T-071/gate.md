---
tool: gate
command: make check
sha: 4e3ab0629fa331e729c52c608f16a1e5974aaafc
result: pass
exit: 0
tree: e79169d0bffce129207669af48009c4783f43274
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f6165371398ad6dd7d951cba54fe46dedd86abf978a2428539f4fca84f80d8f4
signed: "no"
smoke_command: make smoke
smoke_sha: 4e3ab0629fa331e729c52c608f16a1e5974aaafc
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 4e3ab0629fa331e729c52c608f16a1e5974aaafc, exit 0. The full output is gate.log, sha256 f6165371398ad6dd7d951cba54fe46dedd86abf978a2428539f4fca84f80d8f4. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	10.565s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	67.265s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	86.263s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	79.112s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	84.830s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	80.470s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	68.681s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.128s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.098s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.538s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	85.565s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.047s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.695s
ok  	github.com/GermanDZ/software-factory/internal/items	2.300s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.141s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	128.535s
ok  	github.com/GermanDZ/software-factory/internal/state	39.666s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.859s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.998s
ok  	github.com/GermanDZ/software-factory/steps	0.944s
ok  	github.com/GermanDZ/software-factory/tools/bench	45.893s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	74.467s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	41.331s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 4e3ab0629fa331e729c52c608f16a1e5974aaafc: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
