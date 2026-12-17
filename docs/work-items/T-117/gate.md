---
tool: gate
command: make check
sha: 64836bc04bb15719cf79e5d0b9122a51520ddd46
result: pass
exit: 0
tree: 6518e0f86d974827f4b8e84c03d1c2c87acdcd80
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1747f7338080b50f91ae2b75175b0adeb664b81329fc729e6c712c81c521ae4f
signed: "no"
smoke_command: make smoke
smoke_sha: 64836bc04bb15719cf79e5d0b9122a51520ddd46
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 64836bc04bb15719cf79e5d0b9122a51520ddd46, exit 0. The full output is gate.log, sha256 1747f7338080b50f91ae2b75175b0adeb664b81329fc729e6c712c81c521ae4f. The last 30 lines of it:

```
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	27.634s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	48.530s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.043s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.012s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.357s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	17.610s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.013s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.221s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.387s
ok  	github.com/GermanDZ/software-factory/internal/items	0.511s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.010s
ok  	github.com/GermanDZ/software-factory/internal/product	0.226s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	140.619s
ok  	github.com/GermanDZ/software-factory/internal/state	49.993s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.642s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.871s
ok  	github.com/GermanDZ/software-factory/steps	0.168s
ok  	github.com/GermanDZ/software-factory/tools/bench	16.930s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	36.453s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	50.779s
ok  	github.com/GermanDZ/software-factory/tools/smoke	3.362s
ok  	github.com/GermanDZ/software-factory/tools/stage	17.930s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.190s
nice -n 10 go test -count=1 -p 2 -parallel 4 -race ./internal/runner ./internal/state
ok  	github.com/GermanDZ/software-factory/internal/runner	128.892s
ok  	github.com/GermanDZ/software-factory/internal/state	59.835s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 64836bc04bb15719cf79e5d0b9122a51520ddd46: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
