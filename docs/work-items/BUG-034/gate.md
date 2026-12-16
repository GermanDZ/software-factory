---
tool: gate
command: make check
sha: 1eda255faea08ee1d21dcb146335ce2bd9ef9922
result: pass
exit: 0
tree: 6bcdf5bbcb2d42499adb454b14b03457d198f844
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: e5e91ece9cb22861d08dce220e0ba0387a0293135211483bf68403a2ba98c6d8
signed: "no"
smoke_command: make smoke
smoke_sha: 1eda255faea08ee1d21dcb146335ce2bd9ef9922
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 1eda255faea08ee1d21dcb146335ce2bd9ef9922, exit 0. The full output is gate.log, sha256 e5e91ece9cb22861d08dce220e0ba0387a0293135211483bf68403a2ba98c6d8. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	37.430s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	38.752s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	30.552s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	41.824s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.038s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.016s
ok  	github.com/GermanDZ/software-factory/internal/brief	6.213s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	17.820s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.011s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.188s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	0.701s
ok  	github.com/GermanDZ/software-factory/internal/items	0.288s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.006s
ok  	github.com/GermanDZ/software-factory/internal/product	0.109s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	119.628s
ok  	github.com/GermanDZ/software-factory/internal/state	43.234s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.628s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.337s
ok  	github.com/GermanDZ/software-factory/steps	0.157s
ok  	github.com/GermanDZ/software-factory/tools/bench	12.476s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	23.410s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	35.351s
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.877s
ok  	github.com/GermanDZ/software-factory/tools/stage	5.528s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.311s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 1eda255faea08ee1d21dcb146335ce2bd9ef9922: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
