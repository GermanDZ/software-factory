---
tool: gate
command: make check
sha: 0798fa20d4497927a60dbb6dd572e37bf4869978
result: pass
exit: 0
tree: dde6579ce1b412244d0ada9c0050ddc0d7e7bc02
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 1affe494a7a503e0b80cbe8dc79284b2ffb691bad458da60bb34995d3c648c63
signed: "no"
smoke_command: make smoke
smoke_sha: 0798fa20d4497927a60dbb6dd572e37bf4869978
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 0798fa20d4497927a60dbb6dd572e37bf4869978, exit 0. The full output is gate.log, sha256 1affe494a7a503e0b80cbe8dc79284b2ffb691bad458da60bb34995d3c648c63. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	51.154s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	52.369s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	32.286s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	41.446s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.251s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.226s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.541s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	18.151s
?   	github.com/GermanDZ/software-factory/internal/environ	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.442s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.055s
ok  	github.com/GermanDZ/software-factory/internal/items	0.511s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.239s
ok  	github.com/GermanDZ/software-factory/internal/product	0.324s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	116.336s
ok  	github.com/GermanDZ/software-factory/internal/state	51.303s
ok  	github.com/GermanDZ/software-factory/internal/testgit	1.035s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.960s
ok  	github.com/GermanDZ/software-factory/steps	0.497s
ok  	github.com/GermanDZ/software-factory/tools/bench	19.934s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	31.796s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	34.679s
ok  	github.com/GermanDZ/software-factory/tools/smoke	2.577s
ok  	github.com/GermanDZ/software-factory/tools/stage	12.077s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	9.506s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 0798fa20d4497927a60dbb6dd572e37bf4869978: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
