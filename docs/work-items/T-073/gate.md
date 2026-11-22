---
tool: gate
command: make check
sha: 3b5811ec77b41b4b5f959bf83913c0b04abc1a56
result: pass
exit: 0
tree: ad3439ad0b2570522978c8ceec03c70e18a314a3
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 469e391a930f561416a7e22780ac3100ada21df83e29881cf950702729af8cfd
signed: "no"
smoke_command: make smoke
smoke_sha: 3b5811ec77b41b4b5f959bf83913c0b04abc1a56
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 3b5811ec77b41b4b5f959bf83913c0b04abc1a56, exit 0. The full output is gate.log, sha256 469e391a930f561416a7e22780ac3100ada21df83e29881cf950702729af8cfd. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	70.753s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	89.697s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	75.038s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	89.791s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	84.755s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	72.854s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.245s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.221s
ok  	github.com/GermanDZ/software-factory/internal/brief	9.865s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	85.451s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.467s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	3.787s
ok  	github.com/GermanDZ/software-factory/internal/items	3.014s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.278s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	126.717s
ok  	github.com/GermanDZ/software-factory/internal/state	36.453s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.593s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.888s
ok  	github.com/GermanDZ/software-factory/steps	0.889s
ok  	github.com/GermanDZ/software-factory/tools/bench	47.609s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	37.143s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	42.881s
ok  	github.com/GermanDZ/software-factory/tools/smoke	8.385s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 3b5811ec77b41b4b5f959bf83913c0b04abc1a56: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
