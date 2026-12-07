---
tool: gate
command: make check
sha: 266fd481329fa5d315bc189a7f809fb9433c5784
result: pass
exit: 0
tree: 96bdc1f45bc3874418a96b325e39c23746000079
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 40ac07761971c606474fd823311c5acc5421ac6aafae3a233b11d82b9f6cd989
signed: "no"
smoke_command: make smoke
smoke_sha: 266fd481329fa5d315bc189a7f809fb9433c5784
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3
---

# Gate: pass

`make check` at 266fd481329fa5d315bc189a7f809fb9433c5784, exit 0. The full output is gate.log, sha256 40ac07761971c606474fd823311c5acc5421ac6aafae3a233b11d82b9f6cd989. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	141.989s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	171.823s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	125.892s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	126.118s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.042s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.014s
ok  	github.com/GermanDZ/software-factory/internal/brief	19.581s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	59.941s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	4.861s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	13.075s
ok  	github.com/GermanDZ/software-factory/internal/items	2.746s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.143s
ok  	github.com/GermanDZ/software-factory/internal/product	1.181s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	190.510s
ok  	github.com/GermanDZ/software-factory/internal/state	116.803s
ok  	github.com/GermanDZ/software-factory/internal/testgit	3.714s
ok  	github.com/GermanDZ/software-factory/internal/tools	8.174s
ok  	github.com/GermanDZ/software-factory/steps	2.051s
ok  	github.com/GermanDZ/software-factory/tools/bench	69.560s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	72.148s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	90.402s
ok  	github.com/GermanDZ/software-factory/tools/smoke	17.935s
ok  	github.com/GermanDZ/software-factory/tools/stage	40.453s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	15.480s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 266fd481329fa5d315bc189a7f809fb9433c5784: pass (exit 0). The full output is smoke.log, sha256 145db650f3ec1e310ab9a39dd9a5021ff390e8e7648e2e40ed7496271de8b7a3. The last 5 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
