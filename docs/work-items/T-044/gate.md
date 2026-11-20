---
tool: gate
command: make check
sha: 0361fe2a72c51f660b2287f6e5b9d85bb659b274
result: pass
exit: 0
tree: e98b1d9495898f93315dc4663e7dbc3fa5b72a8d
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: f0418ff2dc6a007ce6f562adc98dd74c4ab2731afcbc946fe303951b8c2562f5
signed: "no"
smoke_command: make smoke
smoke_sha: 0361fe2a72c51f660b2287f6e5b9d85bb659b274
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 0361fe2a72c51f660b2287f6e5b9d85bb659b274, exit 0. The full output is gate.log, sha256 f0418ff2dc6a007ce6f562adc98dd74c4ab2731afcbc946fe303951b8c2562f5. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory	19.581s
ok  	github.com/GermanDZ/software-factory/cmd/factory/claimtest	75.718s
ok  	github.com/GermanDZ/software-factory/cmd/factory/gatetest	94.032s
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/cli	[no test files]
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	77.891s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	77.807s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	82.459s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	79.536s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.266s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.294s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.373s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	91.792s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	3.192s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	4.283s
ok  	github.com/GermanDZ/software-factory/internal/items	4.770s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.295s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	117.327s
ok  	github.com/GermanDZ/software-factory/internal/state	34.533s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.509s
ok  	github.com/GermanDZ/software-factory/internal/tools	0.846s
ok  	github.com/GermanDZ/software-factory/steps	0.942s
ok  	github.com/GermanDZ/software-factory/tools/bench	48.106s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.869s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	49.717s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0361fe2a72c51f660b2287f6e5b9d85bb659b274: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
