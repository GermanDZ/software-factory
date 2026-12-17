---
tool: gate
command: make check
sha: 048a971ba03aa60dec567a2ed73e17455ea72296
result: pass
exit: 0
tree: b5b3fa16a14a76e6d2790046e64c944b0b5be977
host: Darwin 27.0.0 arm64
log: gate.log
log_sha256: 8ec5b3937cd0dac26f9c1e6b2a41dbe4e62eb30ead9299ba1077e4423b9c9fb0
signed: "no"
smoke_command: make smoke
smoke_sha: 048a971ba03aa60dec567a2ed73e17455ea72296
smoke_result: pass
smoke_exit: 0
smoke_log: smoke.log
smoke_log_sha256: 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9
---

# Gate: pass

`make check` at 048a971ba03aa60dec567a2ed73e17455ea72296, exit 0. The full output is gate.log, sha256 8ec5b3937cd0dac26f9c1e6b2a41dbe4e62eb30ead9299ba1077e4423b9c9fb0. The last 30 lines of it:

```
?   	github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest	[no test files]
ok  	github.com/GermanDZ/software-factory/cmd/factory/mergetest	43.744s
ok  	github.com/GermanDZ/software-factory/cmd/factory/prtest	45.543s
ok  	github.com/GermanDZ/software-factory/cmd/factory/sessiontest	32.196s
ok  	github.com/GermanDZ/software-factory/cmd/factory/statustest	52.534s
ok  	github.com/GermanDZ/software-factory/docs/work-items/T-063/bin	0.039s
ok  	github.com/GermanDZ/software-factory/internal/adapter	0.017s
ok  	github.com/GermanDZ/software-factory/internal/brief	7.215s
ok  	github.com/GermanDZ/software-factory/internal/dashboard	19.444s
ok  	github.com/GermanDZ/software-factory/internal/environ	0.012s
ok  	github.com/GermanDZ/software-factory/internal/gitcat	2.231s
ok  	github.com/GermanDZ/software-factory/internal/gitfixture	1.214s
ok  	github.com/GermanDZ/software-factory/internal/items	0.401s
ok  	github.com/GermanDZ/software-factory/internal/outcome	0.009s
ok  	github.com/GermanDZ/software-factory/internal/product	0.151s
?   	github.com/GermanDZ/software-factory/internal/release	[no test files]
ok  	github.com/GermanDZ/software-factory/internal/runner	120.586s
ok  	github.com/GermanDZ/software-factory/internal/state	42.299s
ok  	github.com/GermanDZ/software-factory/internal/testgit	0.552s
ok  	github.com/GermanDZ/software-factory/internal/tools	2.536s
ok  	github.com/GermanDZ/software-factory/steps	0.125s
ok  	github.com/GermanDZ/software-factory/tools/bench	11.245s
?   	github.com/GermanDZ/software-factory/tools/internal/scratch	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/judgeeval	29.925s
?   	github.com/GermanDZ/software-factory/tools/judgeeval/evalcase	[no test files]
ok  	github.com/GermanDZ/software-factory/tools/process	30.291s
ok  	github.com/GermanDZ/software-factory/tools/smoke	1.968s
ok  	github.com/GermanDZ/software-factory/tools/stage	6.145s
ok  	github.com/GermanDZ/software-factory/tools/testtimes	7.344s
go build -o bin/factory ./cmd/factory
```

## Smoke

`make smoke` at 048a971ba03aa60dec567a2ed73e17455ea72296: pass (exit 0). The full output is smoke.log, sha256 35f805e3946f25ddcf6a9a31e5077cd3f79d156fa4d642664734f1190a9e8fb9. The last 6 lines of it:

```
warning: You appear to have cloned an empty repository.
smoke: factory status --all names T-1 ready sf-judge-spec
T-1  ready  sf-judge-spec  A smoke item
smoke: factory next is T-1
smoke: factory brief T-1 names sf-judge-spec T-1 A smoke item
smoke: pass
```
